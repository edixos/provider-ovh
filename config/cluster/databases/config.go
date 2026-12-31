package databases

import "github.com/crossplane/upjet/v2/pkg/config"

const (
	shortGroup = "databases"
)

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("ovh_cloud_project_database", func(r *config.Resource) {
		r.ShortGroup = shortGroup
	})
	p.AddResourceConfigurator("ovh_cloud_project_database_database", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.References["cluster_id"] = config.Reference{
			TerraformName: "ovh_cloud_project_database",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_project_database_integration", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.References["cluster_id"] = config.Reference{
			TerraformName: "ovh_cloud_project_database",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_project_database_kafka_acl", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.References["cluster_id"] = config.Reference{
			TerraformName: "ovh_cloud_project_database",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_project_database_kafka_schemaregistryacl", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.References["cluster_id"] = config.Reference{
			TerraformName: "ovh_cloud_project_database",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_project_database_kafka_topic", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.References["cluster_id"] = config.Reference{
			TerraformName: "ovh_cloud_project_database",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_project_database_mongodb_user", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.References["cluster_id"] = config.Reference{
			TerraformName: "ovh_cloud_project_database",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_project_database_opensearch_pattern", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.References["cluster_id"] = config.Reference{
			TerraformName: "ovh_cloud_project_database",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_project_database_opensearch_user", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.References["cluster_id"] = config.Reference{
			TerraformName: "ovh_cloud_project_database",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_project_database_postgresql_user", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.References["cluster_id"] = config.Reference{
			TerraformName: "ovh_cloud_project_database",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_project_database_postgresql_connection_pool", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.References["cluster_id"] = config.Reference{
			TerraformName: "ovh_cloud_project_database",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_project_database_user", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.References["cluster_id"] = config.Reference{
			TerraformName: "ovh_cloud_project_database",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_project_database_prometheus", func(r *config.Resource) {
		r.ShortGroup = shortGroup
	})
	p.AddResourceConfigurator("ovh_cloud_project_database_mongodb_prometheus", func(r *config.Resource) {
		r.ShortGroup = shortGroup
	})
	p.AddResourceConfigurator("ovh_cloud_project_database_valkey_user", func(r *config.Resource) {
		r.ShortGroup = shortGroup
	})
	p.AddResourceConfigurator("ovh_cloud_project_database_clickhouse_user", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.References["cluster_id"] = config.Reference{
			TerraformName: "ovh_cloud_project_database",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_project_database_log_subscription", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.References["cluster_id"] = config.Reference{
			TerraformName: "ovh_cloud_project_database",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_managed_database", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "ManagedDatabase"
	})
	p.AddResourceConfigurator("ovh_cloud_managed_database_database", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "ManagedDatabaseDatabase"
		r.References["service_id"] = config.Reference{
			TerraformName: "ovh_cloud_managed_database",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_managed_database_user", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "ManagedDatabaseUser"
		r.References["service_id"] = config.Reference{
			TerraformName: "ovh_cloud_managed_database",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_managed_database_mongodb_user", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "ManagedDatabaseMongodbUser"
		r.References["service_id"] = config.Reference{
			TerraformName: "ovh_cloud_managed_database",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_managed_database_postgresql_user", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "ManagedDatabasePostgresqlUser"
		r.References["service_id"] = config.Reference{
			TerraformName: "ovh_cloud_managed_database",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_managed_database_valkey_user", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "ManagedDatabaseValkeyUser"
		r.References["service_id"] = config.Reference{
			TerraformName: "ovh_cloud_managed_database",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_managed_database_postgresql_connection_pool", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "ManagedDatabasePostgresqlConnectionPool"
		r.References["service_id"] = config.Reference{
			TerraformName: "ovh_cloud_managed_database",
		}
		r.References["database_id"] = config.Reference{
			TerraformName: "ovh_cloud_managed_database_database",
		}
		r.References["user_id"] = config.Reference{
			TerraformName: "ovh_cloud_managed_database_postgresql_user",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_managed_database_integration", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "ManagedDatabaseIntegration"
		r.References["service_id"] = config.Reference{
			TerraformName: "ovh_cloud_managed_database",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_managed_database_log_subscription", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "ManagedDatabaseLogSubscription"
		r.References["service_id"] = config.Reference{
			TerraformName: "ovh_cloud_managed_database",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_managed_database_prometheus", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "ManagedDatabasePrometheus"
		r.References["service_id"] = config.Reference{
			TerraformName: "ovh_cloud_managed_database",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_managed_database_mongodb_prometheus", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "ManagedDatabaseMongodbPrometheus"
		r.References["service_id"] = config.Reference{
			TerraformName: "ovh_cloud_managed_database",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_managed_analytics", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "ManagedAnalytics"
	})
	p.AddResourceConfigurator("ovh_cloud_managed_analytics_clickhouse_database", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "ManagedAnalyticsClickhouseDatabase"
		r.References["service_id"] = config.Reference{
			TerraformName: "ovh_cloud_managed_analytics",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_managed_analytics_clickhouse_user", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "ManagedAnalyticsClickhouseUser"
		r.References["service_id"] = config.Reference{
			TerraformName: "ovh_cloud_managed_analytics",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_managed_analytics_opensearch_user", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "ManagedAnalyticsOpensearchUser"
		r.References["service_id"] = config.Reference{
			TerraformName: "ovh_cloud_managed_analytics",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_managed_analytics_user", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "ManagedAnalyticsUser"
		r.References["service_id"] = config.Reference{
			TerraformName: "ovh_cloud_managed_analytics",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_managed_analytics_integration", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "ManagedAnalyticsIntegration"
		r.References["service_id"] = config.Reference{
			TerraformName: "ovh_cloud_managed_analytics",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_managed_analytics_log_subscription", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "ManagedAnalyticsLogSubscription"
		r.References["service_id"] = config.Reference{
			TerraformName: "ovh_cloud_managed_analytics",
		}
	})
	p.AddResourceConfigurator("ovh_cloud_managed_analytics_prometheus", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "ManagedAnalyticsPrometheus"
		r.References["service_id"] = config.Reference{
			TerraformName: "ovh_cloud_managed_analytics",
		}
	})
}
