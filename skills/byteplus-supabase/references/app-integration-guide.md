# Application Integration Guide

This guide explains how to integrate a BytePlus Supabase workspace with
TypeScript and Python applications. It covers connection discovery, secure
client initialization, database operations, RPC functions, Storage, Auth, and
Realtime.

## Integration Model

A typical application uses three types of credentials:

| Credential | Intended use | Security boundary |
| --- | --- | --- |
| Supabase URL | API endpoint for the selected branch | Safe to include in client configuration |
| Anon key | Browser, mobile, and other public clients | Access remains subject to Row Level Security (RLS) |
| User access token | Requests made on behalf of a signed-in user | Send as `Authorization: Bearer <JWT>` so RLS can evaluate the user identity |
| Service role key | Trusted backend administration only | Bypasses RLS; never expose it to browsers, public functions, source control, or logs |
| Postgres connection string | Migrations, SQL tools, and trusted backend database access | Contains database credentials; keep it server-side |

Use the anon key as the default application credential. After sign-in, forward
the user's access token so database, Storage, and Realtime policies can evaluate
`auth.uid()`.

Use a service role key only for narrowly scoped, trusted backend jobs. Such
jobs should have explicit resource and field allowlists, validation, auditing,
and no public passthrough endpoint.

## Get Connection Information

Authenticate the CLI before retrieving workspace configuration:

```bash
byteplus-supabase-cli status -o json
```

### Get the Supabase endpoint

```bash
byteplus-supabase-cli endpoints list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

### Get branch API keys

```bash
byteplus-supabase-cli workspaces api-keys \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

API key values are masked in CLI output. Retrieve or rotate complete credentials
through an approved, controlled credential-management flow, and never copy
secret values into logs, issues, chat messages, or source control.

Use the anon key in public applications. Keep the service role key restricted
to trusted server-side environments.

### Get a Postgres connection string

SDK-based CRUD operations do not require a Postgres connection string. Retrieve
one only for migrations, SQL clients, or trusted direct database access:

```bash
byteplus-supabase-cli db connection-string \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

The password is hidden by default. Use `--reveal` only in a secure environment.

## Configure Environment Variables

### Browser applications

Frameworks expose environment variables differently. For a Vite application:

```bash
VITE_SUPABASE_URL=https://<branch-host>
VITE_SUPABASE_ANON_KEY=<anon-key>
```

Only variables intended for public use may use the `VITE_`, `NEXT_PUBLIC_`, or
equivalent browser-visible prefix. Never store a service role key in a public
environment variable.

### Server applications

For a Node.js or Python server:

```bash
SUPABASE_URL=https://<branch-host>
SUPABASE_ANON_KEY=<anon-key>
```

Add `SUPABASE_SERVICE_ROLE_KEY` only to a trusted backend that explicitly needs
administrative access. Do not use it as the default credential for ordinary
CRUD or RPC requests.

Keep local environment files out of version control:

```gitignore
.env
.env.*
!.env.example
```

## TypeScript Integration

### Install the SDK

```bash
npm install @supabase/supabase-js
```

Pin dependency versions through your lockfile and commit the lockfile.

### Create a browser client

```typescript
import { createClient } from '@supabase/supabase-js';

const supabaseUrl = import.meta.env.VITE_SUPABASE_URL;
const supabaseAnonKey = import.meta.env.VITE_SUPABASE_ANON_KEY;

if (!supabaseUrl || !supabaseAnonKey) {
  throw new Error('Missing Supabase browser configuration');
}

export const supabase = createClient(supabaseUrl, supabaseAnonKey);
```

The browser client uses the anon role before sign-in. After a user signs in,
the SDK sends the user's session token automatically.

### Create a user-scoped server client

When a server handles a request for a signed-in user, forward that user's JWT
instead of replacing it with a service role key:

```typescript
import { createClient, type SupabaseClient } from '@supabase/supabase-js';

