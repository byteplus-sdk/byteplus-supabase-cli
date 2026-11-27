

# Remote MCP package

This package owns the Hosted transport, OAuth state machine, Redis state, STS
request middleware, and the adapter boundary for BytePlus MCP tools. It must
not import CLI command execution or local login state.

When OAuth is enabled, configure the actor private key only through
`MCP_ACTOR_KEY_PEM_BASE64`. The plain-text `MCP_ACTOR_KEY_PEM` environment
variable is not supported.
