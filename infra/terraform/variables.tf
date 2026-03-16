variable "project_name" {
  type    = string
  default = "async-email-notification-service"
}

variable "aws_region" {
  type    = string
  default = "eu-west-1"
}

variable "aws_access_key" {
  type    = string
  default = "test"
}

variable "aws_secret_key" {
  type    = string
  default = "test"
}

variable "aws_endpoint" {
  type    = string
  default = "http://localhost:4566"
}