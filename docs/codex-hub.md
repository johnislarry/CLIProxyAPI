# A private Codex hub for T3 Code

Start a new T3 Code thread with **Codex Proxy** to use the hub. Choose **Codex** for a direct connection. Both use the same subscription and share the same local skills, plugins, MCP registrations and instructions on each machine.

## Theo's guide

Start with [Theo Browne's setup guide](https://gist.github.com/t3dotgg/59a521d2ee8d70aaf90e280c175072af) or [his video walkthrough](https://www.youtube.com/watch?v=D8PikZ1KhUo). The [revision used for this setup](https://gist.github.com/t3dotgg/59a521d2ee8d70aaf90e280c175072af/14ad2748014e2d342534e04851df59dd10a360df) is also available offline in the two original checkouts as `docs/local/theo-cliproxy-setup.md`. Fresh clones can use the pinned link.

Theo runs one always-on machine that holds the provider logins. His other computers reach it over Tailscale. Keeping requests from a thread on the same account helps preserve prompt caching. His fork also prioritizes accounts nearing their reset. That last feature is custom to his setup.

## How this fork uses the hub

| Component | Configuration |
| --- | --- |
| Hub | One Codex OAuth login. The hub refreshes its own grant. The direct CLI login stays independent. |
| Network | CLIProxyAPI binds to `127.0.0.1:8317`. Tailscale Serve provides private HTTPS to other devices. The local client uses loopback. |
| T3 Code | Both instances use the existing CLI and the same `~/.codex` home. Only **Codex Proxy** adds `-c model_provider=cliproxy` to its launch arguments. |
| Transport | The client uses the Responses API at `/v1` with `supports_websockets = true`. The hub's Codex OAuth record also enables `websockets`. |
| Routing | Stock round-robin with one-hour session affinity. One login means no alternate account for failover, so `routing.cooldown.disable-cooling` is `true`. With cooling on, a 429 makes the hub refuse every request locally until the reported reset time, even after a usage limit reset. |
| Management | Management endpoints and the web dashboard are disabled. T3's optional **Add hub** feature displays usage and needs a management key. It does not route model requests. |

The hub is a dependency for every proxied thread. Keep direct Codex available during maintenance. Adding another login would require a separate decision about account use and [provider terms](https://openai.com/policies/terms-of-use/). Centralizing logins offers no guarantee against suspension.

## Keep tools available on both routes

Configure the machine running the agent, even when controlling it from a phone.

1. Declare `[model_providers.cliproxy]` in the normal Codex configuration. Set the hub URL, Responses transport and WebSocket support. Use `requires_openai_auth = false` and a local `auth.command` that supplies only the hub access key. Keep the global provider selection unchanged.
2. In T3, point both instances at the normal Codex home. Set the launch argument above only on the proxy instance. Selecting a separate, empty home can leave model requests working while hiding personal skills and MCP tools.
3. Start a fresh agent session. Compare `skills/list` after plugin discovery and `mcpServerStatus/list` for the two instances on that machine. Compare enabled skill paths, tool names and authentication states. A model reply alone does not verify tool access.

## Check the connection

On the Linux hub, verify the user service and listener without printing any credentials.

```sh
systemctl --user is-active cliproxyapi.service
systemctl --user is-enabled cliproxyapi.service
curl -sS -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8317/v1/models
```

Expect `active`, `enabled`, and **401**. The last check confirms anonymous access is rejected. It cannot verify the upstream login.

On the client, start a new **Codex Proxy** thread and ask for a one-word reply. To isolate the CLI from T3, run the following in an empty directory. This sends a small request against the subscription.

```sh
CODEX_HOME="$HOME/.codex" codex exec -c model_provider=cliproxy --ephemeral --skip-git-repo-check \
  --sandbox read-only -m gpt-6.3-astra 'Reply only PROXY_OK. Do not use tools.'
```

| Symptom | First check |
| --- | --- |
| Hub works locally but the remote client times out | Check Tailscale on both devices and the hub's Serve mapping for 8317. Preserve unrelated Serve routes. |
| Configured client gets a 401 | Check the selected Codex home and proxy key first. If the upstream grant failed, follow [Codex refresh recovery](codex-refresh-recovery.md). |
| CLI works but T3 lacks the model | Check the T3 environment, provider instance and home path. Refresh provider discovery after the hub is ready. |
| Quota exhausted | Check the direct provider's usage meter. Switching routes to the same account does not restore quota. |
| Proxy threads get 429 but direct Codex works | A hub error with code `model_cooldown` means the hub is replaying a stale reset time. Set `disable-cooling: true` under `routing.cooldown` and restart the service. Cooldown state is in memory unless `save-cooldown-status` is on. |

Keep keys, OAuth records and live configuration outside Git. The original machines have local service paths and deployment notes in `docs/local/deployment.md`. For current T3 behavior see [Codex providers](https://t3.codes/docs/providers-codex) and [usage and limits](https://t3.codes/docs/usage).
