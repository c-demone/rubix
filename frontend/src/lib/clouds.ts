import type { AzureProperties, Resource } from "../types/ir"

/**
 * The settings that are Azure's own: they're under properties.azure. Everything
 * else means the same on another cloud. Mirror of AzureProperties in
 * backend/ir/schema.go; a Go test compares the two.
 */
const AZURE_KEYS = `
  accelerated_networking account_kind account_replication allow_blob_public_access availability_set backup_policy_id
  bastion_sku bastion_tunneling blob_containers blob_soft_delete_days boot_diagnostics caching_mode disk_sku
  enable_ddos_protection encryption_at_host encryption_key_id entra_kind entra_login entra_object_id existing_id
  file_share_access_tier file_share_sku firewall_allow firewall_tier hub_dns_by_policy hub_dns_servers hub_dns_zones
  hub_firewall_ip hub_peering hub_secured hub_side_ready identity_type idle_timeout_minutes image_accept_terms
  image_id image_plan image_urn kv_allowed_ips kv_keys kv_network kv_purge_protection_off kv_sku kv_soft_delete_days
  large_file_share_enabled lb_sku log_daily_cap_gb lustre_blob_container lustre_capacity_tib lustre_import_prefix
  lustre_logs_container lustre_throughput maintenance_day maintenance_time_utc min_tls_version pe_subresource
  pe_target_id private_endpoint_network_policies proximity_placement_group public_ip_sku role_actions
  role_assignable_at role_data_actions role_not_actions role_not_data_actions root_volume_sku service_endpoints
  shared_key_access size snapshot_id spot_eviction storage_network threat_intel_mode ultra_ssd_enabled
  use_remote_gateways vm_extensions zone_hub
`
const AZURE = new Set(AZURE_KEYS.trim().split(/\s+/))

/** Moves Azure's settings into their section, for a resource saved before format 2. What's in the section already wins. */
export function sectioned(r: Resource): Resource {
  const all = Object.entries(r.properties ?? {})
  const old = all.filter(([k]) => AZURE.has(k))
  if (!old.length) return r
  return { ...r, properties: { ...Object.fromEntries(all.filter(([k]) => !AZURE.has(k))), azure: { ...Object.fromEntries(old), ...r.properties.azure } } }
}

/** A copy of r with some of Azure's settings changed. Undefined removes one, and an empty section goes too. */
export function withAzure(r: Resource, patch: Partial<AzureProperties>): Resource {
  const azure = Object.fromEntries(Object.entries({ ...r.properties.azure, ...patch }).filter(([, v]) => v !== undefined))
  const properties = { ...r.properties, azure }
  if (!Object.keys(azure).length) delete (properties as Resource["properties"]).azure
  return { ...r, properties }
}
