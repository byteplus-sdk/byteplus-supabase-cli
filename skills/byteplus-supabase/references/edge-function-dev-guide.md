# Edge Function Development Guide

This guide explains how to build, secure, deploy, and manage Edge Functions
with the BytePlus Supabase CLI.

The CLI deploys functions from local directories:

```text
supabase/functions/<function-name>/
```

The standard workflow is:

1. Create a local function scaffold.
2. Implement and review the function.
3. Deploy the local function directory.
4. Verify the deployed function.
5. Monitor or remove it when necessary.

## Quick Start

Create a function scaffold:

```bash
byteplus-supabase-cli functions new hello
```

This creates:

```text
supabase/functions/hello/index.ts
```

Replace the generated handler with:

```typescript
Deno.serve(() => {
  return new Response(
    JSON.stringify({ message: 'Hello World' }),
    {
      headers: { 'Content-Type': 'application/json' },
    },
  );
});
```

Deploy the function:

```bash
byteplus-supabase-cli functions deploy hello \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

Deployment requires confirmation because it changes the remote function.

## Security Model

Choose the function's authentication model before writing its business logic.

| Function type | Deployment setting | Runtime authentication | Database credential |
| --- | --- | --- | --- |
| User-facing API | JWT verification enabled | Require and validate the user's Bearer token | Anon key plus the forwarded user token |
| Public webhook | `--no-verify-jwt` only when required | Verify the provider signature, timestamp, and event ID | Prefer no database access; otherwise use a narrowly scoped trusted operation |
| Trusted internal function | JWT verification enabled plus an internal authorization boundary | Validate the calling service or user and enforce an allowlist | Service role only when the operation explicitly requires elevated access |
| Public health check | `--no-verify-jwt` may be acceptable | Expose no sensitive data or state-changing behavior | None |

### Default rules

- Keep JWT verification enabled for CRUD, deletion, RPC, and user-specific
  operations.
- Forward the caller's JWT to Supabase so RLS continues to apply.
- Validate the token with `auth.getUser()` before trusting the identity.
- Return `401` when the token is missing or invalid.
- Never expose `SUPABASE_SERVICE_ROLE_KEY` to browsers or public clients.
- Do not use `--no-verify-jwt` to bypass RLS.
- Separate public webhooks from privileged internal operations.

## Shared HTTP Utilities

Consistent CORS and JSON responses make handlers easier to audit.

```typescript
const corsHeaders = {
  'Access-Control-Allow-Origin': '*',
  'Access-Control-Allow-Methods': 'GET, POST, PUT, DELETE, OPTIONS',
  'Access-Control-Allow-Headers':
    'Authorization, Content-Type, apikey, x-client-info',
};

function jsonResponse(
  body: unknown,
  status = 200,
  extraHeaders: HeadersInit = {},
): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: {
      ...corsHeaders,
      'Content-Type': 'application/json',
      ...extraHeaders,
    },
  });
}
```

For production browser applications, replace the wildcard origin with an
allowlist:

```typescript
const allowedOrigins = new Set([
  'https://app.example.com',
  'https://admin.example.com',
]);

