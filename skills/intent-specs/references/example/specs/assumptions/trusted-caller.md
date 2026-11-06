---
id: ASM-caller
type: assumption
title: The caller establishes sender identity
---

The surrounding application calls the inbox only after establishing which sender
it may represent. The inbox trusts the supplied sender; it does not authenticate
or authorize end users. This is suitable only inside that trusted boundary.
Without it, a caller can impersonate senders and consume their replay identities.
