terraform {
  required_version = ">= 1.7"
  required_providers {
    local  = { source = "hashicorp/local", version = "~> 2.9" }
    random = { source = "hashicorp/random", version = "~> 3.9" }
  }
}

resource "local_file" "notes" {
  filename = "${path.module}/out/notes.txt"
  content  = "notes v1\n"
}

module "site" {
  source = "./modules/site"
  dir    = "${path.module}/out"
}

moved {
  from = local_file.f
  to   = local_file.notes
}

moved {
  from = local_file.cfg
  to   = module.site.local_file.cfg
}
