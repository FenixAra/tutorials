terraform {
  backend "s3" {
    bucket       = "tfstate-111122223333-ap-south-1"
    key          = "hands-on/web.tfstate"
    region       = "ap-south-1"
    encrypt      = true
    use_lockfile = true
  }
}