function corsHeadersFor(req: Request): HeadersInit {
  const origin = req.headers.get('Origin') ?? '';
  return {
    'Access-Control-Allow-Origin': allowedOrigins.has(origin) ? origin : '',
    'Access-Control-Allow-Methods': 'GET, POST, PUT, DELETE, OPTIONS',
    'Access-Control-Allow-Headers':
      'Authorization, Content-Type, apikey, x-client-info',
    'Vary': 'Origin',
  };
}
```

Do not reflect arbitrary origins when a function accepts credentials or
performs sensitive operations.

## Request Handling

### Handle preflight requests

```typescript
Deno.serve(async (req: Request) => {
  if (req.method === 'OPTIONS') {
    return new Response('ok', { headers: corsHeaders });
  }

  return jsonResponse({ message: 'Ready' });
});
```

### Parse JSON safely

Validate the method and content type before parsing the body:

```typescript
Deno.serve(async (req: Request) => {
  if (req.method === 'OPTIONS') {
    return new Response('ok', { headers: corsHeaders });
  }

  if (req.method !== 'POST') {
    return jsonResponse({ error: 'Method not allowed' }, 405, {
      Allow: 'POST, OPTIONS',
    });
  }

  if (!req.headers.get('Content-Type')?.includes('application/json')) {
    return jsonResponse({ error: 'Content-Type must be application/json' }, 415);
  }

  let body: unknown;
  try {
    body = await req.json();
  } catch {
    return jsonResponse({ error: 'Invalid JSON body' }, 400);
  }

  return jsonResponse({ received: body }, 200);
});
```

Use a schema validator for non-trivial request bodies. Never pass arbitrary
client fields directly to database updates or RPC calls.

### Read URL parameters

```typescript
const url = new URL(req.url);
const page = Math.max(1, Number(url.searchParams.get('page') ?? '1'));
const limit = Math.min(100, Math.max(1, Number(
  url.searchParams.get('limit') ?? '20',
)));
```

Validate numeric bounds, identifiers, enums, and path segments before using
them.

## Authenticated Supabase Client

The secure default for user-facing functions is:

1. Extract the `Authorization` header.
2. Create a client with `SUPABASE_ANON_KEY`.
3. Forward the user's Bearer token.
4. Call `auth.getUser()` to validate the token.
5. Execute database operations through the same user-scoped client.

```typescript
import {
  createClient,
  type SupabaseClient,
  type User,
} from 'https://esm.sh/@supabase/supabase-js@2';

type AuthenticatedContext = {
  supabase: SupabaseClient;
  user: User;
};

async function authenticate(
  req: Request,
): Promise<AuthenticatedContext | Response> {
  const authHeader = req.headers.get('Authorization');
  if (!authHeader?.startsWith('Bearer ')) {
    return jsonResponse({ error: 'Unauthorized' }, 401);
  }

  const supabaseUrl = Deno.env.get('SUPABASE_URL');
  const anonKey = Deno.env.get('SUPABASE_ANON_KEY');
  if (!supabaseUrl || !anonKey) {
    console.error('Missing Supabase runtime configuration');
    return jsonResponse({ error: 'Service unavailable' }, 503);
  }

  const supabase = createClient(supabaseUrl, anonKey, {
    global: {
      headers: { Authorization: authHeader },
    },
    auth: {
      autoRefreshToken: false,
      persistSession: false,
    },
  });

  const {
    data: { user },
    error,
  } = await supabase.auth.getUser();

  if (error || !user) {
    return jsonResponse({ error: 'Unauthorized' }, 401);
  }

  return { supabase, user };
}
```

Reading a local session without server validation is not sufficient for a
trusted authorization decision.

## User-Scoped Database Access

The following function validates the user and queries through RLS:

```typescript
import { createClient } from 'https://esm.sh/@supabase/supabase-js@2';

Deno.serve(async (req: Request) => {
  if (req.method === 'OPTIONS') {
    return new Response('ok', { headers: corsHeaders });
  }

  if (req.method !== 'GET') {
    return jsonResponse({ error: 'Method not allowed' }, 405, {
      Allow: 'GET, OPTIONS',
    });
  }

  const context = await authenticate(req);
  if (context instanceof Response) {
    return context;
  }

  const { data, error } = await context.supabase
    .from('posts')
    .select('id, title, content, created_at')
    .eq('user_id', context.user.id)
    .order('created_at', { ascending: false })
    .limit(20);

  if (error) {
    console.error('Failed to list posts', {
      code: error.code,
      message: error.message,
    });
    return jsonResponse({ error: 'Unable to list posts' }, 500);
  }

  return jsonResponse({ posts: data });
});
```

The explicit `user_id` filter makes intent clear, but RLS remains the security
boundary. Apply policies such as `auth.uid() = user_id` to every operation.

## CRUD API Pattern

This example uses fixed fields and ownership checks rather than forwarding an
arbitrary request body to the database.

```typescript
type CreateItemInput = {
  title: string;
};

