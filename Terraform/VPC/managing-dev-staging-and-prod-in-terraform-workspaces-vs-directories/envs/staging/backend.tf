terraform {
  backend "s3" {
    bucket       = "tfstate-111122223333-ap-south-1"
    key          = "shorty/staging/network.tfstate"
    region       = "ap-south-1"
    encrypt      = true
    use_lockfile = true
  }
}
