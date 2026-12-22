source "null" "example" {
  communicator = "none"
}

data "password" "sample" {
  length      = 20
  special     = false
  min_numeric = 2
  min_upper   = 2
}

locals {
  password_length = length(data.password.sample.result)
}

build {
  name = "mybuild"
  sources = [
    "source.null.example"
  ]
  provisioner "shell-local" {
    inline = [
      "echo password_length is ${local.password_length}",
    ]
  }
}