function parseCreateInput(value: unknown): CreateItemInput | null {
  if (
    typeof value !== 'object' ||
    value === null ||
    typeof (value as Record<string, unknown>).title !== 'string'
  ) {
    return null;
  }

  const title = (value as Record<string, string>).title.trim();
  if (title.length < 1 || title.length > 200) {
    return null;
  }

  return { title };
}

Deno.serve(async (req: Request) => {
  if (req.method === 'OPTIONS') {
    return new Response('ok', { headers: corsHeaders });
  }

  const context = await authenticate(req);
  if (context instanceof Response) {
    return context;
  }

  if (req.method === 'GET') {
    const { data, error } = await context.supabase
      .from('items')
      .select('id, title, created_at')
      .eq('user_id', context.user.id)
      .order('created_at', { ascending: false });

    if (error) {
      console.error('Failed to list items', error);
      return jsonResponse({ error: 'Unable to list items' }, 500);
    }
    return jsonResponse({ items: data });
  }

  if (req.method === 'POST') {
    let body: unknown;
    try {
      body = await req.json();
    } catch {
      return jsonResponse({ error: 'Invalid JSON body' }, 400);
    }

    const input = parseCreateInput(body);
    if (!input) {
      return jsonResponse({ error: 'Invalid title' }, 400);
    }

    const { data, error } = await context.supabase
      .from('items')
      .insert({
        title: input.title,
        user_id: context.user.id,
      })
      .select('id, title, created_at')
      .single();

    if (error) {
      console.error('Failed to create item', error);
      return jsonResponse({ error: 'Unable to create item' }, 500);
    }
    return jsonResponse({ item: data }, 201);
  }

  return jsonResponse({ error: 'Method not allowed' }, 405, {
    Allow: 'GET, POST, OPTIONS',
  });
});
```

For update and delete routes:

- Accept an explicit item ID.
- Validate every mutable field.
- Add both `id` and `user_id` filters.
- Enforce the same ownership rule with RLS.
- Return `404` when no visible row matches.
- Never allow the client to choose a table, column, function, or SQL fragment.

## RPC and Aggregation

Use a fixed, least-privilege database function for aggregation:

```typescript
Deno.serve(async (req: Request) => {
  if (req.method === 'OPTIONS') {
    return new Response('ok', { headers: corsHeaders });
  }

  const context = await authenticate(req);
  if (context instanceof Response) {
    return context;
  }

  const { data, error } = await context.supabase.rpc(
    'get_dashboard_stats',
  );

  if (error) {
    console.error('Failed to load dashboard statistics', error);
    return jsonResponse({ error: 'Unable to load statistics' }, 500);
  }

  return jsonResponse(
    { statistics: data },
    200,
    { 'Cache-Control': 'private, max-age=60' },
  );
});
```

`get_dashboard_stats` should normally be a fixed `SECURITY INVOKER` function so
the caller's RLS policies continue to apply. Do not convert request parameters
into arbitrary table names, function names, or SQL.

If aggregation genuinely requires elevated permissions, expose it through a
separate protected internal function with fixed inputs, explicit authorization,
and audit logging. Do not combine it with a public `--no-verify-jwt` endpoint.

## Public Webhooks

A webhook is one of the few cases that may require `--no-verify-jwt`. Disabling
platform JWT verification does not authenticate the sender.

A public webhook must:

- Accept only the required HTTP method.
- Read the raw request body before JSON parsing.
- Verify the provider's cryptographic signature.
- Use a bounded timestamp window.
- Compare signatures in constant time.
- Persist a unique event ID and reject replays.
- Allow only known event types.
- Validate payload fields before acting.
- Make processing idempotent.
- Avoid returning secrets or internal error details.

```typescript
Deno.serve(async (req: Request) => {
  if (req.method !== 'POST') {
    return new Response('Method Not Allowed', {
      status: 405,
      headers: { Allow: 'POST' },
    });
  }

  const rawBody = await req.text();
  const signature = req.headers.get('x-webhook-signature');
  const timestamp = req.headers.get('x-webhook-timestamp');
  const eventId = req.headers.get('x-webhook-event-id');

  if (!signature || !timestamp || !eventId) {
    return jsonResponse({ error: 'Unauthorized' }, 401);
  }

  if (!isFreshTimestamp(timestamp)) {
    return jsonResponse({ error: 'Unauthorized' }, 401);
  }

  if (!await verifyWebhookSignature(rawBody, signature, timestamp)) {
    return jsonResponse({ error: 'Unauthorized' }, 401);
  }

  if (await alreadyProcessed(eventId)) {
    return jsonResponse({ received: true });
  }

  let payload: { type?: string };
  try {
    payload = JSON.parse(rawBody);
  } catch {
    return jsonResponse({ error: 'Invalid JSON body' }, 400);
  }

  switch (payload.type) {
    case 'order.created':
      await handleOrderCreated(payload, eventId);
      break;
    case 'payment.completed':
      await handlePaymentCompleted(payload, eventId);
      break;
    default:
      return jsonResponse({ error: 'Unsupported event type' }, 400);
  }

  await markProcessed(eventId);
  return jsonResponse({ received: true });
});

