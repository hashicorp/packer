source "null" "example" {
  communicator = "none"
}

data "password" "sample" {}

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
      "echo 'result is ${data.password.sample.result}'",
      "echo 'bcrypt_hash is ${data.password.sample.bcrypt_hash}'",
    ]
  }
}
