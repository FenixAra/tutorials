environment = "prod"

buckets = {
  logs = {
    expire_days = 90
  }
  uploads = {
    versioning = true
  }
  backups = {
    versioning  = true
    expire_days = 365
  }
}
