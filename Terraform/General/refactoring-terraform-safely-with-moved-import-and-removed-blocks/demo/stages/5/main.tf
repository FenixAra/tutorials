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

resource "random_integer" "port" {
  min = 8000
  max = 8999
}

import {
  to = random_integer.port
  id = "8080,8000,8999"
}
