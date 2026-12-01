# Only for generating a plan on a machine with no AWS account.
# Fake keys, and every call that would need AWS is skipped. Delete for real use.
provider "aws" {
  access_key                  = "mock"
  secret_key                  = "mock"
  skip_credentials_validation = true
  skip_requesting_account_id  = true
  skip_metadata_api_check     = true
  skip_region_validation      = true
}
