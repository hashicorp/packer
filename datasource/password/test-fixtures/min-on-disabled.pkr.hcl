source "null" "example" {
  communicator = "none"
}

data "password" "sample" {
  special     = false
  min_special = 1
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
