# A bucket for logs.
variable "name" {
  type    = string
  default = "sample"
}

resource "aws_s3_bucket" "logs" {
  bucket = "${var.name}-logs"

  tags = {
    Public = false
  }
}
