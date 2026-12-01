terraform {
  required_version = ">= 1.7"
  required_providers {
    local  = { source = "hashicorp/local", version = "~> 2.9" }
    random = { source = "hashicorp/random", version = "~> 3.9" }
  }
}

module "site" {
  source = "./modules/site"
  dir    = "${path.module}/out"
}

moved {
  from = local_file.cfg
  to   = module.site.local_file.cfg
}

removed {
  from = local_file.notes

  lifecycle {
    destroy = false
  }
}
