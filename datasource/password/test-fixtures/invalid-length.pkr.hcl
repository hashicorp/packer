source "null" "example" {
  communicator = "none"
}

data "password" "sample" {
  length = -1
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