export function createUserClient(accessToken?: string): SupabaseClient {
  const url = process.env.SUPABASE_URL;
  const anonKey = process.env.SUPABASE_ANON_KEY;

  if (!url || !anonKey) {
    throw new Error('Missing Supabase server configuration');
  }

  return createClient(url, anonKey, {
    global: accessToken
      ? { headers: { Authorization: `Bearer ${accessToken}` } }
      : undefined,
    auth: {
      autoRefreshToken: false,
      persistSession: false,
    },
  });
}
```

For protected server routes, validate the supplied token with
`supabase.auth.getUser()` before trusting the user identity.

### Query data

```typescript
const client = createUserClient(accessToken);

const { data: posts, error } = await client
  .from('posts')
  .select('id, title, published, created_at')
  .eq('published', true)
  .order('created_at', { ascending: false })
  .range(0, 19);

if (error) {
  throw error;
}
```

Common query patterns:

```typescript
// Case-insensitive search
const { data: matches } = await client
  .from('posts')
  .select('*')
  .ilike('title', '%supabase%');

// Date range
const { data: recent } = await client
  .from('posts')
  .select('*')
  .gte('created_at', '2026-01-01')
  .lt('created_at', '2027-01-01');

// Related data through a foreign key
const { data: postsWithAuthors } = await client
  .from('posts')
  .select('*, users(name, email)');

// Exact count without returning rows
const { count } = await client
  .from('posts')
  .select('*', { count: 'exact', head: true });
```

### Insert, update, and delete data

```typescript
const { data: created, error: insertError } = await client
  .from('posts')
  .insert({
    title: 'Hello World',
    content: 'My first post',
    user_id: userId,
  })
  .select()
  .single();

const { data: updated, error: updateError } = await client
  .from('posts')
  .update({
    published: true,
    updated_at: new Date().toISOString(),
  })
  .eq('id', created.id)
  .eq('user_id', userId)
  .select()
  .single();

const { error: deleteError } = await client
  .from('posts')
  .delete()
  .eq('id', created.id)
  .eq('user_id', userId);
```

Keep ownership filters in application queries for clarity, but enforce the
same ownership rules with RLS. Client-side filters are not a security boundary.

### Upsert data

```typescript
const { data, error } = await client
  .from('settings')
  .upsert(
    { user_id: userId, key: 'theme', value: 'dark' },
    { onConflict: 'user_id,key' }
  )
  .select();
```

## Python Integration

### Install the SDK

```bash
pip install supabase
```

Pin the selected version in your dependency file.

### Create a client

```python
import os
from typing import Optional

from supabase import Client, ClientOptions, create_client


def create_user_client(access_token: Optional[str] = None) -> Client:
    url = os.environ["SUPABASE_URL"]
    anon_key = os.environ["SUPABASE_ANON_KEY"]

    headers = {}
    if access_token:
        headers["Authorization"] = f"Bearer {access_token}"

    options = ClientOptions(
        headers=headers,
        auto_refresh_token=False,
        persist_session=False,
    )
    return create_client(url, anon_key, options=options)
```

Pass a signed-in user's access token for user-scoped server requests. Do not
substitute a service role key unless the operation is an explicitly trusted
administrative task.

### Query data

```python
client = create_user_client(access_token)

response = (
    client.table("posts")
    .select("id, title, published, created_at")
    .eq("published", True)
    .order("created_at", desc=True)
    .range(0, 19)
    .execute()
)

posts = response.data
```

Additional query patterns:

```python
matches = (
    client.table("posts")
    .select("*")
    .ilike("title", "%supabase%")
    .execute()
)

recent = (
    client.table("posts")
    .select("*")
    .gte("created_at", "2026-01-01")
    .lt("created_at", "2027-01-01")
    .execute()
)

posts_with_authors = (
    client.table("posts")
    .select("*, users(name, email)")
    .execute()
)
```

### Insert, update, and delete data

```python
created = (
    client.table("posts")
    .insert({
        "title": "Hello World",
        "content": "My first post",
        "user_id": user_id,
    })
    .execute()
)

updated = (
    client.table("posts")
    .update({"published": True})
    .eq("id", post_id)
    .eq("user_id", user_id)
    .execute()
)

