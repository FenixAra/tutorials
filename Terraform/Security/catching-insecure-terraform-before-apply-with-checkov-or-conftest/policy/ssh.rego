package main

import rego.v1

# Rules that can be created or updated by this plan (ignore deletes).
changing(rc) if {
	some action in rc.change.actions
	action in {"create", "update"}
}

world(cidr) if cidr in {"0.0.0.0/0", "::/0"}

covers_ssh(protocol, _, _) if protocol in {"-1", "all"}

covers_ssh(protocol, from, to) if {
	protocol in {"tcp", "6"}
	from <= 22
	to >= 22
}

# Standalone rule resource (provider 5.x and later).
deny contains msg if {
	some rc in input.resource_changes
	rc.type == "aws_vpc_security_group_ingress_rule"
	changing(rc)
	r := rc.change.after
	some cidr in [object.get(r, "cidr_ipv4", null), object.get(r, "cidr_ipv6", null)]
	world(cidr)
	covers_ssh(r.ip_protocol, object.get(r, "from_port", 0), object.get(r, "to_port", 65535))
	msg := sprintf("%s opens SSH (port 22) to %s", [rc.address, cidr])
}

# Inline ingress blocks inside aws_security_group.
deny contains msg if {
	some rc in input.resource_changes
	rc.type == "aws_security_group"
	changing(rc)
	some rule in rc.change.after.ingress
	some cidr in array.concat(rule.cidr_blocks, rule.ipv6_cidr_blocks)
	world(cidr)
	covers_ssh(rule.protocol, rule.from_port, rule.to_port)
	msg := sprintf("%s has an inline rule opening SSH (port 22) to %s", [rc.address, cidr])
}