function isFreshTimestamp(timestamp: string): boolean {
  const timestampMs = Number(timestamp);
  const ageMs = Math.abs(Date.now() - timestampMs);
  return Number.isFinite(timestampMs) && ageMs <= 5 * 60 * 1000;
}
```

Implement `verifyWebhookSignature` according to the provider's exact protocol.
Store the signing secret in the platform's secret manager. Verification usually
requires HMAC-SHA256 over the raw body and timestamp, followed by a constant-time
comparison.

The replay check and event processing should use a durable database or cache.
Where possible, store the event ID and business update in the same transaction.

## Service Role Usage

`SUPABASE_SERVICE_ROLE_KEY` bypasses RLS. Do not use it in the default client for
a user-facing function.

Use it only when all of the following are true:

- The function has a trusted authentication and authorization boundary.
- The operation cannot be implemented with the caller's JWT and RLS.
- The operation targets fixed resources and fields.
- Input is validated against an allowlist.
- The action is logged for audit.
- The response does not expose privileged data.

Keep the privileged client separate and clearly named:

```typescript
const serviceRoleKey = Deno.env.get('SUPABASE_SERVICE_ROLE_KEY');
if (!serviceRoleKey) {
  throw new Error('Missing trusted backend configuration');
}

const adminClient = createClient(
  Deno.env.get('SUPABASE_URL')!,
  serviceRoleKey,
  {
    auth: {
      autoRefreshToken: false,
      persistSession: false,
    },
  },
);
```

Creating this client does not authorize the incoming request. Validate the
caller separately before invoking any privileged operation.

## Error Handling and Logging

Return stable public errors and log only the details needed for diagnosis.

```typescript
try {
  const result = await performOperation();
  return jsonResponse({ result });
} catch (error) {
  const message = error instanceof Error
    ? error.message
    : 'Unknown error';

  console.error('Operation failed', { message });
  return jsonResponse({ error: 'Internal server error' }, 500);
}
```

Do not log:

- Authorization headers or JWTs
- Anon or service role keys
- Database connection strings
- Webhook signing secrets or full signatures
- Passwords or one-time links
- Sensitive request or response bodies

Include a request or correlation ID in logs when the surrounding gateway
provides one.

## Runtimes and Dependencies

The deploy command supports:

| CLI value | Runtime |
| --- | --- |
| `auto` | Detect from the function configuration or source |
| `deno` | Deno Edge Function |
| `native-node20/v1` | Native Node.js 20 |
| `python3.9` | Native Python 3.9 |
| `python3.10` | Native Python 3.10 |
| `python3.12` | Native Python 3.12 |

Example:

```bash
byteplus-supabase-cli functions deploy my-api \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --runtime deno
```

For Deno:

- Pin third-party dependency versions.
- Prefer an import map for shared dependencies.
- Review remote dependencies before deployment.
- Do not import mutable or untrusted URLs.

Provide an import map at deployment time when needed:

```bash
byteplus-supabase-cli functions deploy my-api \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --runtime deno \
  --import-map ./supabase/functions/import_map.json
