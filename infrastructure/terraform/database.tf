resource "google_sql_database_instance" "postgres" {
  name             = "url-shortener-db"
  database_version = "POSTGRES_15"
  region           = var.region

  settings {
    tier = "db-custom-1-3840"

    ip_configuration {
      ipv4_enabled    = false
      private_network = google_compute_network.main.id
    }

    backup_configuration {
      enabled = true
    }

    availability_type = "ZONAL"
  }

  deletion_protection = false
}
resource "google_sql_database" "app_db" {
  name     = "url_shortener"
  instance = google_sql_database_instance.postgres.name
}
resource "google_sql_user" "app_user" {
  name     = "appuser"
  instance = google_sql_database_instance.postgres.name
  password = "strong-password-change-me"
}