---
id: CON-message
type: concept
title: Message
---

A message has a sender, an ID chosen by that sender, and text. Its identity is the
pair (sender, ID); equal IDs from different senders denote different messages.
The [caller](../assumptions/trusted-caller.md) supplies the established sender.

A retry can repeat an identity. A retained [receipt](receipt.md) suppresses it
even if its text differs. Identity is not proof that the caller may act as a sender.
