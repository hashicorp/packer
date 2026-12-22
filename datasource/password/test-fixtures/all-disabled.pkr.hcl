source "null" "example" {
  communicator = "none"
}

data "password" "sample" {
  upper   = false
  lower   = false
  numeric = false
  special = false
}

build {
  name = "mybuild"
  sources = [
    "source.null.example"
  ]
  provisioner "shell-local" {
    inline = [
      "echo unused",
    ]
  }
}
