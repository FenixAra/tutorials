terraform {
  required_version = ">= 1.7"
  required_providers {
    local  = { source = "hashicorp/local", version = "~> 2.9" }
    random = { source = "hashicorp/random", version = "~> 3.9" }
  }
}

resource "local_file" "f" {
  filename = "${path.module}/out/notes.txt"
  content  = "notes v1\n"
}

resource "local_file" "cfg" {
  filename = "${path.module}/out/site.conf"
  content  = "port = 8080\n"
}