```

## Deployment and Management

### Create a local function

```bash
byteplus-supabase-cli functions new my-api
```

Function names should contain only lowercase letters, numbers, and hyphens,
such as `my-api` or `process-order`.

### Deploy a function

```bash
byteplus-supabase-cli functions deploy my-api \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id>
```

The branch flag is optional and defaults to the workspace's default branch.

Before deployment:

- Confirm the target project, workspace, and branch.
- Review all files under `supabase/functions/<function-name>/`.
- Ensure no `.env`, credentials, test fixtures, or unrelated files are
  included.
- Confirm the runtime and JWT verification setting.
- Understand that deploying the same name updates the remote function.

### Deploy a public webhook

Use `--no-verify-jwt` only after implementing the webhook controls described
above:

```bash
byteplus-supabase-cli functions deploy payment-webhook \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --no-verify-jwt
```

Do not use this option for user CRUD, deletion, privileged RPC, or any endpoint
that relies on a Supabase user identity.

### List deployed functions

```bash
byteplus-supabase-cli functions list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

### Download a function

```bash
byteplus-supabase-cli functions download my-api \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

Review downloaded source before deploying it to another environment.

### Delete a function

```bash
byteplus-supabase-cli functions delete my-api \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

Deletion is destructive and requires confirmation. Verify that no application,
webhook provider, scheduled process, or integration still calls the function.

## Architectural Boundaries

Edge Functions are suitable for:

- Short request-response APIs
- Authenticated data access through RLS
- Webhook validation and dispatch
- Small orchestration tasks
- Fixed RPC or aggregation endpoints
- Lightweight transformations

Do not use an Edge Function for:

- Long-running agent or workflow execution
- Persistent background workers
- Unbounded batch processing
- Jobs that require durable leases or heartbeats
- Arbitrary SQL, table, RPC, or URL proxies
- Storing application state only in function memory

For long-running work, submit a task to PostgreSQL and let a persistent worker
claim it, maintain a heartbeat, write progress, and finalize the result.

## Production Checklist

- Keep JWT verification enabled unless the endpoint is intentionally public.
- Validate user tokens with `auth.getUser()`.
- Use the anon key plus the forwarded user JWT for user-scoped operations.
- Enforce RLS for all client-accessible tables and Storage objects.
- Restrict CORS origins in production.
- Validate methods, content types, body size, fields, enums, and identifiers.
- Use fixed table, column, and RPC names.
- Verify webhook signatures over the raw request body.
- Enforce timestamp windows, replay protection, and idempotency for webhooks.
- Isolate service role usage behind a trusted authorization boundary.
- Keep secrets out of source control, responses, and logs.
- Pin dependencies and review import maps.
- Return stable public errors without internal details.
- Verify the target project, workspace, branch, runtime, and file set before
  deployment.
- Test anonymous, expired-token, unauthorized, cross-user, malformed-input,
  replay, and success paths.
- Use a persistent worker instead of an Edge Function for long-running tasks.

See [`security-guide.md`](security-guide.md) and
[`rls-guide.md`](rls-guide.md) for additional security and RLS guidance.
