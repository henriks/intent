---
id: REQ-interface
type: requirement
title: Deliver a message through a JSON command
specifies: [CAP-admission, CAP-delivery]
---

`inbox deliver` reads one UTF-8 JSON object from stdin, then EOF, under the complete
[request schema](../contracts/request.schema.json). Reject malformed JSON, duplicate
keys, unknown properties, and schema violations without changing state. Trailing
whitespace is allowed; a second JSON value is invalid. The [trusted caller](../assumptions/trusted-caller.md)
provides the sender.

Write exactly one JSON object followed by a newline to stdout, under the complete
[response schema](../contracts/response.schema.json). Property order is immaterial.

| Outcome | Response | Exit |
| --- | --- | --- |
| New delivery committed | `{"status":"delivered"}` | 0 |
| Receipt retained | `{"status":"duplicate"}` | 0 |
| Invalid input | `{"status":"error","reason":"invalid_input"}` | 2 |
| Cannot commit | `{"status":"error","reason":"unavailable"}` | 1 |

Diagnostics may be written to stderr; their wording is not contractual. Invalid
command arguments fail with exit 2 and stderr diagnostics, without a stdout result
or state changes. Process termination without a response follows the
[atomicity rule](atomic-delivery.md). Storage layout and the mechanism selecting
the durable inbox instance are delegated to deployment, outside this interface.
