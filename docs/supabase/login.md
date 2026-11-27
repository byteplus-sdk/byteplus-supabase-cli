<!--
  Copyright (c) 2026 BytePlus Pte. Ltd.

  Permission is hereby granted, free of charge, to any person obtaining a copy
  of this software and associated documentation files (the "Software"), to deal
  in the Software without restriction, including without limitation the rights
  to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
  copies of the Software, and to permit persons to whom the Software is
  furnished to do so, subject to the following conditions:

  The above copyright notice and this permission notice shall be included in all
  copies or substantial portions of the Software.

  THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
  IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
  FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
  AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
  LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
  OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
  SOFTWARE.

  SPDX-License-Identifier: MIT
-->

## byteplus-supabase-login

Authenticate the CLI with BytePlus Console and cache temporary STS credentials.

This distribution uses Console OAuth 2.0 + PKCE. It does not use BytePlus AK/SK,
`configure`, or the upstream Supabase profile flow.

Use `--no-browser` for headless environments and `--agent yes` when no TTY is available.

### Which method should I use?

| Your situation | Use |
|---|---|
| Local machine with a desktop browser | `login` |
| Headless machine / remote shell / AI agent | `login --no-browser` |
| Headless or remote shell | `login --no-browser` |

### 1. Browser login

```bash
byteplus-supabase-cli login
```

Opens your local browser, runs OAuth 2.0 with PKCE, and receives the authorization code automatically via a localhost callback. Nothing to copy or paste.

Not usable in headless or agent environments — use `--no-browser` instead.

### 2. Headless login

```bash
byteplus-supabase-cli login --no-browser
```

Prints an authorization URL instead of opening a browser. Complete the browser
authorization as directed by the URL. Use `--agent yes` for non-interactive
execution.

### Project and workspace context

Login establishes the Console session. Project scope is supplied with the global
`--project-id` flag, and workspace scope is supplied with `--workspace-id`.
Region is returned as a resource property; it is not a login parameter.

```bash
byteplus-supabase-cli projects list
byteplus-supabase-cli workspaces list --project-id aidap_demo
```

This distribution does not expose `status`, `link`, `unlink`, or
`aidap describe-projects`; use `projects list` and `workspaces list` instead.

The Console profile/cache is persisted and reused by later commands. Run `logout`
to remove the local session.

### Non-interactive use

The `--agent` flag controls agent detection: `auto` is the default, `yes`
forces non-interactive behavior, and `no` forces interactive behavior.
Confirmation prompts can be accepted with `--yes`.
