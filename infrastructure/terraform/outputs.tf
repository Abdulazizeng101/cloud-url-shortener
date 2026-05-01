output "vpc_name" {
  value = google_compute_network.main.name
}

output "gke_cluster_name" {
  value = google_container_cluster.primary.name
}

output "database_private_ip" {
  value = google_sql_database_instance.postgres.private_ip_address
}

output "artifact_repo" {
  value = google_artifact_registry_repository.docker_repo.name
}