deleted = (
    client.table("posts")
    .delete()
    .eq("id", post_id)
    .eq("user_id", user_id)
    .execute()
)
```

Handle SDK exceptions at the application boundary and avoid returning raw
database error details to public clients.

## Database Functions with RPC

Use a database function when an operation needs reusable server-side SQL,
transactional behavior, or a controlled interface to complex queries.

Create the function in a SQL file:

```sql
CREATE OR REPLACE FUNCTION public.search_posts(keyword text)
RETURNS SETOF public.posts
LANGUAGE sql
STABLE
SET search_path = ''
AS $$
  SELECT *
  FROM public.posts
  WHERE title ILIKE '%' || keyword || '%'
     OR content ILIKE '%' || keyword || '%'
  ORDER BY created_at DESC;
$$;
```

Apply it through the CLI:

```bash
byteplus-supabase-cli db query \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --file ./search_posts.sql
```

Call the function from TypeScript:

```typescript
const { data, error } = await client.rpc('search_posts', {
  keyword: 'supabase',
});
```

Call the function from Python:

```python
response = client.rpc(
    "search_posts",
    {"keyword": "supabase"},
).execute()
```

Grant only the required function permissions and ensure the function does not
accidentally bypass RLS. See [`security-guide.md`](security-guide.md) for
security-definer and function-permission guidance.

## Storage

### Create a bucket

Create a public bucket only for files that may be read without authorization:

```bash
byteplus-supabase-cli storage buckets create avatars \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --public
```

Use a private bucket for protected files:

```bash
byteplus-supabase-cli storage buckets create documents \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

Storage access is controlled separately from database table access. Define
policies for `storage.objects` before allowing client uploads or downloads.

### TypeScript

```typescript
const { data: uploaded, error: uploadError } = await client.storage
  .from('avatars')
  .upload(`${userId}/avatar.png`, file, {
    contentType: 'image/png',
    cacheControl: '3600',
    upsert: true,
  });

const { data: publicUrl } = client.storage
  .from('avatars')
  .getPublicUrl(`${userId}/avatar.png`);

const { data: signedUrl, error: signedUrlError } = await client.storage
  .from('documents')
  .createSignedUrl(`${userId}/report.pdf`, 3600);

const { data: files, error: listError } = await client.storage
  .from('documents')
  .list(userId, { limit: 100, offset: 0 });

const { error: removeError } = await client.storage
  .from('avatars')
  .remove([`${userId}/old-avatar.png`]);
```

### Python

```python
with open("avatar.png", "rb") as file:
    uploaded = client.storage.from_("avatars").upload(
        path=f"{user_id}/avatar.png",
        file=file,
        file_options={"content-type": "image/png", "upsert": "true"},
    )

public_url = (
    client.storage.from_("avatars")
    .get_public_url(f"{user_id}/avatar.png")
)

signed_url = (
    client.storage.from_("documents")
    .create_signed_url(f"{user_id}/report.pdf", 3600)
)

files = client.storage.from_("documents").list(user_id)

client.storage.from_("avatars").remove(
    [f"{user_id}/old-avatar.png"]
)
```

Treat signed URLs as temporary credentials. Do not log or persist them beyond
their intended lifetime.

## Authentication

