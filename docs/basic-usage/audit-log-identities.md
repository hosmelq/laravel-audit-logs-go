---
description: "Use the same identity for an application type wherever it appears as an actor or target."
title: "Actors and Targets"
weight: 2
---

An `auditlog.Identity` has a required type and string ID, an optional display name, and metadata. Empty types or IDs cause `Prepare` and `Record` to return `*auditlog.InvalidIdentityError`.

Implement `auditlog.Identifier` once on an application type:

```go
func (m Member) AuditLogIdentity() auditlog.Identity {
	return auditlog.Identity{
		ID:       strconv.FormatInt(m.ID, 10),
		Metadata: auditlog.Metadata{"role": m.Role},
		Name:     &m.Name,
		Type:     "member",
	}
}
```

Pass a member as either `Actor(member)` or `Target(member)`. For one-off values, pass an `auditlog.Identity` directly. Targets retain the order in which they were added.
