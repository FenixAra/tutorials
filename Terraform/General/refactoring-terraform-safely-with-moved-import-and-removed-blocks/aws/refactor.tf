# 1. Rename: the bucket used to be aws_s3_bucket.b
moved {
  from = aws_s3_bucket.b
  to   = aws_s3_bucket.backups
}

# 2. Move into a module: the security group used to live in the root module
moved {
  from = aws_security_group.web
  to   = module.web_sg.aws_security_group.this
}

moved {
  from = aws_vpc_security_group_ingress_rule.https
  to   = module.web_sg.aws_vpc_security_group_ingress_rule.https
}

# 3. Stop managing a resource without deleting it
removed {
  from = aws_iam_user.ci

  lifecycle {
    destroy = false
  }
}

# 4. Adopt log groups that were made by hand
import {
  for_each = toset(["shorty", "worker"])
  to       = aws_cloudwatch_log_group.app[each.key]
  identity = {
    name = "/app/${each.key}"
  }
}
