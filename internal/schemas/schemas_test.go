package schemas

import (
	"strings"
	"testing"
)

// The bundled definitions load, in the order of appendix A 2.
func TestLoad(t *testing.T) {
	s, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tb := range s.Tables {
		names = append(names, tb.Name)
	}
	want := "devices interfaces static_routes users remote_access ntp_servers syslog_servers snmp_communities snmp_hosts " +
		"vrfs ospf_processes ospf_interfaces ospf_areas ospf_ranges ospf_redistribute " +
		"bgp_processes bgp_neighbors bgp_networks bgp_redistribute fhrp acls acl_entries prefix_lists nat_rules tracks " +
		"pppoe ipsec_tunnels ipsec_selectors tunnels dhcp_pools connections " +
		"qos_classes qos_class_matches qos_policies qos_bindings " +
		"route_policies as_path_lists community_lists " +
		"ipsec_proposals ipsec_settings " +
		"l2tpv3 l2tp_groups l2tp_users " +
		"vlans switchports lags l2_settings stp_vlans stack_members " +
		"ipv6_interfaces ipv6_ra_prefixes ipv6_routes ipv6_acl_entries ipv6_prefix_lists " +
		"ospfv3_processes ospfv3_interfaces ospfv3_areas bgp_ipv6_neighbors " +
		"snmp_users stp_instances mirror_sessions " +
		"time_ranges object_groups object_group_entries dhcp_options log_subsystems aaa_methods aaa_servers aaa_server_groups ospf_summaries bfd_templates " +
		"key_chains bfd_interfaces bridge_groups bgp_aggregates ospf_virtual_links ospfv3_redistribute bgp_ipv6_redistribute rip_processes rip_interfaces rip_redistribute " +
		"ipv6_fhrp eigrp_processes eigrp_interfaces eigrp_redistribute ip_services flow_records flow_exporters flow_monitors mac_static fw_zones " +
		"fw_zone_pairs fw_classes fw_class_matches fw_policies fw_parameters fw_inspect_rules fw_inspect_bindings fw_regex ppp_options dialer_watch_groups " +
		"pppoe_servers auth_classes auth_class_conditions auth_policy_rules service_templates fhs_policies vlan_fhs auth_settings stp_port_vlans igmp_snooping_vlans " +
		"igmp_snooping_static arp_acl_entries arp_inspection_filters vlan_map_entries vlan_filters mac_acl_entries lag_interfaces cellular_modems cellular_profiles netflow_settings " +
		"netflow_destinations dhcp_classes dhcp_pool_classes snmp_groups snmp_views mgmt_settings system_settings cpu_thresholds terminal_lines host_names " +
		"command_aliases command_privileges menus kron_policies kron_occurrences event_applets event_variables ssh_public_keys pki_trustpoints platform_lines " +
		"routing_settings bgp_vpn_neighbors extcommunity_lists eigrp_offsets eigrp_summary_metrics bfd_maps pim_rps multicast_routes msdp_peers " +
		"switch_qos_maps switch_qos_queues switch_qos_ports"
	if got := strings.Join(names, " "); got != want {
		t.Errorf("tables:\n got %s\nwant %s", got, want)
	}
	for _, tb := range s.Tables {
		dev := tb.DeviceColumn()
		if dev == "" && tb.Name != "connections" {
			t.Errorf("%s: no device column", tb.Name)
		}
		if dev != "" && tb.Key[0] != dev {
			t.Errorf("%s: the key does not start with the device", tb.Name)
		}
		for _, c := range tb.Columns {
			if c.Note.JA != "" && c.Note.EN == "" {
				t.Errorf("%s.%s: note without en", tb.Name, c.Name)
			}
		}
	}
	if c := s.Table("ipsec_tunnels").Column("esp_encryption"); c == nil || len(c.Values) != 8 || c.Values[7] != "null" {
		t.Errorf("esp_encryption = %+v", c)
	}
	if c := s.Table("users").Column("secret"); c == nil || !c.Secret {
		t.Error("users.secret is not secret")
	}
}
