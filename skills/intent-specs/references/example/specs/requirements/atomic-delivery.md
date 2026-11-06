---
id: REQ-atomic-delivery
type: requirement
title: Commit admission and delivery together
specifies: [CAP-admission, CAP-delivery]
---

Each call takes effect in one order consistent with already completed calls.
Checking the [receipt](../concepts/receipt.md), appending a delivery, and retaining
or evicting receipts happen as one durable state change. Successful responses
survive restart. Competing calls for a retained identity cannot both append.

An `unavailable` response leaves both histories unchanged. If the process stops
without a response, either the entire change survives or none does. A caller can
retry; suppression still depends on the [selected history](replay.md).
