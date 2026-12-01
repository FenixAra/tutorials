variable "dir" {
  type = string
}

resource "local_file" "cfg" {
  filename = "${var.dir}/site.conf"
  content  = "port = 8080\n"
}
