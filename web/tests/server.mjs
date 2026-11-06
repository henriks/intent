import { mkdtempSync, mkdirSync, writeFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { resolve, join } from 'node:path';
import { spawn, spawnSync } from 'node:child_process';

const project = resolve('..');
const build = spawnSync('cargo', ['build', '--locked'], { cwd: project, stdio: 'inherit' });
if (build.status !== 0) process.exit(build.status || 1);
const temporary = mkdtempSync(join(tmpdir(), 'intent-web-e2e-'));
const root = join(temporary, 'Northstar', 'specs');
function file(path, text) { const target = join(root, path); mkdirSync(resolve(target, '..'), { recursive: true }); writeFileSync(target, text); }
function entity(path, id, type, title, fields, body) { file(path, `---\nid: ${id}\ntype: ${type}\ntitle: ${title}\n${fields}---\n${body}`); }

entity('concepts/participant.md', 'CON-participant', 'concept', 'Participant', '', '# [Participant](../capabilities/membership.md#grant)\n\n## Definition\n\nA person invited to join a workspace. Participation is distinct from the invitation that proposes it.\n');

file('README.md', '# Working together\n\nPeople join a workspace through [Invitations](capabilities/invitations.md#accept), then participate through [Membership](capabilities/membership.md).\n\n## Participation\n\n```mermaid\nsequenceDiagram\n    actor Person\n    participant Invitations\n    participant Membership\n    Person->>Invitations: Accept\n    Invitations->>Membership: Grant\n```\n');

entity('capabilities/workspace.md', 'CAP-workspace', 'capability', 'Workspace', '', '## Purpose\n\nLet people work together through invitations and membership.\n\n[Invitations](invitations.md#accept) and [Membership](membership.md) define participation.\n');
entity('capabilities/invitations.md', 'CAP-invitations', 'capability', 'Invitations', 'part_of: [CAP-workspace]\n', `## Purpose

Let a recipient accept or decline an invitation to a workspace.

## Accept

An accepted invitation grants membership under the [admission rule](../requirements/admission.md).

| Action | Result |
| --- | --- |
| Accept | Membership is granted |
| Decline | Invitation is closed |

### Successful interaction

\`\`\`mermaid
sequenceDiagram
    actor Invitee
    participant Invitations
    participant Membership
    Invitee->>Invitations: Accept invitation
    Invitations->>Membership: Grant membership
    Membership-->>Invitations: Membership exists
    Invitations-->>Invitee: Accepted
\`\`\`

### Decisions

\`\`\`mermaid
flowchart LR
    A[Invitation received] --> B{Accept?}
    B -->|Yes| C[Grant membership]
    B -->|No| D[Close invitation]
\`\`\`

### Example input

\`\`\`json-schema
{"type":"object","properties":{"recipient":{"type":"string"}}}
\`\`\`

<script>window.intentXss = true</script>
<img src="missing.png" onerror="window.intentXss = true">
`);
entity('capabilities/membership.md', 'CAP-membership', 'capability', 'Membership', 'part_of: [CAP-workspace]\n', '# Membership\n\n## Purpose\n\nTrack who belongs to a workspace.\n\n## Grant\n\nGranting twice leaves one membership.\n\n## Membership\n\nParticipation continues after admission.\n\n## שָׁלוֹם\n\nUnicode alphabetic marks remain part of heading anchors.\n\n## Alpha\u0085Beta\n\nWhitespace uses Unicode White_Space.\n\n## Alpha\uFEFFBeta\n\nA byte-order mark is not heading whitespace.\n');
entity('requirements/admission.md', 'REQ-admission', 'requirement', 'Invitation admission', 'specifies: [CAP-invitations, CAP-membership]\nassumes: [ASM-identity]\n', '## Statement\n\nAccepting an invitation grants membership to the intended recipient.\n\nThe uncommon phrase amber heron identifies this rule in full-text search.\n\n[Request shape](../contracts/invitation.schema.json)\n');
entity('requirements/expiry.md', 'REQ-expiry', 'requirement', 'Invitation expiry', 'refines: [REQ-admission]\n', '## Statement\n\nExpired invitations cannot be accepted.\n');
entity('requirements/diagram.md', 'REQ-diagram', 'requirement', 'Diagram draft', 'specifies: [CAP-unwritten, CAP-deferred]\n', '## Open question\n\nThe diagram is an unfinished draft.\n\n```mermaid\nnot-a-real-diagram\nthis cannot render\n```\n\n## Next step\n\nClarify this interaction.\n');
entity('assumptions/identity.md', 'ASM-identity', 'assumption', 'Authenticated identity', '', '## Statement\n\nThe actor identity supplied by authentication is established.\n');
entity('decisions/expiry.md', 'DEC-invitation-window', 'decision', 'Use a seven day invitation window', 'addresses: [REQ-expiry, REQ-admission]\n', '## Choice\n\nExpire invitations after seven days.\n\n## Rationale and limits\n\nThis is the selected balance between convenience and stale invitations.\n');
file('contracts/invitation.schema.json', JSON.stringify({ $schema: 'https://json-schema.org/draft/2020-12/schema', type: 'object', properties: { recipient: { type: 'string' }, workspace: { type: 'string' } }, required: ['recipient', 'workspace'] }, null, 2));
file('contracts/openapi.yaml', "openapi: 3.1.0\ninfo:\n  title: Workspace API\n  version: '1'\npaths: {}\n");

const server = spawn(join(project, 'target/debug/intent'), ['--root', root, 'serve', '--port', '7332'], { stdio: 'inherit' });
for (const signal of ['SIGINT', 'SIGTERM']) process.on(signal, () => server.kill('SIGINT'));
server.on('exit', code => { rmSync(temporary, { recursive: true, force: true }); process.exit(code || 0); });
