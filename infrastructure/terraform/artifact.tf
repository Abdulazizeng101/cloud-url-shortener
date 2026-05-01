resource "google_artifact_registry_repository" "docker_repo" {
  location      = var.region
  repository_id = "url-shortener-repo"
  description   = "Docker repository for URL Shortener microservices"
  format        = "DOCKER"
}

resource "google_artifact_registry_repository_iam_member" "access" {
  location   = google_artifact_registry_repository.docker_repo.location
  repository = google_artifact_registry_repository.docker_repo.name
  role       = "roles/artifactregistry.writer"

  member = "serviceAccount:${var.project_number}-compute@developer.gserviceaccount.com"
}