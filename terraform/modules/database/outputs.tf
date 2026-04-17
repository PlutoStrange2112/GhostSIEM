output "instance_name"         { value = google_sql_database_instance.gosiem.name }
output "private_ip_address"    { value = google_sql_database_instance.gosiem.private_ip_address }
output "connection_name"       { value = google_sql_database_instance.gosiem.connection_name }
output "database_name"         { value = google_sql_database.gosiem.name }
output "app_user"              { value = google_sql_user.app.name }