BytePlus Supabase supports Supabase Auth. Provider setup, email authentication,
OAuth, and anonymous sign-in follow the
[Supabase Auth documentation](https://supabase.com/docs/guides/auth).

### TypeScript

```typescript
const { data: signUpData, error: signUpError } =
  await supabase.auth.signUp({ email, password });

const { data: signInData, error: signInError } =
  await supabase.auth.signInWithPassword({ email, password });

const { data: { user }, error: userError } =
  await supabase.auth.getUser();

const { data: { session } } =
  await supabase.auth.getSession();

await supabase.auth.signOut();
```

Use `getUser()` on a trusted server when identity must be verified. It validates
the token with the Auth service. Do not use a locally read `getSession()` result
as the sole server-side authorization check.

### Python

```python
sign_up = client.auth.sign_up({
    "email": email,
    "password": password,
})

sign_in = client.auth.sign_in_with_password({
    "email": email,
    "password": password,
})

verified_user = client.auth.get_user()

client.auth.sign_out()
```

### Authorization rules

- Store authorization claims controlled by the application in `app_metadata`.
- Do not make authorization decisions from `user_metadata`; users can modify
  it.
- Apply RLS to every client-accessible table.
- Use `auth.uid()` to scope rows to the signed-in user.
- Keep JWT lifetimes appropriately short for sensitive applications.
- Remember that deleting a user does not automatically invalidate every
  previously issued token.

See [`rls-guide.md`](rls-guide.md) and
[`security-guide.md`](security-guide.md) for policy patterns and hardening
guidance.

## Realtime

BytePlus Supabase Realtime supports Postgres Changes, Broadcast, and Presence.
See the [Supabase Realtime documentation](https://supabase.com/docs/guides/realtime)
for protocol and SDK details.

Postgres Changes are subject to RLS. A client receives only changes for rows it
is allowed to read. The table must also be enabled for Realtime.

### Listen for database changes

```typescript
const messagesChannel = supabase
  .channel('messages')
  .on(
    'postgres_changes',
    {
      event: '*',
      schema: 'public',
      table: 'messages',
    },
    (payload) => {
      console.log(payload.eventType, payload.new);
    }
  )
  .subscribe();
```

### Broadcast ephemeral events

```typescript
const cursorChannel = supabase.channel('cursor');

cursorChannel
  .on('broadcast', { event: 'position' }, ({ payload }) => {
    console.log(payload);
  })
  .subscribe();

await cursorChannel.send({
  type: 'broadcast',
  event: 'position',
  payload: { x: 1, y: 2 },
});
```

### Track presence

```typescript
const presenceChannel = supabase.channel('online');

presenceChannel
  .on('presence', { event: 'sync' }, () => {
    console.log(presenceChannel.presenceState());
  })
  .subscribe(async (status) => {
    if (status === 'SUBSCRIBED') {
      await presenceChannel.track({
        user_id: userId,
        online_at: new Date().toISOString(),
      });
    }
  });
```

Remove channels when the component, request, or process no longer needs them:

```typescript
await supabase.removeChannel(messagesChannel);
await supabase.removeChannel(cursorChannel);
await supabase.removeChannel(presenceChannel);
```

Python Realtime APIs may change between SDK versions. Check the
[current Python SDK documentation](https://supabase.com/docs/reference/python/introduction)
for the version pinned by your application.

## Error Handling

Handle SDK errors explicitly and return stable application-level errors rather
than exposing raw database details.

Common database and PostgREST errors include:

| Code | Meaning | Typical action |
| --- | --- | --- |
| `42501` | RLS or database permission denied the operation | Verify the user JWT and the relevant policy |
| `23505` | Unique constraint violation | Return a conflict response or use an intentional upsert |
| `PGRST116` | A singular response returned no matching row | Handle the not-found case |
| `PGRST200` | A requested relationship could not be resolved | Verify foreign keys and the selected relationship |

Example:

```typescript
const { data, error } = await client
  .from('posts')
  .select('*')
  .eq('id', postId)
  .maybeSingle();

if (error) {
  console.error('Supabase request failed', {
    code: error.code,
    message: error.message,
  });
  throw new Error('Unable to load the post');
}
```

Avoid logging access tokens, API keys, connection strings, signed URLs, or full
request headers.

## Production Checklist

- Use only the Supabase URL and anon key in browser-visible configuration.
- Forward the signed-in user's access token when a server acts for that user.
- Validate protected server requests with `auth.getUser()`.
- Enable RLS and create policies for every client-accessible table.
- Configure `storage.objects` policies for private uploads and downloads.
- Keep service role keys and database credentials in a secrets manager.
- Restrict trusted administrative endpoints with validation, allowlists, and
  audit logs.
- Pin SDK versions and commit lockfiles.
- Handle token expiry, network timeouts, retries, and application-level errors.
- Remove Realtime channels when they are no longer needed.
- Test anonymous, authenticated, unauthorized, and cross-user access paths
  before deployment.
