package main

import rego.v1

rule(after) := {"resource_changes": [{
	"address": "aws_vpc_security_group_ingress_rule.x",
	"type": "aws_vpc_security_group_ingress_rule",
	"change": {"actions": ["create"], "after": after},
}]}

test_ssh_from_world_denied if {
	count(deny) == 1 with input as rule({"cidr_ipv4": "0.0.0.0/0", "ip_protocol": "tcp", "from_port": 22, "to_port": 22})
}

test_ssh_from_vpn_allowed if {
	count(deny) == 0 with input as rule({"cidr_ipv4": "10.8.0.0/16", "ip_protocol": "tcp", "from_port": 22, "to_port": 22})
}

test_https_from_world_allowed if {
	count(deny) == 0 with input as rule({"cidr_ipv4": "0.0.0.0/0", "ip_protocol": "tcp", "from_port": 443, "to_port": 443})
}

test_all_traffic_ipv6_denied if {
	count(deny) == 1 with input as rule({"cidr_ipv6": "::/0", "ip_protocol": "-1"})
}

test_delete_ignored if {
	count(deny) == 0 with input as {"resource_changes": [{
		"address": "aws_vpc_security_group_ingress_rule.x",
		"type": "aws_vpc_security_group_ingress_rule",
		"change": {"actions": ["delete"], "after": null},
	}]}
}
