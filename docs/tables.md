# パラメータブックのシートと列

このページは、プログラムが使っている定義から作っています（`go run ./cmd/docgen`）。手で直さないでください。

- シートの名前と見出しは、表示名でも内部名でも読みます
- 「必」= 必須。「キー」= 行を見分ける列（同じキーの行は 2 つ書けません）
- 「明示」= 空のときに、書き出し先のメーカーの既定値を埋めて必ず書き出す列
- どのシートも「機器」の列に、ホスト名・`*`（全機器）・`@グループ名` を書けます（「機器」と「接続」のシートを除く）

## シートの一覧

| シート | 内部名 | キー |
|---|---|---|
| [機器](#devices) | devices | hostname |
| [インタフェース](#interfaces) | interfaces | device、name |
| [スタティック経路](#static_routes) | static_routes | device、vrf、prefix、next_hop、out_if |
| [ユーザ](#users) | users | device、name |
| [遠隔ログイン](#remote_access) | remote_access | device |
| [NTP サーバ](#ntp_servers) | ntp_servers | device、server |
| [ログ転送先](#syslog_servers) | syslog_servers | device、server |
| [SNMP コミュニティ](#snmp_communities) | snmp_communities | device、community |
| [SNMP 通知先](#snmp_hosts) | snmp_hosts | device、host |
| [VRF](#vrfs) | vrfs | device、name |
| [OSPF](#ospf_processes) | ospf_processes | device、process_id |
| [OSPF インタフェース](#ospf_interfaces) | ospf_interfaces | device、process_id、if_name |
| [OSPF エリア](#ospf_areas) | ospf_areas | device、process_id、area |
| [OSPF 集約](#ospf_ranges) | ospf_ranges | device、process_id、area、prefix |
| [OSPF 再配布](#ospf_redistribute) | ospf_redistribute | device、process_id、source |
| [BGP](#bgp_processes) | bgp_processes | device、vrf |
| [BGP ネイバー](#bgp_neighbors) | bgp_neighbors | device、vrf、neighbor |
| [BGP 広告経路](#bgp_networks) | bgp_networks | device、vrf、prefix |
| [BGP 再配布](#bgp_redistribute) | bgp_redistribute | device、vrf、source |
| [冗長化（VRRP・HSRP）](#fhrp) | fhrp | device、if_name、group |
| [ACL](#acls) | acls | device、name |
| [ACL 行](#acl_entries) | acl_entries | device、acl、seq |
| [プレフィックスリスト](#prefix_lists) | prefix_lists | device、name、seq |
| [NAT](#nat_rules) | nat_rules | device、name |
| [回線監視](#tracks) | tracks | device、id |
| [PPPoE](#pppoe) | pppoe | device、name |
| [IPsec](#ipsec_tunnels) | ipsec_tunnels | device、name |
| [IPsec 対象通信](#ipsec_selectors) | ipsec_selectors | device、tunnel、seq |
| [トンネル](#tunnels) | tunnels | device、if_name |
| [DHCP](#dhcp_pools) | dhcp_pools | device、name |
| [接続](#connections) | connections | name |
| [QoS の見分け方](#qos_classes) | qos_classes | device、name |
| [QoS の見分け方の条件](#qos_class_matches) | qos_class_matches | device、class、seq |
| [QoS のポリシー](#qos_policies) | qos_policies | device、policy、class |
| [QoS の適用](#qos_bindings) | qos_bindings | device、if_name、direction |
| [経路制御の方針](#route_policies) | route_policies | device、name、seq |
| [AS パスのリスト](#as_path_lists) | as_path_lists | device、name、seq |
| [コミュニティのリスト](#community_lists) | community_lists | device、name、seq |
| [IPsec 追加の提案](#ipsec_proposals) | ipsec_proposals | device、tunnel、phase、seq |
| [IPsec の全体設定](#ipsec_settings) | ipsec_settings | device |
| [L2 延伸（L2TPv3）](#l2tpv3) | l2tpv3 | device、if_name |
| [L2TP](#l2tp_groups) | l2tp_groups | device、name |
| [L2TP 接続ユーザ](#l2tp_users) | l2tp_users | device、group、name |
| [VLAN](#vlans) | vlans | device、vlan_id |
| [スイッチポート](#switchports) | switchports | device、if_name |
| [LAG のメンバー](#lags) | lags | device、if_name |
| [L2 の全体設定](#l2_settings) | l2_settings | device |
| [VLAN ごとのスパニングツリー](#stp_vlans) | stp_vlans | device、vlans |
| [スタックのメンバー](#stack_members) | stack_members | device、member |
| [IPv6 インタフェース](#ipv6_interfaces) | ipv6_interfaces | device、if_name |
| [RA のプレフィックス](#ipv6_ra_prefixes) | ipv6_ra_prefixes | device、if_name、prefix |
| [IPv6 スタティック経路](#ipv6_routes) | ipv6_routes | device、vrf、prefix、next_hop、out_if |
| [IPv6 フィルタ](#ipv6_acl_entries) | ipv6_acl_entries | device、acl、seq |
| [IPv6 プレフィックスリスト](#ipv6_prefix_lists) | ipv6_prefix_lists | device、name、seq |
| [OSPFv3](#ospfv3_processes) | ospfv3_processes | device、process_id |
| [OSPFv3 インタフェース](#ospfv3_interfaces) | ospfv3_interfaces | device、process_id、if_name |
| [OSPFv3 エリア](#ospfv3_areas) | ospfv3_areas | device、process_id、area |
| [BGP IPv6 ネイバー](#bgp_ipv6_neighbors) | bgp_ipv6_neighbors | device、vrf、neighbor |
| [SNMP ユーザ（版 3）](#snmp_users) | snmp_users | device、name |
| [MSTP のインスタンス](#stp_instances) | stp_instances | device、instance |
| [ポートミラー](#mirror_sessions) | mirror_sessions | device、session |
| [時間帯](#time_ranges) | time_ranges | device、name、seq |
| [オブジェクトグループ](#object_groups) | object_groups | device、name |
| [オブジェクトグループの中身](#object_group_entries) | object_group_entries | device、group、seq |
| [DHCP のオプション](#dhcp_options) | dhcp_options | device、pool、code |
| [ログの対象ごとの重要度](#log_subsystems) | log_subsystems | device、subsystem |
| [AAA の方式](#aaa_methods) | aaa_methods | device、kind、service、level、list |
| [AAA のサーバ](#aaa_servers) | aaa_servers | device、protocol、name |
| [AAA のサーバグループ](#aaa_server_groups) | aaa_server_groups | device、protocol、name |
| [OSPF 外部経路の集約](#ospf_summaries) | ospf_summaries | device、process_id、prefix |
| [BFD のひな形](#bfd_templates) | bfd_templates | device、name |
| [キーチェーン](#key_chains) | key_chains | device、name、key_id |
| [BFD のインタフェース](#bfd_interfaces) | bfd_interfaces | device、if_name |
| [ブリッジグループ](#bridge_groups) | bridge_groups | device、group |
| [BGP 集約経路](#bgp_aggregates) | bgp_aggregates | device、vrf、prefix |
| [OSPF バーチャルリンク](#ospf_virtual_links) | ospf_virtual_links | device、process_id、area、router_id |
| [OSPFv3 再配布の指定](#ospfv3_redistribute) | ospfv3_redistribute | device、process_id、source |
| [BGP IPv6 再配布の指定](#bgp_ipv6_redistribute) | bgp_ipv6_redistribute | device、source |
| [RIP](#rip_processes) | rip_processes | device、family |
| [RIP インタフェース](#rip_interfaces) | rip_interfaces | device、family、if_name |
| [RIP 再配布](#rip_redistribute) | rip_redistribute | device、family、source |
| [冗長化（IPv6 の VRRP）](#ipv6_fhrp) | ipv6_fhrp | device、if_name、group |
| [EIGRP](#eigrp_processes) | eigrp_processes | device、family、vrf |
| [EIGRP インタフェース](#eigrp_interfaces) | eigrp_interfaces | device、family、if_name |
| [EIGRP 再配布](#eigrp_redistribute) | eigrp_redistribute | device、family、vrf、source |
| [IP サービスの全体設定](#ip_services) | ip_services | device |
| [フローの記録の形](#flow_records) | flow_records | device、name |
| [フローの送り先](#flow_exporters) | flow_exporters | device、name |
| [フローの監視](#flow_monitors) | flow_monitors | device、name |
| [固定の MAC アドレス](#mac_static) | mac_static | device、mac、vlan |
| [ファイアウォールのゾーン](#fw_zones) | fw_zones | device、name |
| [ゾーンの組](#fw_zone_pairs) | fw_zone_pairs | device、name |
| [ファイアウォールの見分け方](#fw_classes) | fw_classes | device、name |
| [ファイアウォールの見分け方の条件](#fw_class_matches) | fw_class_matches | device、class、seq |
| [ファイアウォールのポリシー](#fw_policies) | fw_policies | device、policy、class |
| [ファイアウォールの検査の設定](#fw_parameters) | fw_parameters | device、kind、name |
| [古い検査の規則（CBAC）](#fw_inspect_rules) | fw_inspect_rules | device、name、protocol |
| [古い検査の適用（CBAC）](#fw_inspect_bindings) | fw_inspect_bindings | device、if_name、direction |
| [ファイアウォールの正規表現](#fw_regex) | fw_regex | device、name、seq |
| [PPP の細かい設定](#ppp_options) | ppp_options | device、if_name |
| [回線の見張り](#dialer_watch_groups) | dialer_watch_groups | device、group |
| [PPPoE の受け口](#pppoe_servers) | pppoe_servers | device、name |
| [認証の条件](#auth_classes) | auth_classes | device、name |
| [認証の条件の中身](#auth_class_conditions) | auth_class_conditions | device、class、seq |
| [認証の進め方](#auth_policy_rules) | auth_policy_rules | device、policy、event、class_seq、action_seq |
| [認証のサービスのテンプレート](#service_templates) | service_templates | device、name |
| [端末の守りのポリシー](#fhs_policies) | fhs_policies | device、kind、name |
| [VLAN の端末の守り](#vlan_fhs) | vlan_fhs | device、vlans |
| [認証と機器追跡の全体設定](#auth_settings) | auth_settings | device |
| [ポートの VLAN ごとのスパニングツリー](#stp_port_vlans) | stp_port_vlans | device、if_name、kind、ids |
| [VLAN ごとの IGMP スヌーピング](#igmp_snooping_vlans) | igmp_snooping_vlans | device、vlan |
| [マルチキャストの固定のメンバー](#igmp_snooping_static) | igmp_snooping_static | device、vlan、group、if_name |
| [ARP の ACL](#arp_acl_entries) | arp_acl_entries | device、acl、seq |
| [ARP 検査の ACL](#arp_inspection_filters) | arp_inspection_filters | device、vlans |
| [VLAN のアクセスマップ](#vlan_map_entries) | vlan_map_entries | device、map、seq |
| [VLAN のアクセスマップを掛ける VLAN](#vlan_filters) | vlan_filters | device、map |
| [MAC の ACL](#mac_acl_entries) | mac_acl_entries | device、acl、seq |
| [LAG の IF の設定](#lag_interfaces) | lag_interfaces | device、if_name |
| [携帯の回線のモデム](#cellular_modems) | cellular_modems | device、controller |
| [携帯の回線の接続先](#cellular_profiles) | cellular_profiles | device、controller、profile_id |
| [NetFlow の全体設定（従来の形）](#netflow_settings) | netflow_settings | device |
| [NetFlow の送り先（従来の形）](#netflow_destinations) | netflow_destinations | device、address、port |
| [DHCP のクラス](#dhcp_classes) | dhcp_classes | device、name |
| [DHCP のプールのクラス](#dhcp_pool_classes) | dhcp_pool_classes | device、pool、seq |
| [SNMP グループ](#snmp_groups) | snmp_groups | device、name、version、security_level、context |
| [SNMP ビュー](#snmp_views) | snmp_views | device、name、oid |
| [管理の全体設定](#mgmt_settings) | mgmt_settings | device |
| [機器の動きの全体設定](#system_settings) | system_settings | device |
| [CPU 使用率の知らせ](#cpu_thresholds) | cpu_thresholds | device、type |
| [端末の線の設定](#terminal_lines) | terminal_lines | device、line |
| [名前とアドレスの対応](#host_names) | host_names | device、vrf、name |
| [コマンドの別名](#command_aliases) | command_aliases | device、mode、alias |
| [コマンドの権限の段](#command_privileges) | command_privileges | device、mode、command |
| [メニュー](#menus) | menus | device、name、seq |
| [決まった時刻に打つコマンド](#kron_policies) | kron_policies | device、name、seq |
| [コマンドを打つ予定](#kron_occurrences) | kron_occurrences | device、name |
| [出来事で動く手順](#event_applets) | event_applets | device、name、seq |
| [手順が使う変数](#event_variables) | event_variables | device、name |
| [SSH の公開鍵](#ssh_public_keys) | ssh_public_keys | device、user |
| [証明書の置き場所](#pki_trustpoints) | pki_trustpoints | device、name |
| [機種固有の設定](#platform_lines) | platform_lines | device、if_name、section、line |
| [経路の全体設定](#routing_settings) | routing_settings | device |
| [BGP VPN ネイバー](#bgp_vpn_neighbors) | bgp_vpn_neighbors | device、family、neighbor |
| [拡張コミュニティのリスト](#extcommunity_lists) | extcommunity_lists | device、name、seq |
| [EIGRP メトリックの上乗せ](#eigrp_offsets) | eigrp_offsets | device、family、vrf、direction、if_name |
| [EIGRP 集約経路のメトリック](#eigrp_summary_metrics) | eigrp_summary_metrics | device、family、vrf、prefix |
| [BFD の直結でない相手](#bfd_maps) | bfd_maps | device、vrf、destination、source |
| [マルチキャストの集合点（RP）](#pim_rps) | pim_rps | device、vrf、address |
| [マルチキャストの静的な経路](#multicast_routes) | multicast_routes | device、source |
| [MSDP の相手](#msdp_peers) | msdp_peers | device、peer |
| [スイッチの QoS の対応表](#switch_qos_maps) | switch_qos_maps | device、kind、map_name、from_value |
| [スイッチの QoS の待ち行列](#switch_qos_queues) | switch_qos_queues | device、direction、queue_set、queue |
| [スイッチの QoS（ポート）](#switch_qos_ports) | switch_qos_ports | device、if_name |

## 機器

<a id="devices"></a>内部名 `devices`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| ホスト名 | hostname | 文字 | ○ | ○ |  | 機器の名前。全シートの「機器」列の参照先 |
| メーカー | vendor | 文字 | ○ |  |  | メーカーパックの ID。例 cisco_ios、nec_ix コンフィグには書きません |
| 機種 | model | 文字 |  |  |  | パックの機種定義の ID。空でも生成できるが、新旧対照表（ポート）の案とポートの検査が使えない コンフィグには書きません |
| OS 版 | os_version | 文字 |  |  |  | コンフィグには書きません |
| グループ | group | 文字。複数可 |  |  |  | @グループ名 で行をまとめて当てるための名前。複数はカンマで区切る コンフィグには書きません |
| 拠点 | site | 文字 |  |  |  | コンフィグには書きません |
| ドメイン名 | domain_name | 文字 |  |  |  |  |
| DNS サーバ | name_servers | IPv4 か IPv6 のアドレス。複数可 |  |  |  | IPv4 か IPv6 のアドレス |
| 時刻帯 | timezone | 文字 |  |  |  | 例 JST +9。名前は省ける（+9）。分があれば +5:30 |
| 特権パスワード | enable_secret | 秘密の値 |  |  |  | 画面とレポートでは伏せます |
| パスワードの形 | secret_form | 選択（plain、hashed、encrypted） |  |  |  | 取り込んだ値がハッシュのとき hashed、機器が戻せる形で暗号化した値のとき encrypted。別メーカーへは引き継げない |
| SNMP 設置場所 | snmp_location | 文字 |  |  |  |  |
| SNMP 連絡先 | snmp_contact | 文字 |  |  |  |  |
| IPv6 の転送 | ipv6_routing | 有効・無効 |  |  |  | IPv6 のパケットを転送する（ルータとして動かす）。メーカーによっては書く行がない |
| バナー | banner | 文章 |  |  |  | ログインの前に出す文 |
| 機器自身の通信のポリシールーティング | local_policy_route | 文字 |  |  |  | 機器が自分で出す通信に当てる、経路制御の方針の名前 |
| バナー（接続したとき） | banner_motd | 文章 |  |  |  | つないだ端末に、ログインの前に出す文（motd） |
| バナー（ログインの後） | banner_exec | 文章 |  |  |  | ログインの後に出す文 |
| パスワードを暗号化して保存 | password_encryption | 有効・無効 |  |  |  | コンフィグの中のパスワードを、機器が暗号化して保存する |
| ログの時刻の付け方 | log_timestamp | 選択（datetime、time、uptime） |  |  |  | datetime = 日付と時刻、time = 時刻だけ、uptime = 起動してからの時間 |
| ログの時刻に足すもの | log_timestamp_options | 選択（msec、localtime、show_timezone、year）。複数可 |  |  |  | msec = ミリ秒、localtime = 機器の時刻帯、show_timezone = 時刻帯の名前、year = 年 |
| デバッグの時刻の付け方 | debug_timestamp | 選択（datetime、uptime） |  |  |  | デバッグの表示の時刻をログと分けるメーカーで使う |
| デバッグの時刻に足すもの | debug_timestamp_options | 選択（msec、localtime、show_timezone、year）。複数可 |  |  |  |  |
| 機器内にログを溜める | log_buffer | 有効・無効 |  |  |  |  |
| 機器内ログの大きさ（バイト） | log_buffer_size | 数（1〜） |  |  |  |  |
| 機器内ログがいっぱいのとき | log_buffer_mode | 選択（cyclic、one_time） |  |  |  | cyclic = 古いものから上書き、one_time = 止める |
| ログに残す重要度 | log_severity | 選択（emergencies、alerts、critical、errors、warnings、notifications、informational、debugging） |  |  |  | 機器がログに残す、いちばん低い重要度 |
| コンソールの無操作切断（分） | console_timeout | 数（0〜） |  |  |  |  |
| コンソールの無操作切断（秒の端数） | console_timeout_sec | 数（0〜59） |  |  |  |  |
| NTP サーバとして動く | ntp_serve | 有効・無効 |  |  |  | ほかの機器からの時刻の問い合わせに答える |
| 転送のキャッシュ | forward_cache | 有効・無効 |  |  |  | 転送を速くするキャッシュを使う（行が要るメーカーだけが書く） |
| 転送のキャッシュ（IPv6） | forward_cache_ipv6 | 有効・無効 |  |  |  | IPv6 の転送を速くするキャッシュを使う（行が要るメーカーだけが書く） |
| DNS サーバの VRF | name_servers_vrf | 参照（vrfs.name） |  |  |  | 空 = VRF なし。DNS サーバはすべて同じ VRF |
| 備考 | note | 文字 |  |  |  | 生成には使わない コンフィグには書きません |
| 機器自身の通信のポリシールーティング（IPv6） | local_policy_route_v6 | 文字 |  |  |  | 機器が自分で出す IPv6 の通信に当てる経路制御の方針の名前 |
| VRRP の版（IPv4） | vrrp_version | 選択（2、3） |  |  |  | 空 = 2。3 = 機器全体を VRRPv3 にする（Cisco の fhrp version vrrp v3。IPv6 の VRRP に要る） |
| AAA を使う | aaa | 有効・無効 |  |  |  | 認証・許可・記録を AAA の方式（AAA の方式の表）で行う |
| AAA の記録の番号の付け方 | aaa_session_id | 選択（common、unique） |  |  |  | common = 1 つのつなぎの記録に同じ番号、unique = 記録ごとに別の番号 |
| 設定のコマンドも許可を確かめる | aaa_authz_config | 有効・無効 |  |  |  | AAA の許可（対象 commands）を、設定のコマンドにも当てる |
| コンソールも許可を確かめる | aaa_authz_console | 有効・無効 |  |  |  |  |
| TACACS+ の送信元 IF | tacacs_source_if | IF 名 |  |  |  | サーバグループに送信元 IF が無いときに使う |
| RADIUS の送信元 IF | radius_source_if | IF 名 |  |  |  | サーバグループに送信元 IF が無いときに使う |
| TACACS+ の共有鍵（全体） | tacacs_key | 秘密の値 |  |  |  | 自分の鍵を持たない TACACS+ のサーバに使う 画面とレポートでは伏せます |
| 名前を DNS で引く | dns_lookup | 有効・無効 |  |  |  | 無効 = 打った語をホスト名として DNS に問い合わせない |
| DNS の問い合わせの送信元 IF | dns_lookup_source_if | IF 名 |  |  |  |  |
| Web の管理（HTTP） | http_server | 有効・無効 |  |  |  | 機器の Web の画面を HTTP で開ける |
| Web の管理（HTTPS） | https_server | 有効・無効 |  |  |  |  |
| Web の管理の認証 | http_auth | 選択（local、enable、aaa） |  |  |  | local = 機器のユーザ、enable = 特権パスワード、aaa = AAA のログインの方式 |
| Web の管理の接続元の制限 | http_acl | 参照（acls.name） |  |  |  |  |
| SCP でファイルを受ける | scp_server | 有効・無効 |  |  |  |  |
| FTP の送信元 IF | ftp_source_if | IF 名 |  |  |  |  |
| TFTP の送信元 IF | tftp_source_if | IF 名 |  |  |  |  |
| コンソールに出すログ | log_console | 選択（off、emergencies、alerts、critical、errors、warnings、notifications、informational、debugging） |  |  |  | コンソールに出す、いちばん低い重要度。off = 出さない |
| 遠隔ログインの端末に出すログ | log_monitor | 選択（off、emergencies、alerts、critical、errors、warnings、notifications、informational、debugging） |  |  |  | 遠隔ログインの端末に出す、いちばん低い重要度。off = 出さない |
| ログに付ける送り元の名前 | log_origin | 選択（hostname、ip、ipv6、string） |  |  |  | 転送するログの頭に付けるもの。string は「送り元の名前（文字）」の文字 |
| 送り元の名前（文字） | log_origin_text | 文字 |  |  |  |  |
| ログの 1 秒あたりの上限 | log_rate_limit | 数（1〜10000） |  |  |  |  |
| 上限を当てない重要度 | log_rate_limit_except | 選択（emergencies、alerts、critical、errors、warnings、notifications、informational、debugging） |  |  |  | この重要度とそれより重いログには上限を当てない |
| ログに通し番号を付ける | log_sequence | 有効・無効 |  |  |  |  |
| 入ってきた TCP のつなぎを確かめ続ける | tcp_keepalives_in | 有効・無効 |  |  |  | 相手が黙って消えたつなぎ（遠隔ログインなど）を切る |
| 出ていく TCP のつなぎを確かめ続ける | tcp_keepalives_out | 有効・無効 |  |  |  |  |
| NTP の親として動く階層 | ntp_master | 数（1〜15） |  |  |  | 外の時刻が無くても、自分の時計をこの階層の時刻として配る |
| NTP の時刻をハードの時計に書く | ntp_update_calendar | 有効・無効 |  |  |  |  |
| NTP の制限（同期も応答もする相手） | ntp_acl_peer | 文字 |  |  |  |  |
| NTP の制限（応答と制御の問い合わせ） | ntp_acl_serve | 文字 |  |  |  |  |
| NTP の制限（時刻の問い合わせだけ） | ntp_acl_serve_only | 文字 |  |  |  |  |
| NTP の制限（制御の問い合わせだけ） | ntp_acl_query_only | 文字 |  |  |  |  |
| 夏時間の名前 | summer_time_zone | 文字 |  |  |  | 空 = 夏時間なし |
| 夏時間の決まり | summer_time_rule | 文字 |  |  |  | recurring（毎年。後ろに週・曜日・月・時刻・分のずれを書ける）か date（その年だけ）の書き方。例 recurring last Sun Mar 2:00 last Sun Oct 3:00 60 |
| ハードの時計を正しい時刻とみなす | calendar_valid | 有効・無効 |  |  |  |  |
| 設定の控えの置き場所 | archive_path | 文字 |  |  |  | 例 flash:archive。控えのファイル名の頭になる |
| 設定の控えの数 | archive_max | 数（1〜14） |  |  |  |  |
| 設定の控えを取る間隔（分） | archive_period | 数（1〜） |  |  |  |  |
| 起動するソフトウェア | boot_system | 文字。複数可 |  |  |  | 試す順に、ソフトウェアのファイル（例 flash:sample-image.bin）。機種ごとに違う |
| 送る SNMP 通知の種類 | snmp_traps | 文字。複数可 |  |  |  | 通知の種類（メーカーの語）。1 行の語を : でつなぐ（例 snmp:linkdown:linkup、config）。all = 全部 |
| コンソールでログと入力を分ける | console_logging_sync | 有効・無効 |  |  |  | 打っている途中の行にログを割り込ませない |
| コンソールの AAA のリスト | console_auth_list | 文字 |  |  |  | コンソールのログインに使う AAA のログインの方式のリスト名。空 = default |
| 生成先の OS 版 | target_os_version | 文字 |  |  |  | 生成したコンフィグを入れる機器の OS の版（例 10.4）。空 = 分からない。メーカーパックが、この版に無い機能を止める（G-615）。空なら、版で入った機能を書いたことを知らせる（G-616）。取り込みでは入れない（「OS 版」は取り込んだ機器の版） コンフィグには書きません |
| 生成先のシリーズ | target_series | 文字 |  |  |  | 生成したコンフィグを入れる機器のシリーズ（例 QX-S4200G）。空 = 分からない。メーカーパックが、そのシリーズに無い機能を止める（G-607）。空なら、シリーズによっては無い機能を書いたことを知らせる（G-617）。取り込みでは入れない コンフィグには書きません |

## インタフェース

<a id="interfaces"></a>内部名 `interfaces`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| IF 名 | name | IF 名 | ○ | ○ |  | メーカーの正式な書き方。例 GigabitEthernet0/0/0 |
| 種類 | kind | 選択（physical、subif、loopback、tunnel、dialer、vlan、lag、bvi、other） |  |  |  | 空なら名前から決める コンフィグには書きません |
| 説明 | description | 文字 |  |  |  |  |
| 有効 | enabled | 有効・無効 | ○ |  | ○ | 無効 = shutdown |
| IPv4 アドレス | ipv4 | IPv4 アドレス/長さ。ほかに dhcp、negotiated、unnumbered:* |  |  |  | 例 192.0.2.1/30。dhcp、negotiated、unnumbered:<IF 名> も書ける |
| IPv4 セカンダリ | ipv4_secondary | IPv4 アドレス/長さ。複数可 |  |  |  |  |
| IPv6 アドレス | ipv6 | IPv6 アドレス/長さ。複数可 |  |  |  |  |
| VRF | vrf | 参照（vrfs.name） |  |  |  |  |
| VLAN 番号（サブ IF） | encap_vlan | 数（1〜4094） |  |  |  |  |
| タグなしの VLAN（サブ IF） | encap_native | 有効・無効 |  |  |  | このサブ IF の VLAN を、タグを付けずに送る（ネイティブ VLAN） |
| タグの種別（TPID） | encap_tpid | 文字 |  |  |  | 16 進数。空 = 8100 |
| VLAN 番号（VLAN の IF） | vlan_id | 数（1〜4094） |  |  |  | この IF が L3 の口になる VLAN の番号。取り込みが IF 名から入れる。別メーカーへ書き換えるときに、ポートの VLAN と IF を結ぶ コンフィグには書きません |
| ブリッジグループ | bridge_group | 数（1〜65535） |  |  |  | 同じ番号の IF どうしを L2 でつなぐ。BVI の行に書くと、そのグループの L3 の口になる |
| 対向機器 | peer_device | 文字 |  |  |  | このポートの先につながる機器のホスト名。両端の VLAN・LAG のチェック（X-381〜）に使う。生成には使わない コンフィグには書きません |
| 対向 IF | peer_if | 文字 |  |  |  | 対向機器の側の IF 名 コンフィグには書きません |
| 内側の VLAN（二重タグ） | encap_inner_vlans | 文字。複数可 |  |  |  | サブ IF が受ける二重タグの内側の VLAN。例 200、100-199,201-600。any = ほかのサブ IF にないものすべて。「VLAN 番号（サブ IF）」が外側 |
| タグ付きフレームの最小の長さ | dot1q_min_frame | 数（64〜1522） |  |  |  | タグ付きで送るフレームの最小の長さ（オクテット） |
| サブ IF の数の上限 | max_subinterfaces | 数（1〜） |  |  |  | このポートに作れるサブ IF の数を増やす（対応する機種だけ。ポートの基本 IF の行に書く） |
| ブリッジの保護ポート | bridge_protected | 有効・無効 |  |  |  | 同じブリッジグループの保護ポートどうしは通信させない |
| このポートで覚える MAC の数 | bridge_table_size | 数（1〜） |  |  |  | ブリッジグループの中で、このポートが覚える MAC アドレスの数の上限 |
| CDP | cdp | 有効・無効 |  |  |  | この IF で CDP を送受信する。空 = 機器の既定 |
| LLDP を送る | lldp_transmit | 有効・無効 |  |  |  | 空 = 機器の既定 |
| LLDP を受ける | lldp_receive | 有効・無効 |  |  |  | 空 = 機器の既定 |
| ループ検出 | loop_detect | 有効・無効 |  |  |  | 検出用のフレームを送り、戻ってきたらループとみなす |
| ループを見つけたときの動作 | loop_detect_action | 選択（shutdown、none） |  |  |  | shutdown = ポートを止める。none = 知らせるだけ |
| ループ検出からの復帰（秒） | loop_detect_restore | 数（0〜86400） |  |  |  | 止めたポートを自動で戻すまでの秒。0 = 戻さない |
| タグなしフレームの既定の優先度 | qos_default_priority | 数（0〜7） |  |  |  | 内蔵スイッチのポートが、優先度のないフレームに付ける優先度（0〜7） |
| 内蔵スイッチの送信の順序 | switch_qos_scheduler | 選択（strict、wfq） |  |  |  | strict = 優先度の高い順。wfq = 重み付き。内蔵スイッチの基本 IF の行に書く |
| ルータ側ポートの既定の優先度 | switch_router_priority | 数（0〜7） |  |  |  | 内蔵スイッチとルータの間のポートの、既定の優先度（0〜7）。内蔵スイッチの基本 IF の行に書く |
| MTU | mtu | 数 |  |  |  |  |
| IP MTU | ip_mtu | 数 |  |  |  |  |
| TCP MSS 調整 | tcp_mss | 数。ほかに auto |  |  |  | 数か auto（MTU から機器が決める） |
| 速度 | speed | 選択（auto、10、100、1000、2500、5000、10000） |  |  |  | 単位は Mbps |
| 二重 | duplex | 選択（auto、full、half） |  |  |  |  |
| 自動交渉で名乗る速度 | speed_advertise | 選択（10、100、1000、2500、5000）。複数可 |  |  |  | 速度が auto のとき、相手に名乗る速度を絞る（Mbps） |
| 速度の自動交渉を止める | speed_nonegotiate | 有効・無効 |  |  |  | 光のポートなどで、自動交渉をせずに決まった速度で動かす |
| MDI の向き | mdi | 選択（mdi、mdix） |  |  |  | ケーブルの結線の向きを決め打ちにする。空 = 機器の既定 |
| 帯域（kbps） | bandwidth | 数 |  |  |  | 経路計算用の値 |
| 入力 ACL | acl_in | 参照（acls.name） |  |  |  |  |
| 出力 ACL | acl_out | 参照（acls.name） |  |  |  |  |
| 入力 ACL（2 つ目以降） | acl_in_more | 参照（acls.name）。複数可 |  |  |  | 入力 ACL の後に、書いた順で見る ACL |
| 出力 ACL（2 つ目以降） | acl_out_more | 参照（acls.name）。複数可 |  |  |  | 出力 ACL の後に、書いた順で見る ACL |
| NAT の向き | nat_role | 選択（inside、outside） |  |  |  | メーカーによっては使わない |
| DHCP 中継先 | dhcp_relay | IPv4 アドレス。複数可 |  |  |  |  |
| 代理 ARP | proxy_arp | 有効・無効 |  |  |  |  |
| ポリシールーティング | policy_route | 文字 |  |  |  | この IF に入ってくる通信に当てる、経路制御の方針の名前 |
| ポートの説明 | port_description | 文字 |  |  |  | ポートと IF が別のメーカーの、ポートの側の説明。「ポート名.0」の行に書く |
| 遅延（経路計算用。10 マイクロ秒） | delay | 数（1〜） |  |  |  | 経路の計算（EIGRP など）に使う値。実際の遅れは変わらない |
| 負荷の集計間隔（秒） | load_interval | 数（5〜600） |  |  |  | IF の使用率などを平均する時間。空 = 機器の既定（300 秒） |
| リンク断を知らせるまでの待ち（ミリ秒） | carrier_delay_ms | 数（0〜60000） |  |  |  | リンクが落ちてから、上の機能に知らせるまで待つ時間。空 = 機器の既定 |
| キープアライブの間隔（秒） | keepalive | 数（0〜32767）。ほかに off |  |  |  | 回線の生き死にを見る信号の間隔。off = 送らない。空 = 機器の既定。トンネル IF はシート「トンネル」の監視間隔に書く |
| ICMP リダイレクトを送る | icmp_redirects | 有効・無効 |  |  |  | 空 = 機器の既定 |
| ICMP 到達不能を送る | icmp_unreachables | 有効・無効 |  |  |  | 空 = 機器の既定 |
| ICMP マスク応答を送る | icmp_mask_reply | 有効・無効 |  |  |  | 空 = 機器の既定（送らない） |
| ダイレクトブロードキャストを転送する | directed_broadcast | 有効・無効 |  |  |  | この IF のネットワーク宛てのブロードキャストを、ほかの網から来たものでも流す。空 = 機器の既定（流さない） |
| ローカル代理 ARP | local_proxy_arp | 有効・無効 |  |  |  | 同じ網の中の端末どうしの ARP にも、この機器が答える（端末どうしを直接話させない網） |
| 送信元の確かめ（uRPF） | urpf | 選択（strict、loose） |  |  |  | 受けたパケットの送信元に、経路があるかを確かめて、なければ捨てる。strict = この IF から返る経路があること、loose = どこかに経路があること |
| uRPF でデフォルト経路も認める | urpf_allow_default | 有効・無効 |  |  |  |  |
| uRPF で自分あての ping を認める | urpf_allow_self_ping | 有効・無効 |  |  |  |  |
| uRPF で落ちたときに見る ACL | urpf_acl | 文字 |  |  |  | 確かめに落ちたパケットのうち、この ACL が許すものは通す（番号の ACL） |
| 断片の組み立て（向き） | virtual_reassembly | 選択（in、out）。複数可 |  |  |  | 断片になったパケットを、機器の中で組み立てて検査する向き（NAT・ファイアウォール用） |
| 高速転送（ファストスイッチング） | route_cache | 有効・無効 |  |  |  | 無効 = 1 つずつ CPU で転送する（古い機器の切り分け用）。空 = 機器の既定 |
| 高速転送（CEF） | route_cache_cef | 有効・無効 |  |  |  | 空 = 機器の既定（有効） |
| 同じ IF へ戻す通信も高速転送 | route_cache_same_if | 有効・無効 |  |  |  |  |
| ポリシールーティングも高速転送 | route_cache_policy | 有効・無効 |  |  |  |  |
| マルチキャストの高速転送 | mroute_cache | 有効・無効 |  |  |  | 空 = 機器の既定 |
| フローの統計を取る向き（NetFlow） | flow_collect | 選択（ingress、egress）。複数可 |  |  |  | この IF の通信を、フローの統計（NetFlow）に入れる向き。送り先はコレクタの設定 |
| アプリケーションの統計（NBAR） | nbar_discovery | 有効・無効 |  |  |  | この IF の通信を、アプリケーションごとに数える |
| IP アカウンティング | ip_accounting | 選択（output_packets、access_violations）。複数可 |  |  |  | output_packets = 送ったパケットを送信元・宛先ごとに数える、access_violations = ACL で止めたパケットを数える |
| ARP の生存時間（秒） | arp_timeout | 数（0〜） |  |  |  | 空 = 機器の既定 |
| 受信の待ち行列の長さ | hold_queue_in | 数（0〜65535） |  |  |  | パケットの数。空 = 機器の既定 |
| 送信の待ち行列の長さ | hold_queue_out | 数（0〜65535） |  |  |  | パケットの数。空 = 機器の既定 |
| リンクの上下をログに残す | log_link_status | 有効・無効 |  |  |  | 空 = 機器の既定（残す） |
| リンクの上下を SNMP で知らせる | snmp_link_trap | 有効・無効 |  |  |  | 空 = 機器の既定（知らせる）。送り先は SNMP の設定 |
| 自動交渉（ルータのギガのポート） | negotiation | 有効・無効 |  |  |  | 速度・二重を相手と決める（ルータのポートの書き方。スイッチのポートは「速度の自動交渉を止める」）。空 = 機器の既定 |
| 使うコネクタ | media_type | 選択（rj45、sfp、gbic、auto_select） |  |  |  | 銅線（rj45）と光（sfp・gbic）の両方を持つポートで、使う方。auto_select = 挿した方。空 = 機器の既定 |
| ケーブルの結線を自動で合わせる | mdix_auto | 有効・無効 |  |  |  | 空 = 機器の既定（合わせる） |
| フロー制御（受けたとき止まる） | flow_control_receive | 選択（on、off、desired） |  |  |  | 相手のポーズフレームを受けたら送るのを待つ。desired = 相手に合わせる。空 = 機器の既定 |
| フロー制御（混んだら止めてもらう） | flow_control_send | 選択（on、off、desired） |  |  |  | 混んだとき相手にポーズフレームを送る。空 = 機器の既定 |
| VLAN の IF をポートの状態に合わせて上げ下げ | autostate | 有効・無効 |  |  |  | 無効 = VLAN にポートが 1 つも上がっていなくても、VLAN の IF を上げたままにする。空 = 機器の既定（合わせる） |
| DHCP 中継先の VRF | dhcp_relay_vrf | 文字 |  |  |  | DHCP 中継先が、この IF と違う VRF にあるとき、その VRF の名前。global = VRF のない表 |
| DHCP で名乗る ID（IF） | dhcp_client_id | IF 名 |  |  |  | アドレスを DHCP でもらうとき、この IF の MAC アドレスを ID として名乗る |
| MPLS のラベル転送 | mpls_ip | 有効・無効 |  |  |  | この IF でラベルを付けた通信を転送する。Cisco だけ |
| ラベルを配るプロトコル | mpls_label_protocol | 選択（ldp、tdp、both） |  |  |  | 空 = 機器全体の設定に従う。Cisco だけ |
| MPLS の MTU | mpls_mtu | 数（64〜65535） |  |  |  | ラベルを付けたパケットの MTU。Cisco だけ |
| マルチキャストの経路制御（PIM） | pim_mode | 選択（sparse、sparse_dense、dense） |  |  |  | この IF で PIM を動かすモード。sparse = スパースモード、sparse_dense = 集合点の分かるグループはスパース・ほかはデンス、dense = デンスモード（sparse_dense・dense は Cisco だけ） |
| HSRP で IF の本来の MAC アドレスを使う | hsrp_use_bia | 有効・無効 |  |  |  | 仮想 MAC アドレスの代わりに、IF の焼き込みのアドレスを使う。Cisco だけ |
| HSRP を始めるまでの待ち（秒） | hsrp_delay_minimum | 数（0〜10000） |  |  |  | IF が上がってから HSRP を始めるまで。Cisco だけ |
| 起動後に HSRP を始めるまでの待ち（秒） | hsrp_delay_reload | 数（0〜10000） |  |  |  | 機器の起動の後。「HSRP を始めるまでの待ち」がある行にだけ書ける。Cisco だけ |
| IGMP の版 | igmp_version | 選択（1、2、3） |  |  |  | 端末とやりとりする IGMP の版。空 = 機器の既定 |
| 機器が自分で加わるグループ | igmp_join_groups | IPv4 アドレス。複数可 |  |  |  | 機器そのものがこのマルチキャストのグループを受ける（ping の応答など）。Cisco だけ |
| 端末がいなくても流すグループ | igmp_static_groups | 文字。複数可 |  |  |  | IGMP の参加が無くても、このグループの通信をこの IF へ流す。グループのアドレスか *（Cisco だけ。全部のグループ） |
| 加われるグループ（ACL） | igmp_access_group | 参照（acls.name） |  |  |  | この IF の端末が加われるグループを言う ACL。Cisco だけ |
| 備考 | note | 文字 |  |  |  | 生成には使わない コンフィグには書きません |
| MOP を使う | mop_enabled | 有効・無効 |  |  |  | DECnet の保守用のプロトコル（MOP）。空 = 機器の既定（Cisco のイーサネットの IF は有効） |
| MOP の識別の通知を送る | mop_sysid | 有効・無効 |  |  |  | MOP の、機器を知らせる定期の通知。空 = 機器の既定（Cisco は送る） |
| PIM の代表ルータ（DR）の優先度 | pim_dr_priority | 数（0〜4294967294） |  |  |  | 大きいほどこの IF の網の代表ルータ（DR）に選ばれる。空 = 機器の既定（1）。Cisco だけ（NEC IX はアドレスの大きいルータが DR） |
| PIM の Hello の間隔（秒） | pim_query_interval | 数（1〜65535） |  |  |  | 空 = 機器の既定（30）。Cisco だけ（NEC IX は 30 秒で決まっている） |
| PIM の隣になれるルータ（ACL） | pim_neighbor_filter | 参照（acls.name） |  |  |  | 標準 ACL で拒否したルータとは PIM の隣にならない。空 = どのルータとも。Cisco だけ |
| BSR の知らせを通さない | pim_bsr_border | 有効・無効 |  |  |  | この IF で BSR の知らせを送りも受けもしない（ほかのドメインとの境目）。Cisco だけ |
| PIM を受け身にする | pim_passive | 有効・無効 |  |  |  | この IF ではマルチキャストを流し IGMP を受けるが、PIM の隣を作らない。Cisco だけ |
| マルチキャストの境目（ACL） | multicast_boundary | 参照（acls.name） |  |  |  | この ACL で拒否したグループ（や送信元とグループ）の通信を、この IF で通さない。Cisco だけ |
| マルチキャストの境目の効かせ方 | multicast_boundary_option | 選択（filter_autorp、in、out） |  |  |  | filter_autorp = Auto-RP の知らせからも拒否したグループを除く、in = 入ってくる通信だけ、out = 参加（Join・IGMP）だけ。空 = 両方の向き。前の列がある行だけ。Cisco だけ |
| IGMP の問い合わせの間隔（秒） | igmp_query_interval | 数（1〜65535） |  |  |  | 空 = 機器の既定（Cisco 60、NEC IX 125）。Cisco は 1〜18000、NEC IX は 2〜65535 |
| IGMP の問い合わせへの応答を待つ時間（秒） | igmp_query_max_response_time | 数（1〜25） |  |  |  | 空 = 機器の既定（10） |
| IGMP で受け付けるグループの数の上限 | igmp_limit | 数（1〜64000） |  |  |  | この IF の端末の参加で作る状態の数の上限。空 = 上限なし。Cisco だけ |
| IGMP の上限に数えないグループ（ACL） | igmp_limit_except_acl | 参照（acls.name） |  |  |  | 前の列がある行だけ。Cisco だけ |
| 新しい版の IGMP の端末にすぐ版を知らせる | igmp_notify | 有効・無効 |  |  |  | この機器より新しい版の参加を受けたら、すぐに問い合わせを送って、端末を機器の版に切り替えさせる。NEC IX だけ（ip igmp version … notify） |

## スタティック経路

<a id="static_routes"></a>内部名 `static_routes`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| VRF | vrf | 参照（vrfs.name） |  | ○ |  | 空 = VRF なし（全体の経路表） |
| 宛先 | prefix | IPv4 ネットワーク | ○ | ○ |  | 例 192.0.2.0/24。デフォルト経路は 0.0.0.0/0 |
| ネクストホップ | next_hop | IPv4 アドレス。ほかに dhcp |  | ○ |  | dhcp と書くと、DHCP でもらったゲートウェイ |
| 出力 IF | out_if | IF 名。ほかに Null* |  | ○ |  | 捨てる経路の Null0 などは、インタフェースの表に行がなくてもよい |
| 優先度（distance） | distance | 数（1〜255） |  |  |  |  |
| 回線監視 | track | 参照（tracks.id） |  |  |  |  |
| 説明 | description | 文字 |  |  |  |  |
| タグ | tag | 数（0〜） |  |  |  | 再配布のときに、経路制御の方針の「条件: タグ」で見分ける印 |
| メトリック | metric | 数（1〜255） |  |  |  | NEC IX だけ |
| IF が落ちても残す | permanent | 有効・無効 |  |  |  | Cisco と NEC QX |
| つながっている間だけ有効 | connected_only | 有効・無効 |  |  |  | NEC IX だけ（つなぎに行く IF の経路） |
| ネクストホップを全体の経路表で引く | next_hop_global | 有効・無効 |  |  |  | VRF の経路だけ。Cisco だけ |
| マルチキャストの確認だけに使う | multicast | 有効・無効 |  |  |  | Cisco だけ |
| ネクストホップを BFD で監視 | bfd | 有効・無効 |  |  |  | 有効 = ネクストホップを BFD で見て、断のあいだ経路を使わない。出力 IF とネクストホップの両方が要る。Cisco だけ |

## ユーザ

<a id="users"></a>内部名 `users`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| ユーザ名 | name | 文字 | ○ | ○ |  |  |
| 権限 | privilege | 文字 |  |  |  | admin、operator か、メーカーの値（数値など） |
| パスワード | secret | 秘密の値 |  |  |  | 「パスワードなしで入れる」が有効の行のほかは必須 画面とレポートでは伏せます |
| パスワードの形 | secret_form | 選択（plain、hashed、encrypted） |  |  |  | 取り込んだ値がハッシュのとき hashed。機器が戻せる形で暗号化した値は encrypted |
| 使える接続方式 | services | 選択（terminal、ssh、telnet、ftp）。複数可 |  |  |  | ユーザごとに使える方式を決める機器だけ。terminal = コンソール。空 = 機器の既定 |
| 元に戻せる形で持つ | reversible | 有効・無効 |  |  |  | 機器がパスワードそのものを使う認証（PPP の CHAP の相手）のユーザは有効にする |
| ハッシュの方式 | hash_algorithm | 選択（md5、sha256、scrypt） |  |  |  | 平文で書いたパスワードを、機器がどの方式でハッシュにするか。空 = 機器の既定 |
| パスワードなしで入れる | nopassword | 有効・無効 |  |  |  |  |
| ログインしたら自動で打つコマンド | autocommand | 文字 |  |  |  | このコマンドを打って、つなぎを切る |
| 外へつなぐ先の制限 | acl | 文字 |  |  |  | このユーザの線に当てる ACL の番号 |
| 使えるコマンドの範囲（ビュー） | view | 文字 |  |  |  |  |
| 1 回だけ使える | one_time | 有効・無効 |  |  |  | 1 度ログインしたら、このユーザを消す |
| 自動のコマンドの後も切らない | nohangup | 有効・無効 |  |  |  |  |
| 中断の文字を効かせない | noescape | 有効・無効 |  |  |  |  |

## 遠隔ログイン

<a id="remote_access"></a>内部名 `remote_access`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 許可する方式 | protocols | 選択（ssh、telnet）。複数可 | ○ |  |  |  |
| SSH の版 | ssh_version | 選択（1、2） |  |  |  |  |
| 接続元の制限 | acl | 参照（acls.name） |  |  |  |  |
| 接続元の制限（SSH だけ） | acl_ssh | 参照（acls.name） |  |  |  | 方式で制限が違うときだけ。同じなら「接続元の制限」に書く |
| 接続元の制限（Telnet だけ） | acl_telnet | 参照（acls.name） |  |  |  | 方式で制限が違うときだけ。同じなら「接続元の制限」に書く |
| 無操作切断（分） | idle_timeout | 数 |  |  |  |  |
| 認証 | auth | 選択（local、password、aaa） |  |  |  | aaa の中身は追加コンフィグに書く |
| 回線パスワード | line_password | 秘密の値 |  |  |  | 画面とレポートでは伏せます |
| 無操作切断（秒の端数） | idle_timeout_sec | 数（0〜59） |  |  |  |  |
| 線の範囲 | lines | 文字。複数可 |  |  |  | この設定を入れる遠隔ログインの線（仮想端末）の番号の範囲。0-4、5-15 のように書く。空 = メーカーの既定の範囲。線を番号で持たないメーカーは使わない |
| AAA のリスト | auth_list | 文字 |  |  |  | 認証 aaa のときに使う、AAA のログインの方式のリスト名。空 = default |
| SSH の応答を待つ時間（秒） | ssh_timeout | 数（1〜120） |  |  |  |  |
| SSH の認証をやり直せる回数 | ssh_retries | 数（0〜5） |  |  |  |  |
| SSH の送信元 IF | ssh_source_if | IF 名 |  |  |  |  |
| ログと入力を分ける | logging_sync | 有効・無効 |  |  |  | 打っている途中の行にログを割り込ませない |

## NTP サーバ

<a id="ntp_servers"></a>内部名 `ntp_servers`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| サーバ | server | 文字 | ○ | ○ |  | アドレスか名前 |
| 優先 | prefer | 有効・無効 |  |  |  |  |
| 送信元 IF | source_if | IF 名 |  |  |  |  |
| VRF | vrf | 参照（vrfs.name） |  |  |  |  |
| 認証の鍵番号 | auth_key_id | 数（1〜4294967295） |  |  |  | このサーバを確かめる鍵の番号。空 = 認証しない |
| 認証の鍵 | auth_key | 秘密の値 |  |  |  | その番号の鍵（MD5）。同じ番号の行は同じ鍵にする 画面とレポートでは伏せます |
| 対等の相手 | peer | 有効・無効 |  |  |  | 有効 = 互いに時刻を合わせる相手（サーバではない） |
| NTP の版 | version | 数（1〜4） |  |  |  |  |
| 問い合わせの間隔の下限（2 の何乗秒） | minpoll | 数（4〜17） |  |  |  |  |
| 問い合わせの間隔の上限（2 の何乗秒） | maxpoll | 数（4〜17） |  |  |  |  |
| 届くときはまとめて送る | burst | 有効・無効 |  |  |  |  |
| 始めにまとめて送る | iburst | 有効・無効 |  |  |  | 始めの同期を速くする |
| 問い合わせのやり直し回数 | retry | 数（1〜255） |  |  |  | 応答が無いときに、同じサーバへ問い合わせ直す回数。空 = 機器の既定 |
| 応答を待つ時間（秒） | timeout | 数（1〜1024） |  |  |  | 応答が無いと決めるまでの時間。空 = 機器の既定 |
| 優先度 | priority | 数（1〜255） |  |  |  | 同期を取るサーバの順位（NEC IX の priority）。空 = 機器の既定 |

## ログ転送先

<a id="syslog_servers"></a>内部名 `syslog_servers`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 転送先 | server | 文字 | ○ | ○ |  | アドレスか名前 |
| ファシリティ | facility | 文字 |  |  |  |  |
| 重要度 | severity | 選択（emergencies、alerts、critical、errors、warnings、notifications、informational、debugging） |  |  |  | この重要度以上を送る |
| 送信元 IF | source_if | IF 名 |  |  |  |  |
| VRF | vrf | 参照（vrfs.name） |  |  |  |  |
| 送り方 | transport | 選択（udp、tcp） |  |  |  | 空 = 機器の既定（udp） |
| ポート | port | 数（1〜65535） |  |  |  | 「送り方」と一緒に書く。空 = 機器の既定（udp 514、tcp 601） |

## SNMP コミュニティ

<a id="snmp_communities"></a>内部名 `snmp_communities`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| コミュニティ | community | 秘密の値 | ○ | ○ |  | 画面とレポートでは伏せます |
| 権限 | access | 選択（ro、rw） |  |  |  |  |
| 接続元の制限 | acl | 参照（acls.name） |  |  |  |  |
| 見せるビュー | view | 文字 |  |  |  | SNMP ビューの名前。空 = 全部 |
| 接続元の制限（IPv6） | ipv6_acl | 文字 |  |  |  |  |

## SNMP 通知先

<a id="snmp_hosts"></a>内部名 `snmp_hosts`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 通知先 | host | IPv4 か IPv6 のアドレス | ○ | ○ |  | IPv4 か IPv6 のアドレス |
| 版 | version | 選択（1、2c、3） |  |  |  |  |
| コミュニティ | community | 秘密の値 |  |  |  | 画面とレポートでは伏せます |
| 送信元 IF | source_if | IF 名 |  |  |  |  |
| セキュリティの段（版 3） | security_level | 選択（noauth、auth、priv） |  |  |  | 版 3 の通知で使う段。noauth = 認証なし、auth = 認証あり、priv = 認証と暗号化。版 3 の行の「コミュニティ」には SNMP ユーザの名前を書く |
| 通知の種類 | notify_type | 選択（traps、informs） |  |  |  | traps = 送りきり、informs = 相手の確認を待つ。空 = 機器の既定（traps） |
| ポート | udp_port | 数（0〜65535） |  |  |  | 空 = 162 |
| VRF | vrf | 参照（vrfs.name） |  |  |  |  |
| 送る通知 | traps | 文字。複数可 |  |  |  | この通知先に送る通知の種類（メーカーの語）。空 = 全部 |

## VRF

<a id="vrfs"></a>内部名 `vrfs`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  |  |
| RD | rd | 文字 |  |  |  |  |
| 説明 | description | 文字 |  |  |  |  |
| 取り込むルートターゲット | rt_import | 文字。複数可 |  |  |  | 64496:100 の形。Cisco と NEC QX |
| 付けるルートターゲット | rt_export | 文字。複数可 |  |  |  | 64496:100 の形。Cisco と NEC QX |
| 取り込む経路の方針 | import_map | 文字 |  |  |  | VRF に取り込む経路を絞る・値を付ける経路制御の方針。Cisco だけ |
| IPv6 も使う | ipv6 | 有効・無効 |  |  |  | 有効 = この VRF で IPv6 の経路も持つ（Cisco の address-family ipv6） |
| 取り込むルートターゲット（IPv6） | rt6_import | 文字。複数可 |  |  |  | 64496:100 の形。Cisco だけ |
| 付けるルートターゲット（IPv6） | rt6_export | 文字。複数可 |  |  |  | 64496:100 の形。Cisco だけ |
| 出す経路の方針 | export_map | 文字 |  |  |  | VRF から出す経路に値を付ける経路制御の方針の名前。Cisco だけ |
| 経路数の上限 | max_routes | 数（1〜4294967295） |  |  |  | VRF に入れる経路の数の上限。Cisco だけ |
| 上限の警告を出す割合（%） | max_routes_threshold | 数（1〜100） |  |  |  | この割合で警告を出し、上限を超えた経路は入れない。「上限は警告だけ」とどちらか 1 つ |
| 上限は警告だけ | max_routes_warning_only | 有効・無効 |  |  |  | 上限を超えても経路を入れ、警告だけ出す |
| マルチキャストを転送する | multicast_routing | 有効・無効 |  |  |  | この VRF で IP マルチキャストを転送する。Cisco だけ |

## OSPF

<a id="ospf_processes"></a>内部名 `ospf_processes`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| プロセス番号 | process_id | 数 | ○ | ○ |  | 番号を持たないメーカーでは 1 |
| VRF | vrf | 参照（vrfs.name） |  |  |  |  |
| ルータ ID | router_id | IPv4 アドレス |  |  | ○ |  |
| 基準帯域（Mbps） | reference_bandwidth | 数 |  |  |  |  |
| 既定を受動にする | passive_default | 有効・無効 |  |  |  |  |
| デフォルト経路の広告 | default_originate | 選択（none、when_present、always） |  |  |  |  |
| 広告のメトリック | default_metric | 数 |  |  |  |  |
| 隣接の変化の記録 | log_adjacency | 選択（detail、off） |  |  |  | 空 = 機器の既定。detail = 状態が変わるたびに記録、off = 記録しない（Cisco） |
| 広告のメトリックの種類 | default_metric_type | 選択（1、2） |  |  |  | デフォルト経路の広告に付ける外部経路の種類。空 = 機器の既定（2） |
| デフォルト経路の広告の条件 | default_filter | 文字 |  |  |  | 条件にする経路制御の方針の名前 |
| 通過させない（最大メトリックで広告） | max_metric | 有効・無効 |  |  |  | 有効 = 自分を通る経路を、ほかのルータに選ばせない（保守のとき）。Cisco だけ |
| 優先度（distance） | distance | 数（1〜255） |  |  |  | OSPF の経路ぜんぶの優先度。種類ごとの 3 列とどちらか |
| 優先度（エリア内の経路） | distance_intra | 数（1〜255） |  |  |  |  |
| 優先度（エリア間の経路） | distance_inter | 数（1〜255） |  |  |  |  |
| 優先度（外部経路） | distance_external | 数（1〜255） |  |  |  |  |
| 経路表に入れる経路の絞り込み（プレフィックスリスト） | filter_in_prefix_list | 参照（prefix_lists.name） |  |  |  | OSPF で学んだ経路のうち、経路表に入れるものを絞る |
| 経路表に入れる経路の絞り込み（ACL） | filter_in_acl | 参照（acls.name） |  |  |  | Cisco だけ |
| 経路表に入れる経路の絞り込み（経路制御の方針） | filter_in_policy | 文字 |  |  |  |  |
| SPF の計算を始めるまでの待ち（ミリ秒） | spf_start | 数（1〜600000） |  |  |  | 変化を受けてから最初の計算までの待ち。3 つの SPF の列は組で書く。空 = 機器の既定 |
| SPF の計算の間隔（ミリ秒） | spf_hold | 数（1〜600000） |  |  |  | 続けて計算するときの最小の間隔 |
| SPF の計算の間隔の上限（ミリ秒） | spf_max | 数（1〜600000） |  |  |  |  |
| LSA を作るまでの待ち（ミリ秒） | lsa_start | 数（0〜600000） |  |  |  | 同じ LSA を作り直すまでの待ち。3 つの LSA の列は組で書く。Cisco だけ |
| LSA を作る間隔（ミリ秒） | lsa_hold | 数（1〜600000） |  |  |  |  |
| LSA を作る間隔の上限（ミリ秒） | lsa_max | 数（1〜600000） |  |  |  |  |
| 起動後に通過させない時間（秒） | max_metric_on_startup | 数（5〜86400） |  |  |  | 起動してからこの秒数だけ、自分を通る経路をほかのルータに選ばせない。Cisco だけ |
| 起動後 BGP がそろうまで通過させない | max_metric_wait_bgp | 有効・無効 |  |  |  | 有効 = 起動してから BGP の経路がそろうまで（最長 600 秒）通過させない。Cisco だけ |
| グレースフルリスタート | graceful_restart | 選択（ietf、cisco） |  |  |  | 再起動の間も転送を続け、隣のルータに経路を保ってもらう方式。ietf = RFC 3623、cisco = Cisco の方式。空 = しない |
| 隣の再起動を手助けする | gr_helper | 有効・無効 |  |  |  | 無効 = 隣のルータのグレースフルリスタート（IETF）を手助けしない。空 = 機器の既定（手助けする） |
| 全部の IF で BFD | bfd_all | 有効・無効 |  |  |  | 有効 = OSPF を動かす全部の IF で、隣の断を BFD で早く見つける |
| RFC 1583 と同じ経路の選び方 | rfc1583_compatible | 有効・無効 |  |  |  | 外部経路の選び方を古い RFC 1583 に合わせる。空 = 機器の既定（Cisco は有効） |
| VRF-Lite で使う | vrf_lite | 有効・無効 |  |  |  | 有効 = VRF の中の OSPF で、MPLS VPN の PE としての確かめをしない（PE でない機器の VRF で、経路を受け取れるようにする）。Cisco だけ |
| 再配布の既定のメトリック | redist_default_metric | 数（1〜） |  |  |  | 再配布の行にメトリックが無いときに使うメトリック |
| 同じ LSA を受け付ける最小間隔（ミリ秒） | lsa_arrival | 数（0〜600000） |  |  |  | 空 = 機器の既定（1000）。Cisco だけ |
| LSA を流す間隔（ミリ秒） | pacing_flood | 数（5〜100） |  |  |  | 空 = 機器の既定（33）。Cisco だけ |
| LSA をまとめて更新する間隔（秒） | pacing_lsa_group | 数（10〜1800） |  |  |  | 空 = 機器の既定（240）。Cisco だけ |
| LSA を再送する間隔（ミリ秒） | pacing_retransmission | 数（5〜200） |  |  |  | 空 = 機器の既定（66）。Cisco だけ |
| 再起動を待ってもらう時間（秒） | gr_restart_interval | 数（1〜1800） |  |  |  | グレースフルリスタートが ietf のとき。空 = 機器の既定（120） |
| 隣の再起動を手助けする（Cisco 方式） | gr_cisco_helper | 有効・無効 |  |  |  | 無効 = Cisco 方式の再起動の手助けをしない。空 = 機器の既定（する） |
| TTL で隣との距離を確かめる | ttl_security | 有効・無効 |  |  |  | 全部の IF で、TTL の小さい OSPF のパケットを捨てる。Cisco だけ |
| TTL で確かめる距離（ホップ数） | ttl_security_hops | 数（1〜254） |  |  |  | 「TTL で隣との距離を確かめる」が有効の行にだけ書ける。空 = 1 |
| つなぎの網を広告しない | prefix_suppression | 有効・無効 |  |  |  | ループバックと受動の IF のほかの、IF のネットワークを広告しない。Cisco だけ |
| LDP がそろうまで経路に使わない | mpls_ldp_sync | 有効・無効 |  |  |  | LDP のラベルがそろうまで、その IF を経路に使わない。Cisco だけ |
| OSPF の IF で LDP を動かす | mpls_ldp_autoconfig | 有効・無効 |  |  |  | この OSPF の全部の IF で LDP を有効にする。Cisco だけ |

## OSPF インタフェース

<a id="ospf_interfaces"></a>内部名 `ospf_interfaces`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| プロセス番号 | process_id | 数 | ○ | ○ |  |  |
| IF 名 | if_name | IF 名 | ○ | ○ |  |  |
| エリア | area | 文字 | ○ |  | ○ | 0 と 0.0.0.0 は同じ値として扱う |
| コスト | cost | 数 |  |  |  |  |
| 優先度 | priority | 数（0〜255） |  |  |  |  |
| Hello 間隔（秒） | hello | 数 |  |  | ○ |  |
| Dead 間隔（秒） | dead | 数 |  |  | ○ |  |
| 網の種類 | network_type | 選択（broadcast、point_to_point、nbma、point_to_multipoint） |  |  | ○ |  |
| 受動 | passive | 有効・無効 |  |  |  |  |
| 認証 | auth_type | 選択（none、simple、md5、hmac_md5、key_chain） |  |  | ○ | hmac_md5 は、md5 と別の語として持つ機器だけ（NEC QX の hmac-md5）。key_chain = 「認証のキーチェーン」の鍵で（Cisco だけ） |
| 認証の鍵番号 | auth_key_id | 数 |  |  |  |  |
| 認証の鍵 | auth_key | 秘密の値 |  |  |  | 画面とレポートでは伏せます |
| 認証のキーチェーン | auth_key_chain | 参照（key_chains.name） |  |  |  | 認証が key_chain のとき。鍵はキーチェーンの表に書く。Cisco だけ |
| BFD | bfd | 有効・無効 |  |  |  | 有効 = この IF の隣の断を BFD で早く見つける |
| MTU の違いを無視 | mtu_ignore | 有効・無効 |  |  |  | 有効 = 隣と MTU が違っても隣接になる |
| 再送の間隔（秒） | retransmit | 数（1〜65535） |  |  |  |  |
| 送信の遅れ（秒） | transmit_delay | 数（1〜65535） |  |  |  |  |
| LSA を送らない | database_filter_out | 有効・無効 |  |  |  | 有効 = この IF から LSA を送らない（ハブ・スポークで、スポークに経路を流さないとき）。Cisco だけ |
| つなぎっぱなしにしない回線として扱う | demand_circuit | 有効・無効 |  |  |  | 定期の Hello と LSA の更新を止める。Cisco だけ |
| 変わらない LSA を流し直さない | flood_reduction | 有効・無効 |  |  |  | Cisco だけ |
| TTL で隣との距離を確かめる | ttl_security | 有効・無効 |  |  |  | 無効 = プロセスで全部の IF に有効にしたものを、この IF だけ外す。Cisco だけ |
| TTL で確かめる距離（ホップ数） | ttl_security_hops | 数（1〜254） |  |  |  | 「TTL で隣との距離を確かめる」が有効の行にだけ書ける |

## OSPF エリア

<a id="ospf_areas"></a>内部名 `ospf_areas`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| プロセス番号 | process_id | 数 | ○ | ○ |  |  |
| エリア | area | 文字 | ○ | ○ |  |  |
| 種類 | type | 選択（normal、stub、totally_stub、nssa、totally_nssa） |  |  | ○ |  |
| 既定経路のコスト | default_cost | 数 |  |  |  |  |
| エリアの認証 | auth | 選択（simple、md5） |  |  |  | エリアの全部の IF で使う認証。IF の行に認証があれば、そちらが先。鍵は IF の行に書く |
| NSSA に再配布の経路を入れない | nssa_no_redistribution | 有効・無効 |  |  |  | 有効 = エリア境界のルータで、再配布した経路をほかのエリアにだけ入れる |
| NSSA にデフォルト経路を入れる | nssa_default_originate | 有効・無効 |  |  |  | 有効 = NSSA にデフォルト経路（タイプ 7）を広告する |
| NSSA のデフォルト経路のメトリック | nssa_default_metric | 数 |  |  |  |  |
| NSSA のデフォルト経路のメトリックの種類 | nssa_default_metric_type | 選択（1、2） |  |  |  |  |
| エリアに入れる集約経路の絞り込み | filter_in | 参照（prefix_lists.name） |  |  |  | エリア境界のルータが、このエリアに入れる経路（タイプ 3）をプレフィックスリストで絞る |
| エリアから出す集約経路の絞り込み | filter_out | 参照（prefix_lists.name） |  |  |  | このエリアからほかのエリアへ出す経路（タイプ 3）を絞る |

## OSPF 集約

<a id="ospf_ranges"></a>内部名 `ospf_ranges`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| プロセス番号 | process_id | 数 | ○ | ○ |  |  |
| エリア | area | 文字 | ○ | ○ |  |  |
| 集約する範囲 | prefix | IPv4 ネットワーク | ○ | ○ |  |  |
| 広告する | advertise | 有効・無効 |  |  |  |  |
| 集約経路のコスト | cost | 数（0〜16777215） |  |  |  | 空 = 中の経路から決める |

## OSPF 再配布

<a id="ospf_redistribute"></a>内部名 `ospf_redistribute`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| プロセス番号 | process_id | 数 | ○ | ○ |  |  |
| 再配布の元 | source | 選択（connected、static、bgp、rip） | ○ | ○ |  |  |
| メトリック | metric | 数 |  |  |  |  |
| メトリックの種類 | metric_type | 選択（1、2） |  |  |  |  |
| 経路制御の条件 | filter | 文字 |  |  |  | 経路制御の方針の表の名前。方針を追加コンフィグに書くときは、その名前 |
| タグ | tag | 数（0〜） |  |  |  | 再配布した経路に付ける印 |

## BGP

<a id="bgp_processes"></a>内部名 `bgp_processes`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| VRF | vrf | 参照（vrfs.name） |  | ○ |  | 空 = VRF なし（全体の経路表） |
| AS 番号 | asn | 数 | ○ |  |  |  |
| ルータ ID | router_id | IPv4 アドレス |  |  | ○ |  |
| Keepalive（秒） | keepalive | 数 |  |  |  |  |
| Hold（秒） | holdtime | 数 |  |  |  |  |
| ネイバーの変化を記録 | log_neighbor_changes | 有効・無効 |  |  |  |  |
| IPv6 の広告経路 | ipv6_networks | IPv6 ネットワーク。複数可 |  |  |  |  |
| IPv6 の再配布 | ipv6_redistribute | 選択（connected、static、ospf）。複数可 |  |  |  |  |
| 優先度（eBGP の経路） | distance_ebgp | 数（1〜255） |  |  |  | 空 = 機器の既定（20）。Cisco は 3 つを組で書く |
| 優先度（iBGP の経路） | distance_ibgp | 数（1〜255） |  |  |  | 空 = 機器の既定（200） |
| 優先度（自分で作った経路） | distance_local | 数（1〜255） |  |  |  | 空 = 機器の既定（200）。Cisco だけ |
| ローカルプリファレンスの既定値 | default_local_preference | 数（0〜） |  |  |  | 空 = 機器の既定（100） |
| 同じ経路はルータ ID で選ぶ | bestpath_compare_routerid | 有効・無効 |  |  |  | 有効 = eBGP の同じ条件の経路を、先に届いた順でなくルータ ID の小さい方で選ぶ。VRF が空の行だけ |
| MED の無い経路をいちばん悪く | bestpath_med_missing_as_worst | 有効・無効 |  |  |  | 有効 = MED を持たない経路を、MED が最大の経路とみなす。VRF が空の行だけ |
| コンフェデレーションの中で MED を比べる | bestpath_med_confed | 有効・無効 |  |  |  | VRF が空の行だけ |
| 別の AS の経路の MED も比べる | always_compare_med | 有効・無効 |  |  |  | VRF が空の行だけ |
| MED を AS ごとにまとめて比べる | deterministic_med | 有効・無効 |  |  |  | VRF が空の行だけ |
| グレースフルリスタート | graceful_restart | 有効・無効 |  |  |  | 有効 = 再起動の間も相手に経路を保ってもらう。VRF が空の行だけ |
| 再起動を待つ時間（秒） | gr_restart_time | 数（1〜3600） |  |  |  |  |
| 古い経路を残す時間（秒） | gr_stalepath_time | 数（1〜3600） |  |  |  |  |
| クラスタ ID | cluster_id | 文字 |  |  |  | ルートリフレクタのクラスタ ID。192.0.2.1 の形か数。空 = ルータ ID。VRF が空の行だけ |
| コンフェデレーションの AS 番号 | confed_id | 数（1〜） |  |  |  | 外から見える AS 番号。VRF が空の行だけ。Cisco だけ |
| コンフェデレーションの仲間の AS | confed_peers | 数（1〜）。複数可 |  |  |  | 同じコンフェデレーションのほかの AS 番号。Cisco だけ |
| リンク断で eBGP をすぐ切る | fast_external_fallover | 有効・無効 |  |  |  | 空 = 機器の既定（Cisco は有効）。無効 = リンクが落ちても Hold の時間まで待つ。VRF が空の行だけ |
| 受け付ける Hold の下限（秒） | min_holdtime | 数（0〜65535） |  |  |  | 相手がこれより短い Hold を言ってきたら、つながない。VRF が空の行だけ。Cisco だけ |
| AS パスの長さの上限 | maxas_limit | 数（1〜254） |  |  |  | これより長い AS パスの経路を捨てる。VRF が空の行だけ。Cisco だけ |
| 経路の抑制（ダンプニング） | dampening | 有効・無効 |  |  |  | 有効 = 何度も出たり消えたりする経路を、しばらく使わない |
| 抑制の半減期（分） | dampening_half_life | 数（1〜45） |  |  |  | 抑制の 4 つの数は組で書く。空 = 機器の既定 |
| 抑制を解く値 | dampening_reuse | 数（1〜20000） |  |  |  |  |
| 抑制を始める値 | dampening_suppress | 数（1〜20000） |  |  |  |  |
| 抑制の最長（分） | dampening_max_suppress | 数（1〜255） |  |  |  |  |
| 経路表に入れるときの方針 | table_map | 文字 |  |  |  | BGP の経路を経路表に入れるときに当てる経路制御の方針。Cisco だけ |
| 方針で経路表に入れる経路を絞る | table_map_filter | 有効・無効 |  |  |  | 有効 = 方針が deny した経路を経路表に入れない |
| 等コストで使う経路の数（eBGP） | max_paths | 数（1〜32） |  |  |  |  |
| 等コストで使う経路の数（iBGP） | max_paths_ibgp | 数（1〜32） |  |  |  |  |
| 再配布でデフォルト経路も出す | default_originate | 有効・無効 |  |  |  | 有効 = 再配布で、デフォルト経路も BGP に入れる |
| 再配布の既定のメトリック | redist_default_metric | 数（0〜） |  |  |  |  |
| ネイバーは IPv4 の経路を自動で交換する | default_ipv4_unicast | 有効・無効 |  |  |  | 無効 = ネイバーごとに「IPv4 の経路を交換する」を決める（Cisco の no bgp default ipv4-unicast）。空 = 機器の既定（自動で交換する）。VRF が空の行にだけ書く |
| 経路を見直す間隔（秒） | scan_time | 数（5〜60） |  |  |  | 空 = 機器の既定（60）。Cisco だけ |
| AS パスの長さを比べない | bestpath_as_path_ignore | 有効・無効 |  |  |  | 最良経路を選ぶとき AS パスの長さを見ない。Cisco だけ |
| 等コストで使う経路の数（eBGP と iBGP を混ぜる） | max_paths_eibgp | 数（1〜32） |  |  |  | VRF の行にだけ書ける。Cisco だけ |

## BGP ネイバー

<a id="bgp_neighbors"></a>内部名 `bgp_neighbors`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| VRF | vrf | 参照（vrfs.name） |  | ○ |  | 空 = VRF なし（全体の経路表） |
| ネイバーアドレス | neighbor | IPv4 アドレス | ○ | ○ |  |  |
| 相手 AS 番号 | remote_as | 数 | ○ |  |  |  |
| 説明 | description | 文字 |  |  |  |  |
| 有効 | enabled | 有効・無効 |  |  |  |  |
| 送信元 IF | update_source | IF 名 |  |  |  |  |
| eBGP マルチホップ | ebgp_multihop | 数 |  |  |  |  |
| パスワード | password | 秘密の値 |  |  |  | 画面とレポートでは伏せます |
| Keepalive（秒） | keepalive | 数 |  |  |  |  |
| Hold（秒） | holdtime | 数 |  |  |  |  |
| ネクストホップを自分にする | next_hop_self | 有効・無効 |  |  |  |  |
| デフォルト経路の広告 | default_originate | 有効・無効 |  |  |  |  |
| 受信経路の保持 | soft_reconfig_in | 有効・無効 |  |  |  |  |
| 受信フィルタ | prefix_list_in | 参照（prefix_lists.name） |  |  |  |  |
| 送信フィルタ | prefix_list_out | 参照（prefix_lists.name） |  |  |  |  |
| 受信の経路制御 | filter_in | 文字 |  |  |  | 経路制御の方針の表の名前。方針を追加コンフィグに書くときは、その名前 |
| 送信の経路制御 | filter_out | 文字 |  |  |  | 経路制御の方針の表の名前。方針を追加コンフィグに書くときは、その名前 |
| コミュニティを送る | send_community | 有効・無効 |  |  |  | 相手にコミュニティを送る。この設定が要るか（ないと送らないか）はメーカーで違う |
| デフォルト経路の広告の条件 | default_originate_filter | 文字 |  |  |  | デフォルト経路を送る条件にする経路制御の方針の名前。Cisco だけ |
| 受信の AS パスのリスト | as_path_filter_in | 参照（as_path_lists.name） |  |  |  | 受け取る経路を AS パスのリストで絞る。Cisco だけ |
| 送信の AS パスのリスト | as_path_filter_out | 参照（as_path_lists.name） |  |  |  | 送る経路を AS パスのリストで絞る。Cisco だけ |
| 受信フィルタ（ACL） | acl_in | 参照（acls.name） |  |  |  | 受け取る経路の宛先を ACL で絞る。Cisco だけ（NEC IX はプレフィックスリストで書く） |
| 送信フィルタ（ACL） | acl_out | 参照（acls.name） |  |  |  | 送る経路の宛先を ACL で絞る。Cisco だけ |
| 受け取る経路数の上限 | max_prefix | 数（1〜） |  |  |  | 超えるとセッションを切る（動作の列で変えられる）。Cisco だけ |
| 上限の警告を出す割合（%） | max_prefix_threshold | 数（1〜100） |  |  |  | 空 = 機器の既定（Cisco は 75） |
| 上限を超えたときの動作 | max_prefix_action | 選択（warning_only、discard_extra） |  |  |  | 空 = セッションを切る。warning_only = 記録するだけ。discard_extra = 超えた分を捨てる |
| 上限で切れた後に戻すまで（分） | max_prefix_restart | 数（1〜65535） |  |  |  |  |
| weight | weight | 数（0〜65535） |  |  |  | このネイバーから受け取った経路に付ける weight。Cisco だけ |
| 拡張コミュニティを送る | send_ext_community | 有効・無効 |  |  |  | Cisco の send-community extended（both は「コミュニティを送る」も有効） |
| ルートリフレクタのクライアント | route_reflector_client | 有効・無効 |  |  |  |  |
| 経路の更新を送る最小間隔（秒） | advertisement_interval | 数（0〜600） |  |  |  |  |
| TTL で相手との距離を確かめる（ホップ数） | ttl_security_hops | 数（1〜254） |  |  |  | 相手から届くパケットの TTL が、このホップ数で届く値より小さければ捨てる。eBGP マルチホップとどちらか |
| BFD で相手の断を見つける | fall_over_bfd | 有効・無効 |  |  |  |  |
| 相手への経路が消えたら切る | fall_over | 有効・無効 |  |  |  | 有効 = 相手のアドレスへの経路が経路表から消えたら、すぐにセッションを切る。Cisco だけ |
| 受け付ける Hold の下限（秒） | min_holdtime | 数（0〜65535） |  |  |  | Keepalive・Hold と組で書く。Cisco だけ |
| 相手に見せる自分の AS 番号 | local_as | 数（1〜） |  |  |  | この相手にだけ、BGP の AS 番号と違う番号で見せる（AS の移行のとき） |
| 受けた経路に見せる番号を足さない | local_as_no_prepend | 有効・無効 |  |  |  |  |
| 出す経路の AS を見せる番号に置き換える | local_as_replace_as | 有効・無効 |  |  |  |  |
| 本当の AS 番号でもつなぐ | local_as_dual_as | 有効・無効 |  |  |  |  |
| 自分からつなぎにいかない | passive | 有効・無効 |  |  |  | 有効 = 相手からの接続だけを待つ |
| 直結の確かめをしない | disable_connected_check | 有効・無効 |  |  |  | 有効 = ループバックどうしの eBGP（TTL 1）でも、相手が直結のネットワークにいるかを確かめない |
| 反射した経路もネクストホップを自分に | next_hop_self_all | 有効・無効 |  |  |  | 「ネクストホップを自分にする」を、ルートリフレクタが反射する iBGP の経路にも当てる |
| 自分の AS を含む経路を受ける（回数） | allowas_in | 数（1〜10） |  |  |  | AS パスに自分の AS 番号がこの回数まであっても受け取る |
| 相手の AS 番号を自分の番号に置き換える | as_override | 有効・無効 |  |  |  | 有効 = 送る経路の AS パスにある相手の AS 番号を、自分の番号に置き換える（拠点で同じ AS 番号を使うとき） |
| プライベート AS を外す | remove_private_as | 選択（private_only、all、replace） |  |  |  | 送る経路の AS パスからプライベート AS 番号を外す。private_only = プライベート AS だけのパスのとき、all = 全部、replace = 全部を自分の番号に置き換える |
| 条件付きで広告する経路 | advertise_map | 文字 |  |  |  | 条件が合うときだけ広告する経路を選ぶ経路制御の方針。Cisco だけ |
| 広告の条件（この経路があるとき） | advertise_exist_map | 文字 |  |  |  | この方針に合う経路が BGP の表にあるときだけ広告する |
| 広告の条件（この経路がないとき） | advertise_non_exist_map | 文字 |  |  |  | この方針に合う経路が BGP の表にないときだけ広告する |
| IPv4 の経路を交換する | ipv4_unicast | 有効・無効 |  |  |  | 無効 = このネイバーと IPv4 の経路を交換しない（VPN の経路だけを交換する相手など）。空 = 交換する |
| 経路にラベルを付けて送る | send_label | 有効・無効 |  |  |  | IPv4 の経路に MPLS のラベルを付けて送る。Cisco だけ |
| 相手に絞り込みを頼む（ORF） | orf_prefix_list | 選択（send、receive、both） |  |  |  | send = 自分のプレフィックスリストを相手に送って絞ってもらう、receive = 相手のリストを受ける、both = 両方。Cisco だけ |
| 集約で止めた経路のうち送るもの | unsuppress_map | 文字 |  |  |  | 集約経路で抑えた細かい経路のうち、この相手には送るものを選ぶ経路制御の方針の名前。Cisco だけ |
| 経路の MTU を調べる | path_mtu_discovery | 有効・無効 |  |  |  | BGP の TCP で経路の MTU を調べる。無効 = 調べない。空 = 機器の既定。Cisco だけ |
| Site of Origin | soo | 文字 |  |  |  | この相手から来た経路に付ける Site of Origin（64496:100 の形）。VRF のネイバーだけ。Cisco だけ |

## BGP 広告経路

<a id="bgp_networks"></a>内部名 `bgp_networks`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| VRF | vrf | 参照（vrfs.name） |  | ○ |  | 空 = VRF なし（全体の経路表） |
| 広告する経路 | prefix | IPv4 ネットワーク | ○ | ○ |  |  |
| 広告するときの方針 | filter | 文字 |  |  |  | 広告するときに値を付ける経路制御の方針。Cisco だけ |
| BGP より内側の経路を優先する（backdoor） | backdoor | 有効・無効 |  |  |  | このネットワークは広告せず、BGP で知った同じ経路の優先度を下げて、IGP の経路を使う。Cisco だけ |

## BGP 再配布

<a id="bgp_redistribute"></a>内部名 `bgp_redistribute`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| VRF | vrf | 参照（vrfs.name） |  | ○ |  | 空 = VRF なし（全体の経路表） |
| 再配布の元 | source | 選択（connected、static、ospf、rip） | ○ | ○ |  |  |
| メトリック | metric | 数 |  |  |  |  |
| 経路制御の条件 | filter | 文字 |  |  |  | 経路制御の方針の表の名前。方針を追加コンフィグに書くときは、その名前 |
| OSPF のプロセス番号 | process_id | 数 |  |  |  | 再配布の元が ospf のとき。空なら、同じ VRF にちょうど 1 つあるプロセス |
| 再配布する OSPF の経路の種類 | ospf_match | 選択（internal、external_1、external_2、nssa_external_1、nssa_external_2）。複数可 |  |  |  | 再配布の元が ospf のとき。空 = 機器の既定（Cisco はエリア内・エリア間だけ） |

## 冗長化（VRRP・HSRP）

<a id="fhrp"></a>内部名 `fhrp`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| IF 名 | if_name | IF 名 | ○ | ○ |  |  |
| 方式 | protocol | 選択（vrrp、hsrp） | ○ |  |  | hsrp は Cisco のみ |
| グループ番号 | group | 数 | ○ | ○ |  |  |
| 版 | version | 選択（1、2、3） |  |  | ○ |  |
| 仮想 IP | virtual_ip | IPv4 アドレス | ○ |  |  |  |
| 優先度 | priority | 数（1〜254） |  |  | ○ |  |
| 切り戻し | preempt | 有効・無効 |  |  | ○ |  |
| 切り戻し待ち（秒） | preempt_delay | 数 |  |  |  |  |
| 広告・Hello 間隔（秒） | advert_interval | 数 |  |  | ○ |  |
| Hold（秒） | hold | 数 |  |  |  | hsrp のみ |
| 認証 | auth_type | 選択（none、simple、md5） |  |  |  |  |
| 認証の鍵 | auth_key | 秘密の値 |  |  |  | 画面とレポートでは伏せます |
| 回線監視 | track | 参照（tracks.id） |  |  |  |  |
| 監視断のときの減点 | track_decrement | 数 |  |  |  |  |
| 版 2 の相手とも話す | vrrpv2 | 有効・無効 |  |  |  | VRRP の版（IPv4）が 3 の機器の IPv4 のグループを、版 2 だけの機器ともつなぐ |
| 仮想 IP（2 つ目以降） | virtual_ip_secondary | IPv4 アドレス。複数可 |  |  |  |  |
| 説明 | description | 文字 |  |  |  | VRRP だけ |
| グループ名 | name | 文字 |  |  |  | グループに付ける名前（ほかの設定から指す）。Cisco だけ |
| 広告・Hello 間隔（ミリ秒） | advert_interval_ms | 数（1〜） |  |  |  | 秒の列と、どちらか 1 つ |
| Hold（ミリ秒） | hold_ms | 数（1〜） |  |  |  | hsrp だけ。秒の列と、どちらか 1 つ |
| 広告間隔をマスタに合わせる | timers_learn | 有効・無効 |  |  |  | 有効 = バックアップのとき、マスタの広告間隔を使う。VRRP だけ。Cisco だけ |
| 認証のキーチェーン | auth_key_chain | 参照（key_chains.name） |  |  |  | 認証が md5 のとき、鍵の代わりにキーチェーンで。Cisco だけ |
| 有効 | enabled | 有効・無効 |  |  |  | 無効 = グループを止める。空 = 有効 |
| 起動後の切り戻し待ち（秒） | preempt_reload | 数（0〜3600） |  |  |  | hsrp だけ |
| 切り戻しで同期を待つ上限（秒） | preempt_sync | 数（0〜3600） |  |  |  | hsrp だけ |
| 仮想 MAC アドレス | virtual_mac | 文字 |  |  |  | 0000.0c9f.f001 の形。空 = グループ番号から決まるもの。hsrp だけ |
| ついていくグループ名 | follow | 文字 |  |  |  | HSRP。このグループは自分で Hello を出さず、この名前のグループの状態に合わせる。Cisco だけ |
| 監視断のときグループを止める | track_shutdown | 有効・無効 |  |  |  | HSRP。「回線監視」が断のとき、優先度を下げる代わりにグループを止める。Cisco だけ |

## ACL

<a id="acls"></a>内部名 `acls`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  | 番号の ACL は番号を名前として書く |
| 種類 | type | 選択（standard、extended、stateful） |  |  |  | stateful = 「状態を見る通信の ACL」に合う通信を通し、その戻りの通信も通すリスト（NEC IX の動的フィルタ。行を持たない） |
| 説明 | description | 文字 |  |  |  |  |
| 行の番号の刻み | seq_step | 数（1〜1000） |  |  |  | NEC IX の sequence-mode。値があれば、行に番号を付けて持つ。空なら、番号は 10、20、30 … で書く |
| 状態を見る通信の ACL | stateful_acl | 参照（acls.name） |  |  |  | 種類 stateful の行だけ。この ACL に合う通信を通し、戻りの通信も通す |

## ACL 行

<a id="acl_entries"></a>内部名 `acl_entries`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| ACL 名 | acl | 参照（acls.name） | ○ | ○ |  |  |
| 順番 | seq | 数 | ○ | ○ |  | 番号を持たない書き方では 10 刻みで振る |
| 動作 | action | 選択（permit、deny、remark） | ○ |  |  |  |
| プロトコル | protocol | 文字 |  |  |  | ip tcp udp icmp esp ah gre ospf か番号 |
| 送信元 | src | 文字 |  |  |  | any、192.0.2.1（ホスト）、192.0.2.0/24（ネットワーク） |
| 送信元ポート | src_port | 文字 |  |  |  | 80、1000-2000、>1023、<1024、!80 |
| 宛先 | dst | 文字 |  |  |  | 送信元と同じ書き方 |
| 宛先ポート | dst_port | 文字 |  |  |  | 送信元ポートと同じ書き方 |
| 付加条件 | flags | 選択（established、log、fragments、log_input、ack、fin、psh、rst、syn、urg）。複数可 |  |  |  | log_input = 入ってきた IF も記録する。ack fin psh rst syn urg = その TCP のフラグが立った通信だけに合う |
| ICMP の種類 | icmp_type | 文字 |  |  |  | 番号か、メーカーの語（echo、echo-reply、unreachable など） |
| 注記 | remark | 文字 |  |  |  | 動作が remark の行の本文 |
| DSCP | dscp | 数（0〜63） |  |  |  | この DSCP の通信だけに合う。数で書く（ef = 46） |
| precedence | precedence | 数（0〜7） |  |  |  | この precedence の通信だけに合う |
| ICMP のコード | icmp_code | 数（0〜255） |  |  |  | ICMP の種類を番号で書いた行だけ |
| ToS | tos | 数（0〜15） |  |  |  | この ToS の通信だけに合う。数で書く |
| 効かせる時間帯 | time_range | 参照（time_ranges.name） |  |  |  | この時間帯の間だけ効く行（シート「時間帯」の名前） |
| 行の注記 | comment | 文字 |  |  |  | この行に付ける注記（NEC QX の rule <番号> comment）。注記だけの行を持つメーカーでは、動作 remark の行を使う |
| 送信元のグループ | src_group | 参照（object_groups.name） |  |  |  | 送信元を、シート「オブジェクトグループ」のアドレスのまとまりで書く（送信元と一緒には書かない） |
| 宛先のグループ | dst_group | 参照（object_groups.name） |  |  |  | 宛先と一緒には書かない |
| サービスのグループ | service_group | 参照（object_groups.name） |  |  |  | プロトコルとポートを、サービスのまとまりで書く（プロトコル・ポートと一緒には書かない） |

## プレフィックスリスト

<a id="prefix_lists"></a>内部名 `prefix_lists`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  |  |
| 順番 | seq | 数 | ○ | ○ |  |  |
| 動作 | action | 選択（permit、deny） | ○ |  |  |  |
| 範囲 | prefix | IPv4 ネットワーク | ○ |  |  |  |
| 長さの下限（ge） | ge | 数（0〜32） |  |  |  |  |
| 長さの上限（le） | le | 数（0〜32） |  |  |  |  |
| 説明 | description | 文字 |  |  |  | リストの説明。リストの最初の行に書く |

## NAT

<a id="nat_rules"></a>内部名 `nat_rules`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  | 取り込み時は nat1 から自動で振る。比べるときは、名前でなく中身で行を合わせる |
| 種類 | type | 選択（pat_interface、pat_pool、dynamic_pool、static、static_port、static_network、outside_static） | ○ |  |  | outside_static = 外側のアドレス（外側アドレス）を内側のアドレス（内側アドレス）に見せる。pat_interface = 外側 IF のアドレスへまとめて変換。static_network = ネットワークごとの 1 対 1（内側・外側アドレスにネットワークのアドレス、範囲のプレフィックス長に長さ） |
| 外側 IF | outside_if | IF 名 |  |  |  |  |
| 対象の通信 | match_acl | 参照（acls.name） |  |  |  | 空 = すべて |
| 変換後アドレスの先頭 | pool_start | IPv4 アドレス |  |  |  |  |
| 変換後アドレスの末尾 | pool_end | IPv4 アドレス |  |  |  |  |
| 範囲のプレフィックス長 | pool_prefix | 数（0〜32） |  |  |  |  |
| 内側アドレス | local_ip | IPv4 アドレス |  |  |  |  |
| 外側アドレス | global_ip | IPv4 アドレス。ほかに interface |  |  |  | interface と書くと外側 IF のアドレス |
| プロトコル | protocol | 選択（tcp、udp） |  |  |  |  |
| 内側ポート | local_port | 数（1〜65535） |  |  |  |  |
| 外側ポート | global_port | 数（1〜65535） |  |  |  |  |
| 複数の外側アドレスに対応させる | extendable | 有効・無効 |  |  |  | 同じ内側アドレスを、複数の外側アドレスに対応させる（Cisco の extendable） |
| 対象の通信（ルートマップ） | route_map | 文字 |  |  |  | 対象をルートマップで選ぶ（Cisco の route-map）。対象の通信（ACL）と一緒には書かない |
| 外側アドレスの ARP に答えない | no_alias | 有効・無効 |  |  |  | 変換後のアドレスあての ARP に機器が答えない（Cisco の no-alias） |

## 回線監視

<a id="tracks"></a>内部名 `tracks`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 番号・名前 | id | 文字 | ○ | ○ |  |  |
| 監視の方法 | type | 選択（icmp、interface、route、list、tcp、udp_echo、udp_jitter、http、dns） | ○ |  |  | icmp = 相手に届くか、interface = IF が上がっているか、route = 経路表に宛先があるか、list = ほかの監視をまとめる、tcp = TCP でつながるか、udp_echo = UDP で返事が来るか、udp_jitter = UDP の遅れとゆらぎの計測、http = Web ページを取れるか、dns = 名前を引けるか（tcp 以下の 5 つは Cisco だけ） |
| 監視先 | target | 文字 |  |  |  | icmp はアドレス、interface は IF 名、route はネットワーク（アドレスとネットワークは IPv4 か IPv6）、tcp・udp_echo・udp_jitter は IPv4 アドレス、http は URL、dns は引く名前 |
| 送信元 IF | source_if | IF 名 |  |  |  |  |
| VRF | vrf | 参照（vrfs.name） |  |  |  |  |
| 間隔（秒） | interval | 数 |  |  | ○ |  |
| 待ち時間（ミリ秒） | timeout | 数 |  |  |  |  |
| 断と判断する回数 | fail_count | 数 |  |  | ○ |  |
| 復旧と判断する回数 | restore_count | 数 |  |  |  |  |
| 断の反映待ち（秒） | down_delay | 数 |  |  |  |  |
| 復旧の反映待ち（秒） | up_delay | 数 |  |  |  |  |
| 送信元アドレス | source_ip | IPv4 か IPv6 のアドレス |  |  |  | 送信元 IF とどちらか 1 つ。監視先と同じ種類（IPv4 か IPv6） |
| 監視の出口の IF | via_if | IF 名 |  |  |  | 経路表によらず、この IF から確かめる（NEC IX） |
| 監視の出口のネクストホップ | via_next_hop | IPv4 か IPv6 のアドレス |  |  |  | NEC IX と NEC QX。監視先と同じ種類（IPv4 か IPv6） |
| しきい値（ミリ秒） | threshold | 数 |  |  |  | 応答がこれより遅いと「遅い」とみなす（Cisco） |
| 正常とみなす条件 | up_when | 選択（reachable、within_threshold、ip_routing） |  |  |  | 空・reachable = 届けば正常。within_threshold = しきい値より遅い応答も断とみなす。ip_routing = 監視の方法が interface のとき、IF が上がっているだけでなく IPv4 の経路を持てる（アドレスがある）ときに正常（Cisco だけ） |
| 断の間の監視間隔（秒） | restore_interval | 数 |  |  |  | NEC IX |
| まとめる監視 | members | 参照（tracks.id）。複数可 |  |  |  | 監視の方法が list の行だけ。まとめる行の「番号・名前」 |
| まとめ方 | list_rule | 選択（all_up、any_up、percentage、weight） |  |  |  | all_up = すべて正常のときだけ正常。any_up = 1 つでも正常なら正常。percentage = 正常な監視の割合（%）、weight = 正常な監視の重みの合計を、しきい値と比べる（Cisco だけ） |
| 断のとき止める IF | shutdown_ifs | IF 名。複数可 |  |  |  | NEC IX |
| 逆にしてまとめる監視 | members_not | 参照（tracks.id）。複数可 |  |  |  | 「まとめる監視」のうち、正常と断を逆にして見るもの |
| 監視のパケットの大きさ（バイト） | data_size | 数（0〜16384） |  |  |  | icmp の監視のパケットに足すデータの大きさ。Cisco だけ |
| 監視のパケットの ToS | tos | 数（0〜255） |  |  |  | icmp の監視のパケットの ToS の値（DSCP の 4 倍）。Cisco だけ |
| 監視先のポート | port | 数（1〜65535） |  |  |  | 監視の方法が tcp・udp_echo・udp_jitter の行 |
| 名前を引く DNS サーバ | name_server | IPv4 アドレス |  |  |  | dns は必須。http は URL のホスト名を引くサーバ（省ける） |
| ゆらぎの計測で送る数 | jitter_packets | 数（1〜60000） |  |  |  | 監視の方法が udp_jitter の行。空 = 機器の既定（10） |
| ゆらぎの計測で送る間隔（ミリ秒） | jitter_interval | 数（1〜60000） |  |  |  | 監視の方法が udp_jitter の行。空 = 機器の既定（20） |
| 相手の機器と打ち合わせてから計る | probe_control | 有効・無効 |  |  |  | tcp・udp_echo・udp_jitter。無効 = 打ち合わせない（相手が Cisco の応答機能を持たない機器のとき）。空 = 機器の既定（打ち合わせる） |
| 正常に戻すしきい値 | threshold_up | 数（0〜255） |  |  |  | まとめ方が percentage・weight の行。正常な監視の割合（%）か重みの合計が、これ以上で正常 |
| 断とみなすしきい値 | threshold_down | 数（0〜255） |  |  |  | まとめ方が percentage・weight の行。これ以下で断。空 = 「正常に戻すしきい値」を下回ったら断 |
| まとめる監視の重み | member_weights | 文字。複数可 |  |  |  | まとめ方が weight の行。「監視の番号:重み」を並べる（例 1:20）。書かない監視の重みは 10 |
| 間隔（ミリ秒） | interval_ms | 数（1〜） |  |  |  | 「間隔（秒）」をミリ秒で持つ（NEC IX の probe-timer variance msec）。値があれば「間隔（秒）」は空 |
| 断の間の監視間隔（ミリ秒） | restore_interval_ms | 数（1〜） |  |  |  | NEC IX の probe-timer restorer msec |
| 断と判断する割合（%） | fail_percent | 数（10〜100） |  |  |  | 「断と判断する回数」の監視のうち、この割合で届かなければ断（NEC IX） |
| 復旧と判断する割合（%） | restore_percent | 数（10〜100） |  |  |  | NEC IX |

## PPPoE

<a id="pppoe"></a>内部名 `pppoe`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  | メーカーに名前がなければ、取り込み時に論理 IF の名前を入れる。比べるときは、名前でなく中身で行を合わせる |
| 物理 IF | physical_if | IF 名 | ○ |  |  | 回線につながる IF |
| 論理 IF | logical_if | IF 名 | ○ |  |  | アドレスや NAT を設定する IF。インタフェースのシートに行を持つ |
| 接続 ID | username | 文字 | ○ |  |  |  |
| 接続パスワード | password | 秘密の値 | ○ |  |  | 画面とレポートでは伏せます |
| 認証方式 | auth | 選択（chap、pap、chap_pap） |  |  |  |  |
| サービス名 | service_name | 文字 |  |  |  |  |
| デフォルト経路を作る | default_route | 有効・無効 |  |  |  |  |
| 監視間隔（秒） | keepalive | 数 |  |  |  |  |
| 相手も認証する | auth_both | 有効・無効 |  |  |  | こちらからも相手に認証を求める |
| 通信があるときだけつなぐ | on_demand | 有効・無効 |  |  |  |  |
| 無通信で切る時間（秒） | idle_timeout | 数（0〜） |  |  |  |  |
| つなぐきっかけの通信 | dial_trigger | 文字 |  |  |  | ip（IP の通信すべて）か、ACL の名前 |
| つなぎ直すまでの待ち（秒） | restart_delay | 数（1〜3600） |  |  |  |  |
| MAC アドレスを論理 IF のものにする | mac_override | 有効・無効 |  |  |  |  |

## IPsec

<a id="ipsec_tunnels"></a>内部名 `ipsec_tunnels`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  | 取り込み時は、トンネル IF の名前か、マップの名前（Cisco は「マップ名/番号」）。比べるときは、名前でなく中身で行を合わせる |
| 方式 | style | 選択（tunnel_if、policy） | ○ |  |  | tunnel_if = トンネル IF に経路を向ける。policy = 対象通信で選ぶ |
| トンネル IF | tunnel_if | IF 名 |  |  |  | 方式が tunnel_if のとき必須 |
| 自分側 IF | local_if | IF 名 |  |  |  | 方式が policy のとき: IPsec を当てる IF。L2TP の受け口を守る行は、NEC IX では空（受け口のトンネル IF に当てる） |
| 自分側アドレス | local_address | IPv4 アドレス |  |  |  |  |
| 相手アドレス | peer_address | 文字 | ○ |  |  | アドレス。相手が動的なら any。名前（FQDN）で書いてもよい |
| IKE の版 | ike_version | 選択（1、2） | ○ |  | ○ |  |
| IKE のモード | ike_mode | 選択（main、aggressive） |  |  | ○ | 版 1 のみ |
| 自分の ID | local_id | 文字 |  |  |  | 種類:値 の形。種類は address・fqdn・email・keyid（例 fqdn:rt-a01.example.com）。空 = 自分のアドレス |
| 相手の ID | remote_id | 文字 |  |  |  | 種類:値 の形（自分の ID と同じ）。空 = 相手のアドレス |
| 事前共有鍵 | psk | 秘密の値 | ○ |  |  | 画面とレポートでは伏せます |
| 相手を確かめる鍵 | psk_remote | 秘密の値 |  |  |  | 版 2 で、自分が名乗る鍵（事前共有鍵）と相手を確かめる鍵が別のとき。空 = 事前共有鍵と同じ 画面とレポートでは伏せます |
| 鍵の書き方 | psk_form | 選択（text、hex） |  |  |  | hex = 16 進で書いた鍵。空 = text（文字） |
| IKE 暗号 | ike_encryption | 選択（des、3des、aes128、aes192、aes256、aes128gcm、aes256gcm、null） |  |  | ○ | 版 1 では必須。版 2 で空なら、機器が持つ候補に任せる |
| IKE ハッシュ | ike_hash | 選択（md5、sha1、sha256、sha384、sha512） |  |  | ○ | 版 1 では必須。版 2 で空なら、機器が持つ候補に任せる |
| IKE DH グループ | ike_dh | 選択（dh1、dh2、dh5、dh14、dh15、dh16、dh19、dh20、dh21、dh24） |  |  | ○ | 版 1 では必須。版 2 で空なら、機器が持つ候補に任せる |
| IKE PRF | ike_prf | 選択（md5、sha1、sha256、sha384、sha512） |  |  |  | 版 2 のみ。空 = IKE ハッシュと同じ |
| IKE 有効時間（秒） | ike_lifetime | 数 |  |  | ○ |  |
| ESP 暗号 | esp_encryption | 選択（des、3des、aes128、aes192、aes256、aes128gcm、aes256gcm、null） |  |  | ○ | 版 1 では必須。版 2 で空なら、機器が持つ候補に任せる |
| ESP ハッシュ | esp_hash | 選択（md5、sha1、sha256、sha384、sha512、none） |  |  | ○ | none = ESP の認証を使わない。版 1 では必須。版 2 で空なら、機器が持つ候補に任せる |
| AH ハッシュ | ah_hash | 選択（md5、sha1、sha256、sha384、sha512） |  |  |  | AH（認証ヘッダ）も使うとき |
| IPsec のモード | ipsec_mode | 選択（tunnel、transport） |  |  |  | 空 = tunnel |
| PFS | pfs | 選択（none、dh1、dh2、dh5、dh14、dh15、dh16、dh19、dh20、dh21、dh24） |  |  | ○ |  |
| IPsec 有効時間（秒） | ipsec_lifetime | 数 |  |  | ○ |  |
| IPsec 有効量（キロバイト） | ipsec_lifetime_kb | 数 |  |  |  | この量を送ったら鍵を替える |
| いつもつないでおく | always_on | 有効・無効 |  |  |  | 通信がなくても、切れたらつなぎ直す。空 = 通信があったときにつなぐ |
| 相手監視の間隔（秒） | dpd_interval | 数 |  |  |  |  |
| 相手監視の再送回数 | dpd_retry | 数 |  |  |  |  |
| 相手監視の再送間隔（秒） | dpd_retry_interval | 数 |  |  |  | 返事がないときに、聞き直す間隔 |
| 相手監視の送り方 | dpd_mode | 選択（on_demand、periodic） |  |  |  | on_demand = 通信がないときだけ聞く。periodic = いつも間隔ごとに聞く |
| NAT 越え | nat_traversal | 有効・無効 |  |  |  |  |
| NAT 越えの維持間隔（秒） | nat_keepalive | 数 |  |  |  |  |
| NAT 越えを必ず使う | nat_force | 有効・無効 |  |  |  | 途中に NAT がなくても UDP で包む |
| この IKE の相手だけに使う | ike_bind | 有効・無効 |  |  |  | 相手が any のとき、この行の IKE で確かめた相手だけを受け付ける（NEC IX の ike-binding） |
| IKE 暗号（追加） | ike_encryption_more | 選択（3des、aes128、aes192、aes256、aes128gcm、aes256gcm）。複数可 |  |  |  | 版 2 のみ。同じ提案に並べる 2 つ目以降の値（機器は、並べた値のどの組み合わせでも折り合う） |
| IKE ハッシュ（追加） | ike_hash_more | 選択（md5、sha1、sha256、sha384、sha512）。複数可 |  |  |  | 版 2 のみ。同じ提案に並べる 2 つ目以降の値 |
| IKE DH グループ（追加） | ike_dh_more | 選択（dh1、dh2、dh5、dh14、dh15、dh16、dh19、dh20、dh21、dh24）。複数可 |  |  |  | 版 2 のみ。同じ提案に並べる 2 つ目以降の値 |
| IKE PRF（追加） | ike_prf_more | 選択（md5、sha1、sha256、sha384、sha512）。複数可 |  |  |  | 版 2 のみ。同じ提案に並べる 2 つ目以降の値 |
| ESP 暗号（追加） | esp_encryption_more | 選択（3des、aes128、aes192、aes256、aes128gcm、aes256gcm、null）。複数可 |  |  |  | 版 2 のみ。同じ提案に並べる 2 つ目以降の値（NEC IX の child-proposal。Cisco は、組み合わせごとのトランスフォームセットに置き換えて書く） |
| ESP ハッシュ（追加） | esp_hash_more | 選択（md5、sha1、sha256、sha384、sha512）。複数可 |  |  |  | 版 2 のみ。同じ提案に並べる 2 つ目以降の値 |
| PFS（追加） | pfs_more | 選択（dh1、dh2、dh5、dh14、dh15、dh16、dh19、dh20、dh21、dh24）。複数可 |  |  |  | 版 2 のみ。PFS に並べる 2 つ目以降のグループ（NEC IX の child-pfs） |
| 予備の相手 | peer_backup | 文字。複数可 |  |  |  | 相手アドレスの相手につながらないときに、順につなぎに行く相手（アドレスか名前）。鍵は同じ（Cisco のクリプトマップの 2 つ目以降の set peer） |
| 外側の VRF | outer_vrf | 参照（vrfs.name） |  |  |  | 暗号化した通信と IKE が通る VRF（Cisco の fvrf）。空 = VRF なし。方式が policy の行では、自分側 IF の VRF と同じにする |
| 内側の VRF | inner_vrf | 参照（vrfs.name） |  |  |  | 守る通信が属する VRF（Cisco の ivrf）。方式が policy の行だけに書く。空 = 外側の VRF と同じ。方式が tunnel_if の行では、トンネル IF の VRF（インタフェースのシート）が内側 |
| 同じ NAT の後ろの端末を見分ける | nat_demux | 有効・無効 |  |  |  | L2TP/IPsec の受け口で、同じ NAT の後ろから複数の端末がつなぐとき（Cisco の set nat demux） |
| つなぎ直しは最初の相手から | peer_default | 有効・無効 |  |  |  | 予備の相手があるとき、相手が応えなくなったら、次の相手の前に最初の相手（相手アドレス）をもう一度試す（Cisco の set peer … default） |
| IKE を始める側 | ike_direction | 選択（initiator、responder、both） |  |  |  | initiator = 自分から始めるだけ、responder = 相手から受けるだけ、both = どちらも。空 = 機器の既定（どちらも）。版 2 のみ |

## IPsec 対象通信

<a id="ipsec_selectors"></a>内部名 `ipsec_selectors`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| IPsec の名前 | tunnel | 参照（ipsec_tunnels.name） | ○ | ○ |  |  |
| 順番 | seq | 数 | ○ | ○ |  |  |
| 自分側ネットワーク | local_net | IPv4 ネットワーク | ○ |  |  | すべてなら 0.0.0.0/0 |
| 相手側ネットワーク | remote_net | IPv4 ネットワーク | ○ |  |  | すべてなら 0.0.0.0/0 |
| プロトコル | protocol | 文字 |  |  |  | ip（すべて）・udp・tcp など。空 = ip |
| 自分側ポート | local_port | 数（1〜65535） |  |  |  | プロトコルが udp・tcp のとき。L2TP を守るなら udp の 1701 |
| 相手側ポート | remote_port | 数（1〜65535） |  |  |  | プロトコルが udp・tcp のとき |

## トンネル

<a id="tunnels"></a>内部名 `tunnels`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| トンネル IF | if_name | IF 名 | ○ | ○ |  | アドレスはインタフェースのシートに書く |
| 種類 | type | 選択（gre、ipip、ipsec、l2tpv3、ipv4_over_ipv6、ipv6_over_ipv4、map_e、auto_ds_lite、auto_ipip、etherip、ipv6_6to4、ipv6_isatap、ipv6_6rd、ipv6_auto、gre_ipv6、gre_multipoint） | ○ |  |  | ipsec は IPsec のシートのトンネル IF と対になる。ipv4_over_ipv6 = IPv6 の網で IPv4 を運ぶ（DS-Lite・固定 IP の IPIP）、map_e = MAP-E、auto_ds_lite・auto_ipip = 回線の事業者から設定をもらう、ipv6_6to4・ipv6_isatap・ipv6_6rd・ipv6_auto（IPv4 互換アドレスの自動トンネル） = IPv4 の網で IPv6 を運ぶ自動トンネル（宛先なし）、gre_ipv6 = IPv6 の網を通る GRE、gre_multipoint = 相手を NHRP で決める GRE（DMVPN。宛先なし） |
| 送信元 | source | 文字 |  |  |  | IF 名かアドレス。種類が ipsec 以外では必須 |
| 宛先 | destination | IPv4 アドレス |  |  |  | 種類が ipsec 以外では必須 |
| 鍵（GRE） | key | 数 |  |  |  |  |
| 監視間隔（秒） | keepalive_interval | 数 |  |  |  |  |
| 監視の再送回数 | keepalive_retry | 数 |  |  |  |  |
| 宛先（IPv6） | destination_v6 | IPv6 アドレス |  |  |  | IPv6 の網を通るトンネルの宛先 |
| 宛先（名前） | destination_fqdn | 文字 |  |  |  | 宛先を名前で書く（DS-Lite の AFTR など） |
| MAP-E の事業者 | provider | 選択（jpix、ocn、ocn_fixed） |  |  |  | 種類が map_e のとき。空 = 機器の既定 |
| MAP-E のホスト名 | provider_host | 文字 |  |  |  | 事業者が ocn_fixed のとき |
| LAN 側 IF（自動設定） | lan_if | IF 名 |  |  |  | 種類が auto_ds_lite・auto_ipip のとき、もらった IPv4 アドレスを使う LAN 側の IF |
| 経路の MTU を探る | path_mtu_discovery | 有効・無効 |  |  |  | 外側のパケットに分割禁止を付け、途中の MTU に合わせてトンネルの MTU を下げる |
| 外側の ToS | tos | 数（0〜255） |  |  |  | 外側の IP ヘッダの ToS（8 ビットの値）。空 = 中のパケットの値を写す |
| 外側の TTL | ttl | 数（1〜255） |  |  |  | 空 = 機器の既定（255） |
| GRE のチェックサム | checksum | 有効・無効 |  |  |  |  |
| GRE の順番の番号 | sequence | 有効・無効 |  |  |  | 順番の番号を付け、順が乱れたパケットを捨てる |

## DHCP

<a id="dhcp_pools"></a>内部名 `dhcp_pools`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  |  |
| ネットワーク | network | IPv4 ネットワーク |  |  |  | 固定で配るプールでは空（V-330） |
| 配る範囲の先頭 | range_start | IPv4 アドレス |  |  |  |  |
| 配る範囲の末尾 | range_end | IPv4 アドレス |  |  |  |  |
| 配らないアドレス | excluded | 文字。複数可 |  |  |  | 192.0.2.1-192.0.2.10 の形。複数はカンマで区切る |
| デフォルトゲートウェイ | default_router | IPv4 アドレス |  |  |  |  |
| デフォルトゲートウェイ（2 つ目以降） | default_routers_more | IPv4 アドレス。複数可 |  |  |  | Cisco（8 つまで）と NEC QX。NEC IX は 1 つ |
| DNS サーバ | dns_servers | IPv4 アドレス。複数可 |  |  |  |  |
| ドメイン名 | domain | 文字 |  |  |  |  |
| 貸し出し時間 | lease | 文字 |  |  |  | 1d、12h、90m、100s の形か、infinite（無期限） |
| NetBIOS（WINS）サーバ | netbios_servers | IPv4 アドレス。複数可 |  |  |  |  |
| NetBIOS のノードの種類 | netbios_node_type | 選択（b-node、p-node、m-node、h-node） |  |  |  |  |
| 起動のサーバ（next-server） | next_servers | IPv4 アドレス。複数可 |  |  |  | 端末が起動のファイルを取りに行くサーバ |
| 起動のファイル名 | bootfile | 文字 |  |  |  |  |
| 固定で配るアドレス | host | IPv4 アドレス/長さ |  |  |  | 1 台に決まったアドレスを配るプール（ネットワークの代わりに書く）。192.0.2.77/24 の形 |
| 固定で配る相手の MAC アドレス | hardware_address | 文字 |  |  |  | 0000.5e00.5303 の形 |
| 固定で配る相手のクライアント ID | client_id | 文字 |  |  |  | 0100.005e.0053.01 の形（機器の書き方のまま） |

## 接続

<a id="connections"></a>内部名 `connections`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 接続名 | name | 文字 | ○ | ○ |  |  |
| 種類 | type | 選択（ipsec、gre、gre_over_ipsec） | ○ |  |  |  |
| 機器 A | a_device | 参照（devices.hostname） | ○ |  |  |  |
| 機器 Z | z_device | 参照（devices.hostname）。ほかに (管理外) | ○ |  |  | 相手が管理外なら (管理外) |
| A の外向き IF | a_local_if | IF 名 |  |  |  |  |
| Z の外向き IF | z_local_if | IF 名 |  |  |  |  |
| A の外向きアドレス | a_address | IPv4 アドレス |  |  |  | 空なら IF のアドレス |
| Z の外向きアドレス | z_address | IPv4 アドレス |  |  |  | 空なら IF のアドレス |
| A のトンネル IF | a_tunnel_if | IF 名 |  |  |  |  |
| Z のトンネル IF | z_tunnel_if | IF 名 |  |  |  |  |
| A のトンネル IF アドレス | a_tunnel_ip | IPv4 アドレス/長さ |  |  |  |  |
| Z のトンネル IF アドレス | z_tunnel_ip | IPv4 アドレス/長さ |  |  |  |  |
| 事前共有鍵 | psk | 秘密の値 |  |  |  | 画面とレポートでは伏せます |
| IKE の版 | ike_version | 選択（1、2） |  |  |  |  |
| IKE のモード | ike_mode | 選択（main、aggressive） |  |  |  |  |
| IKE 暗号 | ike_encryption | 選択（des、3des、aes128、aes192、aes256、aes128gcm、aes256gcm、null） |  |  |  |  |
| IKE ハッシュ | ike_hash | 選択（md5、sha1、sha256、sha384、sha512） |  |  |  |  |
| IKE DH グループ | ike_dh | 選択（dh1、dh2、dh5、dh14、dh15、dh16、dh19、dh20、dh21、dh24） |  |  |  |  |
| IKE 有効時間（秒） | ike_lifetime | 数 |  |  |  |  |
| ESP 暗号 | esp_encryption | 選択（des、3des、aes128、aes192、aes256、aes128gcm、aes256gcm、null） |  |  |  |  |
| ESP ハッシュ | esp_hash | 選択（md5、sha1、sha256、sha384、sha512） |  |  |  |  |
| PFS | pfs | 選択（none、dh1、dh2、dh5、dh14、dh15、dh16、dh19、dh20、dh21、dh24） |  |  |  |  |
| IPsec 有効時間（秒） | ipsec_lifetime | 数 |  |  |  |  |

## QoS の見分け方

<a id="qos_classes"></a>内部名 `qos_classes`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| クラス名 | name | 文字 | ○ | ○ |  | 1〜31 字 |
| 合わせ方 | match | 選択（any、all） |  |  | ○ | any = どれかの条件に合えば、all = すべての条件に合えば |

## QoS の見分け方の条件

<a id="qos_class_matches"></a>内部名 `qos_class_matches`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| クラス名 | class | 参照（qos_classes.name） | ○ | ○ |  |  |
| 順番 | seq | 数 | ○ | ○ |  | 書いた順に 10 刻みで振る |
| ACL | acl | 参照（acls.name） |  |  |  | 条件の列（ACL・DSCP・precedence・CoS・プロトコルなど）は 1 行に 1 つだけ。どれも空 = すべての通信 |
| DSCP | dscp | 数（0〜63）。複数可 |  |  |  | 数で書く（ef = 46、af41 = 34）。複数はカンマで区切る |
| precedence | precedence | 数（0〜7）。複数可 |  |  |  | 数で書く。複数はカンマで区切る |
| キュー | queue | 選択（high、medium、normal、low、sub_a、sub_b、sub_c、sub_d） |  |  |  | この条件に合った通信を入れる優先度のキュー |
| 受信 IF | input_if | IF 名 |  |  |  |  |
| CoS | cos | 数（0〜7）。複数可 |  |  |  | VLAN タグの優先度。複数はカンマで区切る |
| QoS グループ | qos_group | 数（0〜65535） |  |  |  | 受信側で付けた機器の中だけの印 |
| プロトコル | protocol | 文字 |  |  |  | 機器が見分けるプロトコルの名前 |
| 条件を逆にする | negate | 有効・無効 |  |  |  | この行の条件に合わない通信 |
| ほかのクラス | class_ref | 参照（qos_classes.name） |  |  |  | ほかのクラスに合う通信 |
| IPv6 の ACL | ipv6_acl | 文字 |  |  |  |  |
| 機器自身が出す通信 | local_generated | 有効・無効 |  |  |  |  |
| RTP のポートの先頭 | rtp_port_start | 数（1〜65535） |  |  |  |  |
| RTP のポートの幅 | rtp_port_range | 数（0〜65535） |  |  |  |  |
| NGN のトンネル IF | ngn_if | IF 名 |  |  |  |  |

## QoS のポリシー

<a id="qos_policies"></a>内部名 `qos_policies`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| ポリシー名 | policy | 文字 | ○ | ○ |  | 1〜31 字 |
| クラス名 | class | 参照（qos_classes.name）。ほかに default、local、dynamic | ○ | ○ |  | QoS の見分け方のクラス名か、default（どれにも当たらない通信）、local（機器自身が出す通信）、dynamic（ダイナミック QoS） |
| 順番 | seq | 数 | ○ |  |  | ポリシーの中で見る順（小さい順に書く。default はいつも最後） コンフィグには書きません |
| 優先して送る | priority | 有効・無効 |  |  |  |  |
| 優先の段 | priority_level | 数（1〜2） |  |  |  |  |
| 帯域（kbps） | bandwidth_kbps | 数（1〜） |  |  |  | 帯域の 3 列は 1 つだけ書く。優先の行では上限 |
| 帯域（%） | bandwidth_percent | 数（1〜100） |  |  |  |  |
| 帯域（残りの %） | bandwidth_remaining | 数（1〜100） |  |  |  |  |
| 優先のバースト（バイト） | priority_burst | 数（1〜） |  |  |  |  |
| 上限・遅らせる（bps） | shape_bps | 数（1〜） |  |  |  |  |
| 遅らせる側の通常バースト（ビット） | shape_bc | 数（1〜） |  |  |  |  |
| 遅らせる側の超過バースト（ビット） | shape_be | 数（0〜） |  |  |  |  |
| 上限・捨てる（bps） | police_bps | 数（1〜） |  |  |  |  |
| 捨てる側の通常バースト（バイト） | police_bc | 数（1〜） |  |  |  |  |
| 捨てる側の超過バースト（バイト） | police_be | 数（0〜） |  |  |  |  |
| 超えたとき | police_exceed | 選択（drop、transmit、set_dscp、set_precedence） |  |  |  | 空 = drop |
| 超えたときに付ける値 | police_exceed_value | 数（0〜63） |  |  |  |  |
| 付ける DSCP | set_dscp | 数（0〜63） |  |  |  |  |
| 付ける precedence | set_precedence | 数（0〜7） |  |  |  |  |
| キューの長さ（パケット） | queue_limit | 数（1〜）。複数可 |  |  |  | PQ では high・medium・normal・low の順 |
| 公平に送る | fair_queue | 有効・無効 |  |  |  |  |
| 付ける CoS | set_cos | 数（0〜7） |  |  |  |  |
| 付ける QoS グループ | set_qos_group | 数（0〜65535） |  |  |  |  |
| 付ける DSCP（IPv6） | set_ipv6_dscp | 数（0〜63） |  |  |  |  |
| 付ける precedence（IPv6） | set_ipv6_precedence | 数（0〜7） |  |  |  |  |
| 遅らせ方 | shape_mode | 選択（average、peak） |  |  |  | 空 = average |
| 上限・遅らせる（%） | shape_percent | 数（1〜100） |  |  |  |  |
| 上限・捨てる（%） | police_percent | 数（1〜100） |  |  |  |  |
| 最大の速さ・捨てる（bps） | police_pir_bps | 数（1〜） |  |  |  |  |
| 最大を超えたとき | police_violate | 選択（drop、transmit、set_dscp、set_precedence） |  |  |  |  |
| 最大を超えたときに付ける値 | police_violate_value | 数（0〜63） |  |  |  |  |
| 混む前に間引く（WRED） | random_detect | 選択（on、dscp、precedence） |  |  |  | on = 機器の既定、dscp・precedence = その値で間引き方を変える |
| キューの長さの単位 | queue_limit_unit | 選択（bytes、ms、us） |  |  |  | 空 = パケット |

## QoS の適用

<a id="qos_bindings"></a>内部名 `qos_bindings`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| IF 名 | if_name | IF 名 | ○ | ○ |  |  |
| 向き | direction | 選択（input、output） | ○ | ○ |  |  |
| ポリシー名 | policy | 参照（qos_policies.policy） |  |  |  | 空でもよい（IF 全体を絞るだけ） |
| IF 全体を絞る速さ（bps） | shape_bps | 数（1〜） |  |  |  | 出力だけ |
| IF 全体の通常バースト（ビット） | shape_bc | 数（1〜） |  |  |  |  |
| IF 全体の超過バースト（ビット） | shape_be | 数（0〜） |  |  |  |  |
| NGN 用の既定のポリシー | ngn_default | 有効・無効 |  |  |  | 機器が持つ NGN 用のポリシーを当てる（ポリシー名は空にする） |

## 経路制御の方針

<a id="route_policies"></a>内部名 `route_policies`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 方針名 | name | 文字 | ○ | ○ |  | BGP ネイバーの受信・送信の経路制御、再配布の経路制御の条件、IF のポリシールーティングから、この名前で指す |
| 順番 | seq | 数（0〜65535） | ○ | ○ |  | 小さい順に見て、最初に条件が合った行で決まる |
| 動作 | action | 選択（permit、deny） | ○ |  |  | permit = 条件に合ったら通して値を付ける。deny = 条件に合ったら落とす（ポリシールーティングでは、ふつうの経路表どおりに送る） |
| 条件: 宛先（プレフィックスリスト） | match_prefix_list | 参照（prefix_lists.name）。複数可 |  |  |  | 経路の宛先がリストに合う。複数はどれか 1 つに合えばよい |
| 条件: ACL | match_acl | 参照（acls.name）。複数可 |  |  |  | ポリシールーティングでは通信、経路の方針では経路の宛先を ACL で見る |
| 条件: ネクストホップ（プレフィックスリスト） | match_next_hop_prefix_list | 参照（prefix_lists.name） |  |  |  |  |
| 条件: AS パス | match_as_path | 参照（as_path_lists.name） |  |  |  |  |
| 条件: コミュニティ | match_community | 文字。複数可 |  |  |  | 経路が、書いたコミュニティをすべて持つ。64496:100 の形か、no-export などの語 |
| 条件: コミュニティのリスト | match_community_list | 参照（community_lists.name） |  |  |  | 「条件: コミュニティ」とは、1 行にどちらか 1 つ |
| 条件: コミュニティが完全に同じ | match_community_exact | 有効・無効 |  |  |  | 書いたもの以外のコミュニティを持つ経路には合わない |
| 条件: 出力 IF | match_interface | IF 名。複数可 |  |  |  | 経路の出口の IF |
| 条件: メトリック | match_metric | 数（0〜） |  |  |  |  |
| 条件: タグ | match_tag | 数（0〜）。複数可 |  |  |  |  |
| 付ける値: ローカルプリファレンス | set_local_preference | 数（0〜） |  |  |  |  |
| 付ける値: メトリック（MED） | set_metric | 文字 |  |  |  | 数で書く。+10・-10 と書くと、今の値に足す・引く |
| 付ける値: メトリックの種類 | set_metric_type | 選択（1、2、internal） |  |  |  | 1・2 = OSPF の外部経路の種類。internal = BGP の MED に IGP のメトリックを入れる |
| 付ける値: AS パスに足す AS | set_as_path_prepend | 数（1〜）。複数可 |  |  |  | 書いた順に足す |
| 付ける値: コミュニティ | set_community | 文字。複数可 |  |  |  | 64496:100 の形か、no-export などの語。none は、コミュニティをすべて外す |
| コミュニティを足す | set_community_additive | 有効・無効 |  |  |  | 有効 = 今のコミュニティに足す。空・無効 = 置き換える |
| 付ける値: weight | set_weight | 数（0〜65535） |  |  |  |  |
| 付ける値: オリジン | set_origin | 選択（igp、incomplete） |  |  |  |  |
| 付ける値: タグ | set_tag | 数（0〜） |  |  |  |  |
| 付ける値: ネクストホップ | set_next_hop | IPv4 アドレス。ほかに self。複数可 |  |  |  | 経路ではネクストホップの属性、ポリシールーティングでは送り先。self = 自分のアドレス（BGP） |
| 経路がないときのネクストホップ | set_default_next_hop | IPv4 アドレス。複数可 |  |  |  | ポリシールーティング。経路表に宛先がないときだけ使う |
| 付ける値: 出力 IF | set_interface | IF 名。ほかに Null*。複数可 |  |  |  | ポリシールーティング |
| 経路がないときの出力 IF | set_default_interface | IF 名。ほかに Null*。複数可 |  |  |  | ポリシールーティング。経路表に宛先がないときだけ使う |
| 条件: IPv6 の宛先（プレフィックスリスト） | match_ipv6_prefix_list | 参照（ipv6_prefix_lists.name）。複数可 |  |  |  | IPv6 の経路の宛先がリストに合う |
| 条件: IPv6 フィルタ | match_ipv6_acl | 参照（ipv6_acl_entries.acl）。複数可 |  |  |  | ポリシールーティングでは、IPv6 の通信をフィルタで見る |
| 条件: IPv6 のネクストホップ（プレフィックスリスト） | match_ipv6_next_hop_prefix_list | 参照（ipv6_prefix_lists.name） |  |  |  | IPv6 の経路のネクストホップがリストに合う |
| 条件: ネクストホップ（ACL） | match_next_hop_acl | 参照（acls.name）。複数可 |  |  |  | 経路のネクストホップを ACL で見る。Cisco だけ（NEC IX はプレフィックスリストで見る） |
| 条件: 経路の種類 | match_route_type | 選択（local、internal、external、external_type1、external_type2）。複数可 |  |  |  | local = 自分で作った BGP の経路。internal = OSPF のエリア内・エリア間。external = 外部経路（type1・type2 で分けられる）。Cisco だけ |
| 合った後に続けて見る順番 | continue_to | 文字 |  |  |  | 条件に合って値を付けた後、この順番の行も続けて見る。next = 次の行。Cisco だけ |
| 外すコミュニティ | set_community_delete | 文字。複数可 |  |  |  | 経路から、ここに書いたコミュニティだけを外す。Cisco はパックがリストを作って書く |
| 付ける値: 拡張コミュニティ（ルートターゲット） | set_extcommunity_rt | 文字。複数可 |  |  |  | 64496:100 の形。Cisco だけ |
| ルートターゲットを足す | set_extcommunity_rt_additive | 有効・無効 |  |  |  | 有効 = 今のルートターゲットに足す |
| 付ける値: 拡張コミュニティ（Site of Origin） | set_extcommunity_soo | 文字 |  |  |  | 64496:100 の形。Cisco だけ |
| 付ける値: IPv6 のネクストホップ | set_ipv6_next_hop | IPv6 アドレス。複数可 |  |  |  | IPv6 のポリシールーティングの送り先（経路ではネクストホップの属性） |
| 経路がないときの IPv6 のネクストホップ | set_ipv6_default_next_hop | IPv6 アドレス。複数可 |  |  |  | IPv6 のポリシールーティング。経路表に宛先がないときだけ使う |
| 条件: パケットの長さ（下限） | match_length_min | 数（0〜） |  |  |  | ポリシールーティング。上限と組で書く |
| 条件: パケットの長さ（上限） | match_length_max | 数（0〜） |  |  |  |  |
| 条件: 経路を作ったプロトコル | match_source_protocol | 文字。複数可 |  |  |  | connected・static・rip・ospf:1・bgp:64496・eigrp:10 の形（OSPF はプロセス番号、BGP・EIGRP は AS 番号を「:」で付ける）。Cisco だけ |
| 付ける値: 監視つきのネクストホップ | set_next_hop_tracked | 文字。複数可 |  |  |  | ポリシールーティング。203.0.113.9:1 の形（アドレス:回線監視の番号）。書いた順に、監視が正常なものを使う |
| 付ける値: 直結でないネクストホップ | set_next_hop_recursive | IPv4 アドレス |  |  |  | ポリシールーティング。経路表で引いて送る、直結でない送り先。Cisco だけ |
| 条件: 拡張コミュニティのリスト | match_extcommunity_list | 文字。複数可 |  |  |  | 拡張コミュニティのリストの名前 |
| 条件: ローカルプリファレンス | match_local_preference | 数（0〜4294967295） |  |  |  |  |
| 条件: 経路を広告したルータ（ACL） | match_route_source_acl | 文字。複数可 |  |  |  | 経路を広告したルータのアドレスを見る標準 ACL。Cisco だけ |
| 付ける値: 転送に使う VRF | set_vrf | 参照（vrfs.name） |  |  |  | ポリシールーティングで、この VRF の経路表で転送する。Cisco だけ |
| ネクストホップを相手のアドレスにする | set_next_hop_peer_address | 有効・無効 |  |  |  | BGP の受信では相手のアドレス、送信では自分のアドレスにする。Cisco だけ |
| 付ける値: EIGRP のメトリック | set_metric_eigrp | 数。複数可 |  |  |  | 帯域（kbps）・遅延（10 マイクロ秒）・信頼性・負荷・MTU の 5 つを、この順に並べる。Cisco だけ |
| 付ける値: IP の優先度（precedence） | set_ip_precedence | 文字 |  |  |  | 0〜7 の数か語（priority・critical など）。ポリシールーティング。Cisco だけ |
| 付ける値: IP の ToS | set_ip_tos | 文字 |  |  |  | 0〜15 の数か語（max-throughput など）。ポリシールーティング。Cisco だけ |

## AS パスのリスト

<a id="as_path_lists"></a>内部名 `as_path_lists`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  | Cisco は番号（1〜500） |
| 順番 | seq | 数 | ○ | ○ |  | 書いた順に 10 刻みで振る |
| 動作 | action | 選択（permit、deny） | ○ |  |  |  |
| AS パスの正規表現 | regex | 文字 | ○ |  |  | 例 ^64496_ |

## コミュニティのリスト

<a id="community_lists"></a>内部名 `community_lists`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  | 番号も名前として持つ |
| 順番 | seq | 数 | ○ | ○ |  | 書いた順に 10 刻みで振る。行どうしは、どれかに合えばよい |
| 動作 | action | 選択（permit、deny） | ○ |  |  |  |
| 種類 | type | 選択（standard、expanded） | ○ |  |  | standard = コミュニティを並べる。expanded = 正規表現 |
| コミュニティ | communities | 文字。複数可 |  |  |  | standard の行。1 行に並べたものは「すべて持つ」。64496:100 の形か、no-export などの語 |
| 正規表現 | regex | 文字 |  |  |  | expanded の行 |

## IPsec 追加の提案

<a id="ipsec_proposals"></a>内部名 `ipsec_proposals`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| IPsec の名前 | tunnel | 参照（ipsec_tunnels.name） | ○ | ○ |  |  |
| 段 | phase | 選択（ike、ipsec） | ○ | ○ |  | ike = IKE の提案の候補、ipsec = IPsec（ESP・AH）の提案の候補 |
| 順番 | seq | 数 | ○ | ○ |  | IPsec の行に書いた提案の次に、小さい順に出す候補。番号は順番を決めるだけ（取り込みは 20・30… と振る） |
| 暗号 | encryption | 選択（des、3des、aes128、aes192、aes256、aes128gcm、aes256gcm、null） |  |  |  |  |
| ハッシュ | hash | 選択（md5、sha1、sha256、sha384、sha512） |  |  |  |  |
| DH グループ | dh | 選択（dh1、dh2、dh5、dh14、dh15、dh16、dh19、dh20、dh21、dh24） |  |  |  | 段が ike のとき |
| PRF | prf | 選択（md5、sha1、sha256、sha384、sha512） |  |  |  | 段が ike で、IKE の版 2 のとき |
| AH ハッシュ | ah_hash | 選択（md5、sha1、sha256、sha384、sha512） |  |  |  | 段が ipsec のとき |
| 有効時間（秒） | lifetime | 数 |  |  |  |  |
| 有効量（キロバイト） | lifetime_kb | 数 |  |  |  | 段が ipsec のとき |

## IPsec の全体設定

<a id="ipsec_settings"></a>内部名 `ipsec_settings`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 再送攻撃の検出 | anti_replay | 有効・無効 |  |  |  | 同じパケットをもう一度受けたら捨てる。空 = 機器の既定（有効） |
| 再送攻撃の検出の窓 | replay_window | 数（64〜1024） |  |  |  | 順番の入れ替わりを許すパケットの数（64・128・256・512・1024） |
| 外側の DF ビット | df_bit | 選択（copy、set、clear） |  |  |  | 暗号化したパケットの外側のヘッダの DF ビット。copy = 元のパケットから写す、set = 立てる、clear = 立てない（途中で分割できる） |
| 無通信で切る時間（秒） | idle_time | 数（60〜86400） |  |  |  | この時間だけ通信がない相手の IPsec を切る。空 = 切らない |
| アグレッシブモードを受け付ける | aggressive_mode | 有効・無効 |  |  |  | 無効 = IKE 版 1 のアグレッシブモードを、受けることも始めることもしない。空 = 機器の既定（受け付ける） |
| 知らない SPI を受けたら IKE をつなぎ直す | invalid_spi_recovery | 有効・無効 |  |  |  | 相手が再起動した後などに、知らない SPI のパケットを受けたら、IKE をつないで相手に知らせる |

## L2 延伸（L2TPv3）

<a id="l2tpv3"></a>内部名 `l2tpv3`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 延伸する IF | if_name | IF 名 | ○ | ○ |  | この IF に入ったフレームを、そのまま相手へ運ぶ。インタフェースのシートに行を持つ |
| 相手アドレス | peer_address | IPv4 アドレス | ○ |  |  | 相手の機器の「送信元 IF」のアドレス |
| 回線番号（VC ID） | vc_id | 数（1〜4294967295） | ○ |  |  | 両端で同じ値 |
| 設定名 | profile | 文字 |  |  |  | pseudowire-class の名前。空ならパックが付ける |
| 送信元 IF | local_if | IF 名 | ○ |  |  | この IF のアドレスから送る |
| 張り方 | signaling | 選択（dynamic、manual） | ○ |  |  | dynamic = 両端が制御の通信で決める。manual = セッション ID とクッキーを手で決める |
| トンネルのパスワード | password | 秘密の値 |  |  |  | dynamic のとき。空 = 認証しない 画面とレポートでは伏せます |
| 自分の名前 | local_name | 文字 |  |  |  | 認証で名乗る名前。空なら機器のホスト名 |
| Hello 間隔（秒） | hello | 数（0〜） |  |  |  |  |
| 自分のセッション ID | local_session_id | 数（1〜） |  |  |  | manual のとき必須。相手の「相手のセッション ID」と同じ値 |
| 相手のセッション ID | remote_session_id | 数（1〜） |  |  |  | manual のとき必須 |
| 自分のクッキー | local_cookie | 文字 |  |  |  | manual のとき。大きさ（4 か 8）と値。例 4 54321 |
| 相手のクッキー | remote_cookie | 文字 |  |  |  | manual のとき。相手の「自分のクッキー」と同じ値 |
| 順序の確認 | sequencing | 選択（transmit、receive、both） |  |  |  |  |
| 経路 MTU の検出 | pmtu | 有効・無効 |  |  |  |  |
| DF ビットを立てる | df_bit | 有効・無効 |  |  |  |  |

## L2TP

<a id="l2tp_groups"></a>内部名 `l2tp_groups`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  | Cisco は vpdn-group の名前。NEC IX は、lns なら PPP プロファイル、lac なら URL リストの名前 |
| 役割 | role | 選択（lns、lac） | ○ |  |  | lns = 受ける側（リモートアクセスの受け口・回線を受ける側）。lac = PPP を LNS へ運ぶ側 |
| 受け口の IF | logical_ifs | IF 名。複数可 |  |  |  | lns: つないだ相手が乗る IF（Cisco は Virtual-Template を 1 つ、NEC IX はトンネル IF を同時につなぐ数だけ）。lac（NEC IX）: LNS へのトンネル IF |
| PPPoE を受ける IF | access_ifs | IF 名。複数可 |  |  |  | lac（NEC IX）: 配下の PPPoE を受けて L2TP へ渡す IF |
| 相手アドレス | peer_address | 文字 |  |  |  | lac のとき必須: LNS のアドレス |
| 相手の名前 | peer_name | 文字 |  |  |  | lns: 受け付ける相手（LAC）の名前 |
| 自分の名前 | local_name | 文字 |  |  |  | トンネルで名乗る名前 |
| トンネルの認証 | tunnel_auth | 有効・無効 |  |  | ○ | 無効 = トンネルを張るときに相手を確かめない |
| トンネルのパスワード | password | 秘密の値 |  |  |  | 画面とレポートでは伏せます |
| 運ぶドメイン | domains | 文字。複数可 |  |  |  | lac: 接続 ID の @ の後ろがこの名前の PPP を運ぶ |
| 利用者の認証 | auth | 選択（chap、pap、chap_pap、mschap_v2） |  |  |  | lns: つないできた利用者に求める認証 |
| 払い出すアドレスの先頭 | pool_start | IPv4 アドレス |  |  |  | lns: 利用者に配るアドレスの範囲 |
| 払い出すアドレスの末尾 | pool_end | IPv4 アドレス |  |  |  |  |
| 配る DNS サーバ | dns_servers | IPv4 アドレス。複数可 |  |  |  | lns。2 つまで |
| IPsec の設定名 | ipsec_policy | 参照（ipsec_tunnels.name） |  |  |  | lns: この受け口を守る IPsec の行の名前（IPsec のシート。相手が any で、モードが transport の行） |
| 無通信で切る時間（秒） | idle_timeout | 数（1〜） |  |  |  |  |

## L2TP 接続ユーザ

<a id="l2tp_users"></a>内部名 `l2tp_users`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| L2TP の名前 | group | 参照（l2tp_groups.name） | ○ | ○ |  |  |
| 接続 ID | name | 文字 | ○ | ○ |  |  |
| 接続パスワード | password | 秘密の値 | ○ |  |  | CHAP で確かめるので、ハッシュでは持てない 画面とレポートでは伏せます |
| 固定で払い出すアドレス | address | IPv4 アドレス |  |  |  |  |

## VLAN

<a id="vlans"></a>内部名 `vlans`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| VLAN 番号 | vlan_id | 数（1〜4094） | ○ | ○ |  |  |
| VLAN 名 | name | 文字 |  |  |  | 1〜32 字 |
| 説明 | description | 文字 |  |  |  | VLAN の説明の行を持つ機器だけ（名前とは別の文） |
| 状態 | state | 選択（active、suspend） |  |  |  | active = 使う。suspend = 定義は残して通信を止める。空 = 機器の既定（active） |
| この機器で止める | shutdown | 有効・無効 |  |  |  | この機器の中でだけ、VLAN の通信を止める |
| 遠隔ミラー用 | remote_span | 有効・無効 |  |  |  | ポートミラーの通信を、別のスイッチへ運ぶための VLAN |
| プライベート VLAN の種類 | private_vlan | 選択（primary、isolated、community） |  |  |  |  |
| プライベート VLAN のセカンダリ | private_vlan_secondaries | 文字。複数可 |  |  |  | primary の VLAN に結び付けるセカンダリの VLAN。例 501-503 |
| VLAN の IF に写すセカンダリ | svi_pvlan_secondaries | 文字。複数可 |  |  |  | プライマリの VLAN の IF（Vlan<番号>）で、L3 の通信を受けるセカンダリの VLAN。例 101-102 |

## スイッチポート

<a id="switchports"></a>内部名 `switchports`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| IF 名 | if_name | IF 名 | ○ | ○ |  | ポート、または LAG の IF |
| モード | mode | 選択（access、trunk、dynamic_auto、dynamic_desirable、routed、hybrid、pvlan_host、pvlan_promiscuous、dot1q_tunnel、pvlan_trunk_promiscuous、pvlan_trunk_secondary） |  |  |  | access = 1 つの VLAN にタグなしで入る。trunk = 複数の VLAN をタグ付きで通す。routed = L3 のポートとして使う。空 = 機器の既定 |
| アクセス VLAN | access_vlan | 数（1〜4094） |  |  |  |  |
| ネイティブ VLAN | native_vlan | 数（1〜4094） |  |  |  | トランクでタグを付けずに通す VLAN。空 = 機器の既定（ふつう 1） |
| 許可 VLAN | allowed_vlans | 文字。複数可 |  |  |  | トランクで通す VLAN。例 10,20,30-40。all = すべて、none = なし。空 = 機器の既定（ふつう すべて） |
| トランクのタグ方式 | trunk_encapsulation | 選択（dot1q、isl、negotiate） |  |  |  | 方式を選べる機器だけ |
| モードの自動交渉を止める | nonegotiate | 有効・無効 |  |  |  |  |
| 音声 VLAN | voice_vlan | 数（1〜4094） |  |  |  |  |
| すぐ転送にする（エッジポート） | stp_edge | 選択（on、trunk、off） |  |  |  | on = 端末をつなぐポートとして、つないですぐ転送にする（PortFast）。trunk = トランクでも同じにする。off = 全体の既定を、このポートでは止める |
| BPDU ガード | stp_bpdu_guard | 有効・無効 |  |  |  | BPDU を受けたらポートを止める |
| ストーム制御・ブロードキャスト | storm_broadcast | 文字 |  |  |  | 帯域に対する割合。例 10.00。速さで書くときは 500pps（1 秒あたりのパケット数）、64kbps、1500bps |
| ストーム制御・マルチキャスト | storm_multicast | 文字 |  |  |  |  |
| ストーム制御・ユニキャスト | storm_unicast | 文字 |  |  |  |  |
| ストームのときの動作 | storm_action | 選択（shutdown、trap） |  |  |  | 空 = 超えた分を捨てるだけ |
| ポートセキュリティ | port_security | 有効・無効 |  |  |  |  |
| 覚える MAC の数 | port_security_max | 数（1〜） |  |  |  |  |
| 違反のときの動作 | port_security_violation | 選択（protect、restrict、shutdown） |  |  |  |  |
| 覚えた MAC を設定に残す | port_security_sticky | 有効・無効 |  |  |  |  |
| タグ付きで通す VLAN（hybrid） | hybrid_tagged | 文字。複数可 |  |  |  | モードが hybrid のポートが、タグ付きで通す VLAN。10,20,30-40 の形 |
| タグなしで通す VLAN（hybrid） | hybrid_untagged | 文字。複数可 |  |  |  | モードが hybrid のポートが、タグなしで通す VLAN。入ってくるタグなしのフレームの VLAN は「ネイティブ VLAN」 |
| スパニングツリー（ポート） | stp_enabled | 有効・無効 |  |  |  | 無効 = このポートではスパニングツリーを止める。空 = 機器の既定（有効） |
| ガード | stp_guard | 選択（root、loop、none） |  |  |  | root = 上位の BPDU を受けたら止める（ルートガード）。loop = BPDU が来なくなっても転送にしない（ループガード）。none = 全体の既定のガードを、このポートでは止める |
| パスコスト | stp_cost | 数（1〜） |  |  |  |  |
| ポートの優先度 | stp_port_priority | 数（0〜240） |  |  |  |  |
| ループ検出をする VLAN | loop_detect_vlans | 文字。複数可 |  |  |  | このポートでループ検出をする VLAN。10,20,30-40 の形か all |
| ループのときの動作 | loop_detect_action | 選択（block、no_learning、shutdown） |  |  |  | 空 = 記録するだけ。block = 止める、no_learning = MAC を覚えない、shutdown = ポートを落とす |
| DHCP スヌーピングで信頼する | dhcp_snooping_trust | 有効・無効 |  |  |  | 有効 = DHCP サーバのいる側のポート |
| 音声 VLAN の伝え方 | voice_vlan_mode | 選択（dot1p、none、untagged） |  |  |  | 番号を使わないとき: dot1p = 優先度だけのタグ。untagged = タグなし。none = 電話機に何も伝えない |
| ストーム制御・ブロードキャストの下限 | storm_broadcast_low | 文字 |  |  |  | ここまで下がったら通信を戻す値。上の値と同じ書き方（10.00、500pps、64kbps）で、同じ単位にする |
| ストーム制御・マルチキャストの下限 | storm_multicast_low | 文字 |  |  |  |  |
| ストーム制御・ユニキャストの下限 | storm_unicast_low | 文字 |  |  |  |  |
| 許可する MAC アドレス | port_security_macs | 文字。複数可 |  |  |  | 手で決めた MAC アドレス。0000.5e00.5301 の形。VLAN を限るときは 0000.5e00.5301/10（トランクの VLAN 10）、0000.5e00.5301/access、0000.5e00.5301/voice |
| 覚えた MAC アドレス | port_security_sticky_macs | 文字。複数可 |  |  |  | 機器が覚えて設定に残したアドレス。書き方は「許可する MAC アドレス」と同じ |
| MAC を忘れるまでの時間（分） | port_security_aging_time | 数（0〜1440） |  |  |  | 0 = 忘れない |
| MAC の忘れ方 | port_security_aging_type | 選択（absolute、inactivity） |  |  |  | absolute = 覚えてからの時間。inactivity = 通信がなくなってからの時間 |
| 手で決めた MAC も忘れる | port_security_aging_static | 有効・無効 |  |  |  |  |
| 保護ポート | protected | 有効・無効 |  |  |  | 保護ポートどうしは、同じ VLAN でも通信させない |
| BPDU フィルタ | stp_bpdu_filter | 有効・無効 |  |  |  | BPDU を送らず、受けても捨てる。有効・無効のどちらも書ける |
| スパニングツリーのリンクの種類 | stp_link_type | 選択（point_to_point、shared） |  |  |  | 空 = 二重から機器が決める |
| プライベート VLAN のプライマリ | pvlan_primary | 数（1〜4094） |  |  |  | モードが pvlan_host・pvlan_promiscuous のポートが属するプライマリの VLAN |
| プライベート VLAN のセカンダリ（ポート） | pvlan_secondaries | 文字。複数可 |  |  |  | pvlan_host は 1 つ。pvlan_promiscuous は並び（501-503） |
| 片方向リンクの検出（UDLD） | udld | 選択（enable、aggressive、disable） |  |  |  | enable・aggressive = このポートで使う。disable = 全体の設定を、このポートでは止める |
| DHCP の受信の上限（毎秒） | dhcp_snooping_rate | 数（1〜） |  |  |  |  |
| ARP 検査の信頼ポート | arp_inspection_trust | 有効・無効 |  |  |  |  |
| VTP で刈り込んでよい VLAN | trunk_pruning_vlans | 文字。複数可 |  |  |  | トランクで、VTP プルーニングの対象にする VLAN。10,20,30-40 の形。空 = 機器の既定（すべて） |
| 宛先の分からないユニキャストを流さない | block_unicast | 有効・無効 |  |  |  |  |
| 宛先の分からないマルチキャストを流さない | block_multicast | 有効・無効 |  |  |  |  |
| PoE の給電 | poe | 選択（auto、never、static） |  |  |  | auto = つながった機器を見つけたら給電する。never = 給電しない。static = 先に電力を取っておく。空 = 機器の既定（auto） |
| PoE の上限（mW） | poe_max | 数（1〜） |  |  |  | 給電の上限。auto・static のときだけ |
| PoE の優先度 | poe_priority | 選択（high、low） |  |  |  | 電源が足りないとき、low のポートから止める。空 = 機器の既定（low） |
| PoE の使いすぎを止める | poe_police | 有効・無効 |  |  |  | 使っている電力が上限を超えたら、給電を止める（「使いすぎを記録だけする」なら止めない） |
| 送信元の確かめ（IP ソースガード） | ip_source_guard | 選択（ip、ip_mac） |  |  |  | DHCP スヌーピングで覚えた組と違う送信元を捨てる。ip = IP アドレスを見る。ip_mac = IP アドレスと MAC アドレスを見る |
| ARP の受信の上限（毎秒） | arp_inspection_rate | 数（1〜2048） |  |  |  | 空 = 機器の既定（信頼しないポートは 15） |
| ARP の上限を見る長さ（秒） | arp_inspection_burst | 数（1〜15） |  |  |  |  |
| ARP の受信の上限なし | arp_inspection_unlimited | 有効・無効 |  |  |  | 有効 = 上限を設けない（受信の上限と一緒には書かない） |
| ポートの認証（802.1X） | auth_port_control | 選択（auto、force_authorized、force_unauthorized） |  |  |  | auto = 認証が通るまで通さない。force_authorized = いつも通す。force_unauthorized = いつも通さない |
| 認証する端末の数 | auth_host_mode | 選択（single_host、multi_host、multi_auth、multi_domain） |  |  |  | single_host = 1 台。multi_host = 1 台が通れば全部。multi_auth = 1 台ずつ。multi_domain = データ 1 台と電話 1 台。空 = 機器の既定（single_host） |
| 認証を試す順 | auth_order | 選択（dot1x、mab、webauth）。複数可 |  |  |  | 例 dot1x,mab |
| 認証の優先順 | auth_priority | 選択（dot1x、mab、webauth）。複数可 |  |  |  |  |
| 定期的に認証し直す | auth_periodic | 有効・無効 |  |  |  |  |
| 認証し直す間隔 | auth_reauth_period | 文字 |  |  |  | 秒か server（認証サーバが決める）。空 = 機器の既定（3600 秒） |
| 認証の前も通す（オープン） | auth_open | 有効・無効 |  |  |  |  |
| 認証の数を超えたときの動作 | auth_violation | 選択（protect、replace、restrict、shutdown） |  |  |  | 空 = 機器の既定（shutdown） |
| MAC アドレスで認証する（MAB） | mab | 選択（on、eap） |  |  |  | on = 使う。eap = EAP で問い合わせる |
| 802.1X の役 | dot1x_pae | 選択（authenticator、supplicant、both） |  |  |  | authenticator = 端末を認証する側 |
| 802.1X の要求を送り直す間隔（秒） | dot1x_tx_period | 数（1〜65535） |  |  |  |  |
| 802.1X の要求を送り直す回数 | dot1x_max_reauth_req | 数（1〜10） |  |  |  |  |
| 認証の進め方のポリシー | auth_policy | 文字 |  |  |  | 「認証の進め方」の表のポリシー名（Cisco の service-policy type control subscriber）。書いた IF は、認証の行を新しい形（access-session）で書く |
| 認証前に止める向き | auth_control_direction | 選択（both、in） |  |  |  | both = 送受とも止める（既定）。in = 受信だけ止める（端末を起こせる） |
| 認証に失敗した端末の VLAN | auth_fail_vlan | 数（1〜4094） |  |  |  | 古い形だけ（新しい形はポリシーに書く） |
| 失敗のあと認証し直す回数 | auth_fail_retry | 数（0〜5） |  |  |  |  |
| 失敗したら次の方式を試す | auth_fail_next_method | 有効・無効 |  |  |  |  |
| 認証サーバが止まったときの VLAN | auth_dead_vlan | 数（1〜4094） |  |  |  | 新しく来た端末をこの VLAN に入れる（古い形だけ） |
| 認証サーバが止まったとき入れ直す VLAN | auth_dead_reinit_vlan | 数（1〜4094） |  |  |  | 認証済みの端末も含めてこの VLAN に入れ直す（古い形だけ） |
| 認証サーバが止まったら音声 VLAN を許す | auth_dead_voice | 有効・無効 |  |  |  |  |
| 認証サーバが戻ったら認証し直す | auth_alive_reinit | 有効・無効 |  |  |  |  |
| 802.1X に答えない端末の VLAN | auth_noresponse_vlan | 数（1〜4094） |  |  |  |  |
| Web 認証に切り替えるときのプロファイル | auth_webauth_fallback | 文字 |  |  |  |  |
| 認証をやり直すまでの時間（秒） | auth_restart | 数（1〜65535） |  |  |  |  |
| 無通信で認証を切る時間 | auth_inactivity | 文字 |  |  |  | 秒か server（認証サーバが決める） |
| リンクの暗号化（MACsec）の方針 | auth_linksec | 選択（must_secure、must_not_secure、should_secure） |  |  |  |  |
| 端末が離れてもインタフェースのテンプレートを残す | auth_template_sticky | 有効・無効 |  |  |  |  |
| 自動の設定（Autoconf）を使わない | auth_autoconf_off | 有効・無効 |  |  |  |  |
| 802.1X の応答を待つ時間（サプリカント・秒） | dot1x_auth_period | 数（1〜65535） |  |  |  |  |
| 802.1X の失敗のあと送り直すまでの時間（サプリカント・秒） | dot1x_held_period | 数（1〜65535） |  |  |  |  |
| 802.1X の失敗のあと待つ時間（秒） | dot1x_quiet_period | 数（1〜65535） |  |  |  |  |
| 802.1X の開始の要求を無視する時間（秒） | dot1x_ratelimit_period | 数（1〜65535） |  |  |  |  |
| 認証サーバの応答を待つ時間（秒） | dot1x_server_timeout | 数（1〜65535） |  |  |  |  |
| 802.1X の開始を送り直す間隔（サプリカント・秒） | dot1x_start_period | 数（1〜65535） |  |  |  |  |
| 端末の応答を待つ時間（秒） | dot1x_supp_timeout | 数（1〜65535） |  |  |  |  |
| 802.1X の要求を送る回数（応答なし） | dot1x_max_req | 数（1〜10） |  |  |  |  |
| 802.1X で名乗る資格情報の名前 | dot1x_credentials | 文字 |  |  |  | このポートが端末として認証を受けるとき（サプリカント） |
| 追跡する端末のアドレスの上限 | ip_device_tracking_max | 数（1〜10） |  |  |  |  |
| 機器追跡のポリシー | fhs_device_tracking_policy | 文字 |  |  |  | 「端末の守りのポリシー」の種類 device_tracking の名前 |
| RA ガードのポリシー | fhs_ra_guard_policy | 文字 |  |  |  |  |
| IPv6 スヌーピングのポリシー | fhs_ipv6_snooping_policy | 文字 |  |  |  |  |
| DHCPv6 ガードのポリシー | fhs_dhcpv6_guard_policy | 文字 |  |  |  |  |
| 覚える MAC の数（アクセス VLAN） | port_security_max_access | 数（1〜） |  |  |  |  |
| 覚える MAC の数（音声 VLAN） | port_security_max_voice | 数（1〜） |  |  |  |  |
| 送信元の確かめで固定のアドレスも覚える | ip_source_guard_tracking | 有効・無効 |  |  |  | 「送信元の確かめ」と一緒に書く |
| 電話の先の PC の優先度をそのまま使う | priority_extend_trust | 有効・無効 |  |  |  | IP 電話につないだ PC から来るフレームの CoS を信頼する（「電話の先の PC の CoS」と一緒には書かない） |
| 電話の先の PC の CoS | priority_extend_cos | 数（0〜7） |  |  |  | IP 電話につないだ PC から来るフレームに付け直す CoS |
| VLAN の IF の上げ下げに数えない | autostate_exclude | 有効・無効 |  |  |  | このポートが上がっていても、VLAN の IF を上げる理由にしない（ミラーの先のポートなど） |
| 予備のポート（Flex Link） | backup_if | IF 名 |  |  |  | このポートが落ちたら、代わりに通信するポート |
| プライベート VLAN のトランクで通す VLAN | pvlan_trunk_allowed | 文字。複数可 |  |  |  | モードが pvlan_trunk_promiscuous・pvlan_trunk_secondary のポートで、ふつうの VLAN として通す VLAN |
| プライベート VLAN のトランクのネイティブ VLAN | pvlan_trunk_native | 数（1〜4094） |  |  |  |  |
| プライベート VLAN のトランクの組 | pvlan_trunk_pairs | 文字。複数可 |  |  |  | プライマリ:セカンダリ の形（例 100:101）。pvlan_trunk_secondary はプライマリ 1 つにセカンダリ 1 つ、pvlan_trunk_promiscuous はプライマリ 1 つにセカンダリをいくつも書ける（100:101 と 100:102 の 2 つの値） |
| 構成が変わったらマルチキャストを流す | igmp_tcn_flood | 有効・無効 |  |  |  | 空 = 機器の既定（流す）。無効 = 流さない |
| リンク状態の連動の番号（ポート） | link_state_group | 数（1〜10） |  |  |  |  |
| リンク状態の連動の役 | link_state_role | 選択（upstream、downstream） |  |  |  | upstream = 上り（落ちたら下りを落とす）。downstream = 下り（上りに合わせて落ちる） |
| 自動の QoS | auto_qos | 選択（voip_cisco_phone、voip_cisco_softphone、voip_trust、trust_cos、trust_dscp、video_cts、video_ip_camera、video_media_player）。複数可 |  |  |  | 機器が QoS の設定を自動で作る（Cisco の auto qos。作られた class-map・policy-map は QoS の表に入る） |
| 電源が戻ったらすぐ給電する（Fast PoE） | poe_ha | 有効・無効 |  |  |  | 電源が切れて戻ったとき、機器が起動しきる前に給電を始める。「再起動の間も給電を続ける」と組で使う |
| 再起動の間も給電を続ける（Perpetual PoE） | poe_perpetual | 有効・無効 |  |  |  | reload で機器を再起動する間も、給電を止めない |
| 4 対で給電する | poe_four_pair | 有効・無効 |  |  |  |  |
| PoE の見込みの電力（mW） | poe_consumption | 数（4000〜30000） |  |  |  | つながる機器が使う電力として、電源の割り当てに見込む値（機器の申告より優先する）。空 = 機器の申告・クラスで決める |
| PoE の使いすぎを記録だけする | poe_police_log | 有効・無効 |  |  |  | 「PoE の使いすぎを止める」で、上限を超えても給電を止めず、記録だけ出す |

## LAG のメンバー

<a id="lags"></a>内部名 `lags`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| IF 名 | if_name | IF 名 | ○ | ○ |  | 束ねるポート |
| LAG の番号 | group | 数（1〜） | ○ |  |  | 同じ番号のポートを 1 本に束ねる。LAG の IF（Cisco は Port-channel<番号>）の設定は、インタフェースとスイッチポートの表に書く |
| 束ね方 | mode | 選択（on、active、passive、auto、desirable） |  |  |  | on = 固定。active・passive = LACP。auto・desirable = PAgP（Cisco） |
| LACP の短いタイムアウト | lacp_short | 有効・無効 |  |  |  | 有効 = 相手に 1 秒ごとの送信を求める |
| PAgP を黙らない相手として扱う | non_silent | 有効・無効 |  |  |  | 束ね方が auto・desirable のときだけ（Cisco の non-silent） |
| 束ねる手順の指定 | protocol | 選択（lacp、pagp） |  |  |  | ポートで使う手順を先に決める（Cisco の channel-protocol） |
| LACP のポート優先度 | lacp_port_priority | 数（1〜65535） |  |  |  |  |

## L2 の全体設定

<a id="l2_settings"></a>内部名 `l2_settings`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| スパニングツリーを使う | stp_enabled | 有効・無効 |  |  |  | 機器全体の有効・無効。空 = 機器の既定（メーカーで違う） |
| スパニングツリーの方式 | stp_mode | 選択（pvst、rapid_pvst、mst、rstp、stp） |  |  |  | pvst・rapid_pvst = VLAN ごとの木（rapid は収束の速い方式）。mst = MSTP。rstp・stp = 機器に 1 本の木（RSTP・STP） |
| 優先度（機器全体） | stp_priority | 数（0〜65535） |  |  |  | 機器に 1 本の木（rstp・stp）と、MSTP の共通の木での優先度。VLAN ごとの優先度は「VLAN ごとのスパニングツリー」に書く |
| アクセスポートをすぐ転送にする | stp_edge_default | 有効・無効 |  |  |  | 全体の既定（PortFast default） |
| エッジポートの BPDU ガード | stp_bpdu_guard_default | 有効・無効 |  |  |  | すぐ転送にするポートすべてに BPDU ガードを掛ける |
| 拡張システム ID | stp_extend_system_id | 有効・無効 |  |  |  |  |
| L3 の転送 | ip_routing | 有効・無効 |  |  |  | L3 スイッチで経路による転送を使う |
| デフォルトゲートウェイ | default_gateway | IPv4 アドレス |  |  |  | L3 の転送を使わない機器（L2 スイッチ）の管理通信の出口 |
| VTP のモード | vtp_mode | 選択（server、client、transparent、off） |  |  |  |  |
| VTP のドメイン名 | vtp_domain | 文字 |  |  |  |  |
| ブリッジと L3 の併用（IRB） | bridge_irb | 有効・無効 |  |  |  | ブリッジグループを BVI で L3 につなぐ |
| ルートブリッジの指定（機器全体） | stp_root | 選択（primary、secondary） |  |  |  | primary = ルートブリッジにする、secondary = 予備のルートブリッジにする（優先度を機器が決める） |
| Hello 間隔（秒） | stp_hello | 数 |  |  |  | 機器に 1 本の木と、MSTP の共通の木 |
| 転送遅延（秒） | stp_forward | 数 |  |  |  |  |
| 最大エージ（秒） | stp_max_age | 数 |  |  |  |  |
| MST リージョン名 | mst_name | 文字 |  |  |  |  |
| MST リビジョン | mst_revision | 数（0〜65535） |  |  |  |  |
| ループ検出をする VLAN（全体） | loop_detect_vlans | 文字。複数可 |  |  |  | すべてのポートでループ検出をする VLAN。10,20,30-40 の形か all |
| ループのときの動作（全体） | loop_detect_action | 選択（shutdown） |  |  |  | 空 = 記録するだけ |
| ループ検出の間隔（秒） | loop_detect_interval | 数 |  |  |  |  |
| DHCP スヌーピング | dhcp_snooping | 有効・無効 |  |  |  |  |
| ポートセキュリティを使う | port_security | 有効・無効 |  |  |  | 機器全体で入り切りする機器だけ（NEC QX の port-security enable） |
| LACP のシステム優先度 | lacp_system_priority | 数（0〜65535） |  |  |  |  |
| ループガードを全体の既定にする | stp_loopguard_default | 有効・無効 |  |  |  |  |
| エッジポートの BPDU フィルタ | stp_bpdu_filter_default | 有効・無効 |  |  |  | すぐ転送にするポートすべてに BPDU フィルタを掛ける |
| スパニングツリーのコストの桁 | stp_pathcost_method | 選択（short、long） |  |  |  | short = 16 ビット。long = 32 ビット |
| BackboneFast | stp_backbonefast | 有効・無効 |  |  |  |  |
| UplinkFast | stp_uplinkfast | 有効・無効 |  |  |  |  |
| LAG の振り分け方 | lag_load_balance | 選択（dst-ip、dst-mac、dst-mixed-ip-port、dst-port、src-dst-ip、src-dst-mac、src-dst-mixed-ip-port、src-dst-port、src-ip、src-mac、src-mixed-ip-port、src-port） |  |  |  | どの値でメンバーに振り分けるか |
| VTP の版 | vtp_version | 選択（1、2、3） |  |  |  |  |
| VTP のパスワード | vtp_password | 秘密の値 |  |  |  | 画面とレポートでは伏せます |
| VTP プルーニング | vtp_pruning | 有効・無効 |  |  |  |  |
| 自動で戻す停止の原因 | errdisable_recovery_causes | 文字。複数可 |  |  |  | 止まったポートを自動で戻す原因（機器の語。bpduguard、psecure-violation など。all = すべて） |
| 自動で戻すまでの時間（秒） | errdisable_recovery_interval | 数（30〜86400） |  |  |  |  |
| 片方向リンクの検出（UDLD） | udld | 選択（enable、aggressive） |  |  |  | 光のポート全体の既定 |
| UDLD の送信間隔（秒） | udld_message_time | 数（1〜90） |  |  |  |  |
| CDP | cdp | 有効・無効 |  |  |  | 機器全体の有効・無効。空 = 機器の既定 |
| CDP の送信間隔（秒） | cdp_timer | 数 |  |  |  |  |
| CDP の保持時間（秒） | cdp_holdtime | 数 |  |  |  |  |
| LLDP | lldp | 有効・無効 |  |  |  | 機器全体の有効・無効。空 = 機器の既定 |
| LLDP の送信間隔（秒） | lldp_timer | 数 |  |  |  |  |
| LLDP の保持時間（秒） | lldp_holdtime | 数 |  |  |  |  |
| LLDP の再初期化の待ち（秒） | lldp_reinit | 数 |  |  |  |  |
| DHCP スヌーピングの VLAN | dhcp_snooping_vlans | 文字。複数可 |  |  |  | 例 10,20,30-40 |
| DHCP スヌーピングの option 82 | dhcp_snooping_option82 | 有効・無効 |  |  |  | 有効・無効のどちらも書ける（無効 = 中継情報を付けない） |
| ARP 検査の VLAN | arp_inspection_vlans | 文字。複数可 |  |  |  |  |
| MAC アドレスを忘れるまでの時間（秒） | mac_aging_time | 数（0〜1000000） |  |  |  | 0 = 忘れない |
| 内部 VLAN の振り方 | vlan_internal_allocation | 選択（ascending、descending） |  |  |  | L3 のポートのために機器が内部で使う VLAN を、小さい番号から（ascending）か大きい番号から（descending）振る |
| スイッチ全体の MTU | system_mtu | 数 |  |  |  |  |
| ループとみなす回数 | loop_detect_threshold | 数（1〜10000） |  |  |  |  |
| ループ検出の窓の大きさ | loop_detect_window | 数（1〜5） |  |  |  |  |
| BVI の数 | bvi_count | 数（1〜64） |  |  |  | 機器が持つ BVI の数を変える（対応する機器だけ） |
| ARP 検査で確かめる項目 | arp_inspection_validate | 選択（src-mac、dst-mac、ip）。複数可 |  |  |  | src-mac・dst-mac = フレームと ARP の中の MAC が合うか。ip = あり得ない IP アドレスでないか |
| 信頼しないポートの option 82 を受ける | dhcp_snooping_allow_untrusted | 有効・無効 |  |  |  |  |
| DHCP スヌーピングの控えの置き場所 | dhcp_snooping_database | 文字 |  |  |  | 覚えた組を書き出す先（flash:snoop.db など） |
| MAC アドレスの変化を知らせる | mac_notification | 有効・無効 |  |  |  |  |
| MAC の変化を知らせる間隔（秒） | mac_notification_interval | 数（0〜） |  |  |  |  |
| MAC の変化の控えの数 | mac_notification_history | 数（0〜） |  |  |  |  |
| MAC アドレスの移動を知らせる | mac_move_notification | 有効・無効 |  |  |  |  |
| 802.1X を使う | dot1x | 有効・無効 |  |  |  | 機器全体で 802.1X の認証を使う |
| LAG の設定違いを見張る | stp_etherchannel_guard | 有効・無効 |  |  |  | 空 = 機器の既定（見張る）。無効 = 見張らない |
| ポートを止めない原因 | errdisable_detect_off | 文字。複数可 |  |  |  | 見つけてもポートを止めない原因（機器の語。loopback など） |
| 資源の割り当ての型（SDM） | sdm_template | 文字 |  |  |  | スイッチの表の大きさの割り当て（機器の語。access など）。変えたら再起動が要る |
| UplinkFast の更新の送信の上限（毎秒） | stp_uplinkfast_rate | 数（0〜32000） |  |  |  |  |
| MST のホップ数の上限 | mst_max_hops | 数（1〜255） |  |  |  |  |
| 1 秒に送る BPDU の数 | stp_tx_hold_count | 数（1〜20） |  |  |  |  |
| ブリッジアシュアランス | stp_bridge_assurance | 有効・無効 |  |  |  | 空 = 機器の既定（有効）。無効 = 使わない |
| LAG の振り分けに使う値（組み合わせ） | lag_load_balance_extended | 選択（dst-ip、dst-mac、dst-port、ipv6-label、l3-proto、src-ip、src-mac、src-port）。複数可 |  |  |  | いくつかの値を組み合わせて振り分ける（「LAG の振り分け方」の代わり） |
| リンク状態の連動の番号 | link_state_tracks | 文字。複数可 |  |  |  | 上りのポートが落ちたら下りのポートも落とす連動を使う番号（1〜10）。ポートの役はスイッチポートの表に書く |
| IGMP スヌーピング | igmp_snooping | 有効・無効 |  |  |  | 空 = 機器の既定（有効）。無効 = 機器全体で使わない |
| IGMP の問い合わせ役（全体） | igmp_querier | 有効・無効 |  |  |  | マルチキャストのルータが無い L2 で、スイッチが代わりに問い合わせる |
| 問い合わせの送信元アドレス | igmp_querier_address | IPv4 アドレス |  |  |  |  |
| 問い合わせの IGMP の版 | igmp_querier_version | 数（1〜3） |  |  |  |  |
| 構成が変わったときに流し続ける問い合わせの数 | igmp_tcn_flood_query_count | 数（1〜10） |  |  |  |  |
| 構成が変わったら問い合わせを促す | igmp_tcn_query_solicit | 有効・無効 |  |  |  |  |
| IGMP の報告をまとめる | igmp_report_suppression | 有効・無効 |  |  |  | 空 = 機器の既定（有効）。無効 = 報告をすべてルータへ送る |
| 抜けたときの問い合わせの間隔（ミリ秒） | igmp_last_member_interval | 数（100〜32767） |  |  |  |  |
| IGMP の問い合わせの回数（ロバストネス） | igmp_robustness | 数（1〜3） |  |  |  |  |
| DHCP の送信元 MAC を確かめる | dhcp_snooping_verify_mac | 有効・無効 |  |  |  | 空 = 機器の既定（確かめる）。無効 = 確かめない |
| option 82 の remote-id | dhcp_snooping_remote_id | 文字 |  |  |  | 中継情報に入れる remote-id の文字。「remote-id にホスト名を使う」と一緒には書かない |
| remote-id にホスト名を使う | dhcp_snooping_remote_id_hostname | 有効・無効 |  |  |  |  |
| 控えを書き出すまでの待ち（秒） | dhcp_snooping_db_write_delay | 数（15〜86400） |  |  |  |  |
| 控えの書き出しをあきらめるまでの時間（秒） | dhcp_snooping_db_timeout | 数（0〜86400） |  |  |  |  |
| DHCP の組を見て覚えるだけにする（glean） | dhcp_snooping_glean | 有効・無効 |  |  |  | DHCP スヌーピングを使わずに、やり取りから組だけを覚える |
| ARP 検査の記録の控えの数 | arp_inspection_log_entries | 数（0〜1024） |  |  |  |  |
| ARP 検査の記録を出す数（間隔ごと） | arp_inspection_log_logs | 数（0〜1024） |  |  |  | 「記録を出す間隔」と組で書く |
| ARP 検査の記録を出す間隔（秒） | arp_inspection_log_interval | 数（0〜86400） |  |  |  |  |
| ネイティブ VLAN にもタグを付ける | vlan_dot1q_tag_native | 有効・無効 |  |  |  | すべてのトランクで、ネイティブ VLAN のフレームにもタグを付ける |
| スイッチの QoS を使う | qos_enabled | 有効・無効 |  |  |  | 受けた印（CoS・DSCP）でポートの待ち行列を分ける。空 = 機器の既定（古い Catalyst は使わない）。NEC QX はいつも働く |
| 受けた DSCP を書き換える | qos_dscp_rewrite | 有効・無効 |  |  |  | 信頼の設定・ポリシーで決めた DSCP を、送るパケットに書く。無効 = 受けたままの DSCP で送る。空 = 有効（機器の既定） |
| PoE の見込みの電力（既定。mW） | poe_consumption_default | 数（4000〜30000） |  |  |  | すべての PoE のポートで、つながる機器が使う電力として見込む値。空 = 機器の申告・クラスで決める |

## VLAN ごとのスパニングツリー

<a id="stp_vlans"></a>内部名 `stp_vlans`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| VLAN | vlans | 文字 | ○ | ○ |  | VLAN 番号。まとめて書くときは 10,20,30-40 |
| 優先度 | priority | 数（0〜65535） |  |  |  | 小さいほどルートブリッジになりやすい |
| Hello 間隔（秒） | hello_time | 数 |  |  |  |  |
| 転送遅延（秒） | forward_time | 数 |  |  |  |  |
| 最大エージ（秒） | max_age | 数 |  |  |  |  |
| ルートブリッジの指定 | root | 選択（primary、secondary） |  |  |  | primary・secondary（優先度を機器が決める） |
| スパニングツリーを使う | enabled | 有効・無効 |  |  |  | 無効 = この VLAN ではスパニングツリーを止める |
| ネットワークの直径 | root_diameter | 数（2〜7） |  |  |  | 「ルートブリッジの指定」と一緒に書く。スイッチの段数（2〜7） |

## スタックのメンバー

<a id="stack_members"></a>内部名 `stack_members`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| メンバー番号 | member | 数（1〜） | ○ | ○ |  |  |
| 機種の種別 | provision | 文字 |  |  |  | そのメンバーの機種の種別（機器が設定に持つ語） |
| 優先度 | priority | 数（1〜） |  |  |  | 大きいほどマスターになりやすい |
| 説明 | description | 文字 |  |  |  |  |

## IPv6 インタフェース

<a id="ipv6_interfaces"></a>内部名 `ipv6_interfaces`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| IF 名 | if_name | IF 名 | ○ | ○ |  | 固定の IPv6 アドレスは、シート「インタフェース」の「IPv6 アドレス」に書く |
| IPv6 を使う | enabled | 有効・無効 |  |  |  | アドレスを書かずに IPv6 を使う IF（リンクローカルだけで動かす） |
| リンクローカルアドレス | link_local | IPv6 アドレス |  |  |  | 例 fe80::1。空 = 機器が自動で作る |
| EUI-64 で付けるプレフィックス | eui64 | IPv6 ネットワーク。複数可 |  |  |  | 例 2001:db8:0:1::/64。下 64 ビットは機器が MAC アドレスから作る |
| エニーキャストアドレス | anycast | IPv6 アドレス/長さ。複数可 |  |  |  |  |
| 自動設定（RA を受ける） | autoconfig | 有効・無効 |  |  |  | ルータ広告（RA）を受けてアドレスを作る。IPoE の WAN 側 |
| RA の送り元をデフォルト経路にする | autoconfig_default | 有効・無効 |  |  |  |  |
| DHCPv6 でアドレスをもらう | dhcp_address | 有効・無効 |  |  |  |  |
| IPv6 MTU | mtu | 数（1280〜） |  |  |  |  |
| 入力 IPv6 フィルタ | acl_in | 参照（ipv6_acl_entries.acl） |  |  |  |  |
| 出力 IPv6 フィルタ | acl_out | 参照（ipv6_acl_entries.acl） |  |  |  |  |
| 入力 IPv6 フィルタ（2 つ目以降） | acl_in_more | 参照（ipv6_acl_entries.acl）。複数可 |  |  |  | 入力 IPv6 フィルタの後に、書いた順で見るリスト |
| 出力 IPv6 フィルタ（2 つ目以降） | acl_out_more | 参照（ipv6_acl_entries.acl）。複数可 |  |  |  | 出力 IPv6 フィルタの後に、書いた順で見るリスト |
| RA を送る | ra | 選択（send、reply_only、off） |  |  |  | send = 送る、reply_only = 問い合わせにだけ答える、off = 送らない。空 = 機器の既定 |
| RA の間隔・最大（秒） | ra_interval | 数 |  |  |  |  |
| RA の間隔・最小（秒） | ra_interval_min | 数 |  |  |  |  |
| RA のルータ生存時間（秒） | ra_lifetime | 数 |  |  |  |  |
| RA の M フラグ | ra_managed | 有効・無効 |  |  |  | アドレスを DHCPv6 でもらうよう端末に伝える |
| RA の O フラグ | ra_other | 有効・無効 |  |  |  | DNS などを DHCPv6 でもらうよう端末に伝える |
| RA で配る DNS サーバ | ra_dns | IPv6 アドレス。複数可 |  |  |  |  |
| RA で配る DNS の生存時間（秒） | ra_dns_lifetime | 数 |  |  |  |  |
| ND プロキシの LAN 側 IF | nd_proxy | IF 名 |  |  |  | WAN 側の IF の行に、LAN 側の IF 名を書く（プレフィックスを LAN と共有する IPoE） |
| ND プロキシの対象外リスト | nd_proxy_acl | 参照（ipv6_acl_entries.acl） |  |  |  |  |
| プレフィックスをもらう（DHCPv6-PD） | pd_request | 文字 |  |  |  | もらったプレフィックスに付ける名前。WAN 側の IF の行に書く |
| もらったプレフィックスから付ける | pd_from | 文字 |  |  |  | プレフィックスの名前（「プレフィックスをもらう」に書いた名前）。LAN 側の IF の行に書く |
| 付けるアドレスの下の部分 | pd_suffix | IPv6 アドレス/長さ |  |  |  | 例 ::1/64。もらったプレフィックスの後ろに足す |
| 下 64 ビットを EUI-64 で作る | pd_eui64 | 有効・無効 |  |  |  |  |
| DHCPv6 の Rapid Commit | rapid_commit | 有効・無効 |  |  |  |  |
| DHCPv6 でもらう情報 | dhcp_request | 選択（dns、domain、ntp）。複数可 |  |  |  |  |
| DHCPv6 で情報だけもらう | dhcp_info_only | 有効・無効 |  |  |  | アドレスやプレフィックスはもらわず、DNS などだけをもらう |
| DHCPv6 サーバ（名前） | dhcp_server | 文字 |  |  |  | この IF で DHCPv6 サーバを動かす。設定の名前を書く |
| DHCPv6 で配る DNS サーバ | dhcp_dns | IPv6 アドレス。ほかに dhcp。複数可 |  |  |  | アドレス。dhcp と書くと、WAN 側の DHCPv6 でもらった DNS を配る |
| DHCPv6 で配るドメイン名 | dhcp_domain | 文字 |  |  |  |  |
| DHCPv6 で配る NTP サーバ | dhcp_ntp | IPv6 アドレス。ほかに dhcp。複数可 |  |  |  | アドレス。dhcp と書くと、WAN 側の DHCPv6 でもらった NTP サーバを配る（NEC IX） |
| 下流へ配るプレフィックスの元 | dhcp_pd_pool | IPv6 ネットワーク |  |  |  | 下流のルータへ配るプレフィックスを、ここから切り出す。例 2001:db8::/32。「上流からもらったプレフィックスから配る」があるときは、もらったプレフィックスの下の部分（先頭から切り出すなら ::/56。もらったプレフィックスの部分は 0 で書く） |
| 下流へ配る長さ | dhcp_pd_length | 数（1〜128） |  |  |  | 1 台に配るプレフィックスの長さ。例 48 |
| 上流からもらったプレフィックスから配る | dhcp_pd_from | 文字 |  |  |  | WAN 側の「プレフィックスをもらう（DHCPv6-PD）」の名前。もらったプレフィックスを分けて、下流へ配り直す（NEC IX） |
| 配るプレフィックスの有効時間（秒） | dhcp_pd_valid | 数（0〜）。ほかに infinite |  |  |  | 秒か infinite（無期限）。推奨時間と組で書く。空 = 機器の既定 |
| 配るプレフィックスの推奨時間（秒） | dhcp_pd_preferred | 数（0〜）。ほかに infinite |  |  |  |  |
| 端末へ配るアドレスのプレフィックス | dhcp_address_prefix | IPv6 ネットワーク。複数可 |  |  |  | 端末へ DHCPv6 でアドレスを配る（Cisco） |
| IPv6 のポリシールーティング | policy_route | 文字 |  |  |  | この IF に入ってくる IPv6 の通信に当てる経路制御の方針の名前 |
| IPv6 の TCP MSS 調整 | tcp_mss | 数。ほかに auto |  |  |  | 数か auto（MTU から機器が決める。NEC IX） |
| ICMPv6 リダイレクトを送る | icmp_redirects | 有効・無効 |  |  |  | 空 = 機器の既定（送る） |
| ICMPv6 到達不能を送る | icmp_unreachables | 有効・無効 |  |  |  | 空 = 機器の既定（送る） |

## RA のプレフィックス

<a id="ipv6_ra_prefixes"></a>内部名 `ipv6_ra_prefixes`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| IF 名 | if_name | IF 名 | ○ | ○ |  |  |
| プレフィックス | prefix | IPv6 ネットワーク | ○ | ○ |  | 例 2001:db8:0:1::/64。IF のアドレスのプレフィックスは、行がなくても機器が RA に載せる |
| 有効時間（秒） | valid_lifetime | 数 |  |  | ○ |  |
| 推奨時間（秒） | preferred_lifetime | 数 |  |  | ○ |  |
| オンリンク | on_link | 有効・無効 |  |  | ○ | このプレフィックスが同じリンクにあると端末に伝える |
| 端末の自動設定に使う | autonomous | 有効・無効 |  |  | ○ | 端末がこのプレフィックスでアドレスを作ってよい |

## IPv6 スタティック経路

<a id="ipv6_routes"></a>内部名 `ipv6_routes`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| VRF | vrf | 参照（vrfs.name） |  | ○ |  | 空 = VRF なし（全体の経路表） |
| 宛先 | prefix | IPv6 ネットワーク | ○ | ○ |  | 例 2001:db8:10::/48。デフォルト経路は ::/0 |
| ネクストホップ | next_hop | IPv6 アドレス |  | ○ |  | リンクローカル（fe80::…）のときは出力 IF も書く |
| 出力 IF | out_if | IF 名。ほかに Null* |  | ○ |  | 捨てる経路の Null0 などは、インタフェースの表に行がなくてもよい |
| ネクストホップの決め方 | gateway_from | 選択（ra、dhcp） |  |  |  | 出力 IF だけを書いた経路で、RA の送り元（ra）か DHCPv6 サーバ（dhcp）をネクストホップにする |
| 優先度（distance） | distance | 数（1〜255） |  |  |  |  |
| 説明 | description | 文字 |  |  |  |  |
| タグ | tag | 数（0〜） |  |  |  | 経路に付ける印（再配布の条件に使う） |

## IPv6 フィルタ

<a id="ipv6_acl_entries"></a>内部名 `ipv6_acl_entries`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| リスト名 | acl | 文字 | ○ | ○ |  | IPv4 の ACL とは別の名前の世界（同じ名前でもよい） |
| 順番 | seq | 数 | ○ | ○ |  | 番号を持たない書き方では 10 刻みで振る |
| 動作 | action | 選択（permit、deny、remark） | ○ |  |  |  |
| プロトコル | protocol | 文字 |  |  |  | ip（すべて）、tcp、udp、icmp か番号 |
| 送信元 | src | 文字 |  |  |  | any、2001:db8::1（ホスト）、2001:db8:1::/64（ネットワーク） |
| 送信元ポート | src_port | 文字 |  |  |  | 80、1000-2000、>1023、<1024、!80 |
| 宛先 | dst | 文字 |  |  |  | 送信元と同じ書き方 |
| 宛先ポート | dst_port | 文字 |  |  |  | 送信元ポートと同じ書き方 |
| 付加条件 | flags | 選択（established、log、fragments、log_input、ack、fin、psh、rst、syn、urg）。複数可 |  |  |  |  |
| ICMPv6 の種類 | icmp_type | 文字 |  |  |  | 番号か、メーカーの語（echo-request など） |
| 注記 | remark | 文字 |  |  |  |  |
| DSCP | dscp | 数（0〜63） |  |  |  |  |
| ICMPv6 のコード | icmp_code | 数（0〜255） |  |  |  | ICMPv6 の種類を番号で書いた行だけ |

## IPv6 プレフィックスリスト

<a id="ipv6_prefix_lists"></a>内部名 `ipv6_prefix_lists`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  |  |
| 順番 | seq | 数 | ○ | ○ |  |  |
| 動作 | action | 選択（permit、deny） | ○ |  |  |  |
| 範囲 | prefix | IPv6 ネットワーク | ○ |  |  | 例 2001:db8::/32。すべては ::/0 と「長さの上限」128 |
| 長さの下限（ge） | ge | 数（0〜128） |  |  |  |  |
| 長さの上限（le） | le | 数（0〜128） |  |  |  |  |

## OSPFv3

<a id="ospfv3_processes"></a>内部名 `ospfv3_processes`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| プロセス番号 | process_id | 数 | ○ | ○ |  |  |
| ルータ ID | router_id | IPv4 アドレス |  |  |  | IPv4 アドレスの形（例 192.0.2.1） |
| 既定を受動にする | passive_default | 有効・無効 |  |  |  |  |
| デフォルト経路の広告 | default_originate | 選択（none、when_present、always） |  |  |  |  |
| 広告のメトリック | default_metric | 数 |  |  |  |  |
| 再配布する経路 | redistribute | 選択（connected、static、bgp、rip）。複数可 |  |  |  |  |

## OSPFv3 インタフェース

<a id="ospfv3_interfaces"></a>内部名 `ospfv3_interfaces`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| プロセス番号 | process_id | 数 | ○ | ○ |  |  |
| IF 名 | if_name | IF 名 | ○ | ○ |  |  |
| エリア | area | 文字 | ○ |  |  | 0 と 0.0.0.0 は同じ値として扱う |
| コスト | cost | 数 |  |  |  |  |
| 優先度 | priority | 数（0〜255） |  |  |  |  |
| Hello 間隔（秒） | hello | 数 |  |  |  |  |
| Dead 間隔（秒） | dead | 数 |  |  |  |  |
| 網の種類 | network_type | 選択（broadcast、point_to_point、nbma、point_to_multipoint） |  |  |  |  |
| 受動 | passive | 有効・無効 |  |  |  |  |
| 認証のアルゴリズム | auth_hash | 選択（md5、sha1、none） |  |  |  | IPsec の AH で隣接を認証する（Cisco の ipv6 ospf authentication）。none = エリアの認証をこの IF では使わない |
| 認証の SPI | auth_spi | 数（256〜4294967295） |  |  |  | 両端で同じ値 |
| 認証の鍵 | auth_key | 秘密の値 |  |  |  | 16 進の数字（md5 は 32 字、sha1 は 40 字）。両端で同じ値 画面とレポートでは伏せます |

## OSPFv3 エリア

<a id="ospfv3_areas"></a>内部名 `ospfv3_areas`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| プロセス番号 | process_id | 数 | ○ | ○ |  |  |
| エリア | area | 文字 | ○ | ○ |  |  |
| 種類 | type | 選択（normal、stub、totally_stub、nssa、totally_nssa） |  |  |  |  |
| 既定経路のコスト | default_cost | 数 |  |  |  |  |
| 集約して広告する範囲 | ranges | IPv6 ネットワーク。複数可 |  |  |  |  |
| 集約して広告しない範囲 | ranges_hidden | IPv6 ネットワーク。複数可 |  |  |  |  |
| 認証のアルゴリズム | auth_hash | 選択（md5、sha1） |  |  |  | エリアのすべての IF の隣接を IPsec の AH で認証する（Cisco の area … authentication） |
| 認証の SPI | auth_spi | 数（256〜4294967295） |  |  |  |  |
| 認証の鍵 | auth_key | 秘密の値 |  |  |  | 16 進の数字（md5 は 32 字、sha1 は 40 字） 画面とレポートでは伏せます |

## BGP IPv6 ネイバー

<a id="bgp_ipv6_neighbors"></a>内部名 `bgp_ipv6_neighbors`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| VRF | vrf | 参照（vrfs.name） |  | ○ |  | 空 = VRF なし（全体の経路表） |
| ネイバーアドレス | neighbor | IPv6 アドレス | ○ | ○ |  |  |
| 相手 AS 番号 | remote_as | 数 | ○ |  |  |  |
| 説明 | description | 文字 |  |  |  |  |
| 有効 | enabled | 有効・無効 |  |  |  |  |
| 送信元 IF | update_source | IF 名 |  |  |  |  |
| eBGP マルチホップ | ebgp_multihop | 数 |  |  |  |  |
| パスワード | password | 秘密の値 |  |  |  | 画面とレポートでは伏せます |
| ネクストホップを自分にする | next_hop_self | 有効・無効 |  |  |  |  |
| 受信経路の保持 | soft_reconfig_in | 有効・無効 |  |  |  |  |
| 受信フィルタ | prefix_list_in | 参照（ipv6_prefix_lists.name） |  |  |  |  |
| 送信フィルタ | prefix_list_out | 参照（ipv6_prefix_lists.name） |  |  |  |  |
| 受信の経路制御 | filter_in | 文字 |  |  |  | 条件の名前 |
| 送信の経路制御 | filter_out | 文字 |  |  |  | 条件の名前 |
| コミュニティを送る | send_community | 有効・無効 |  |  |  |  |
| 拡張コミュニティを送る | send_ext_community | 有効・無効 |  |  |  |  |

## SNMP ユーザ（版 3）

<a id="snmp_users"></a>内部名 `snmp_users`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| ユーザ名 | name | 文字 | ○ | ○ |  |  |
| グループ | group | 文字 | ○ |  |  | SNMP のグループの名前。同じグループの行は、段・ビュー・グループの接続元の制限を同じにする |
| セキュリティの段 | security_level | 選択（noauth、auth、priv） | ○ |  |  | グループの段。noauth = 認証なし、auth = 認証あり、priv = 認証と暗号化 |
| 読めるビュー | read_view | 文字 |  |  |  | 空 = 機器の既定のビュー |
| 書けるビュー | write_view | 文字 |  |  |  | 空 = 書き込みを許さない |
| 通知のビュー | notify_view | 文字 |  |  |  |  |
| グループの接続元の制限 | group_acl | 参照（acls.name） |  |  |  |  |
| 認証の方式 | auth | 選択（md5、sha、sha256、sha384、sha512） |  |  |  |  |
| 認証のパスワード | auth_key | 秘密の値 |  |  |  | 画面とレポートでは伏せます |
| 暗号化の方式 | priv | 選択（des、3des、aes128、aes192、aes256） |  |  |  |  |
| 暗号化のパスワード | priv_key | 秘密の値 |  |  |  | 画面とレポートでは伏せます |
| 接続元の制限 | acl | 参照（acls.name） |  |  |  |  |
| 版 | version | 選択（1、2c、3） |  |  |  | 空 = 3。版 1・2c のユーザは、グループに入れる名前だけ |
| 接続元の制限（IPv6） | ipv6_acl | 文字 |  |  |  |  |

## MSTP のインスタンス

<a id="stp_instances"></a>内部名 `stp_instances`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| インスタンス番号 | instance | 数（0〜4094） | ○ | ○ |  | 0 は共通の木（CIST）。VLAN を割り当てない |
| VLAN | vlans | 文字。複数可 |  |  |  | このインスタンスに割り当てる VLAN。10,20,30-40 の形 |
| 優先度 | priority | 数（0〜65535） |  |  |  |  |
| ルートブリッジの指定 | root | 選択（primary、secondary） |  |  |  | primary・secondary（優先度を機器が決める） |

## ポートミラー

<a id="mirror_sessions"></a>内部名 `mirror_sessions`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 番号 | session | 数（1〜） | ○ | ○ |  |  |
| 写す先の IF | destination_if | IF 名 |  |  |  | 写した通信を出すポート（測定器をつなぐ） |
| 写す元（両方向） | sources_both | IF 名。複数可 |  |  |  |  |
| 写す元（受信） | sources_rx | IF 名。複数可 |  |  |  |  |
| 写す元（送信） | sources_tx | IF 名。複数可 |  |  |  |  |
| 写す元の VLAN（両方向） | source_vlans | 文字。複数可 |  |  |  |  |
| 写す元の VLAN（受信） | source_vlans_rx | 文字。複数可 |  |  |  |  |
| 写す元の VLAN（送信） | source_vlans_tx | 文字。複数可 |  |  |  |  |
| 遠隔ミラーで受ける VLAN | source_remote_vlan | 数（2〜4094） |  |  |  | 別のスイッチから遠隔ミラー用の VLAN で運ばれた通信を写す |
| 遠隔ミラーで送る VLAN | destination_remote_vlan | 数（2〜4094） |  |  |  | 写した通信を遠隔ミラー用の VLAN で別のスイッチへ運ぶ（写す先の IF の代わり） |
| 写す VLAN を絞る | filter_vlans | 文字。複数可 |  |  |  | トランクの写す元から、この VLAN の通信だけを写す |
| 写す先で付けるタグ | destination_encap | 選択（replicate、dot1q） |  |  |  | replicate = 元のタグのまま。dot1q = 802.1Q のタグを付ける。空 = タグなし |
| 写す先のポートで受けた通信の扱い | destination_ingress | 選択（dot1q、untagged） |  |  |  | 写す先のポートにつないだ機器からの通信も通す（測定器の応答など）。dot1q = タグ付きで受ける。untagged = タグなしで受ける |
| 写す先のポートで受けた通信の VLAN | destination_ingress_vlan | 数（1〜4094） |  |  |  |  |

## 時間帯

<a id="time_ranges"></a>内部名 `time_ranges`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  | ACL の行の「効かせる時間帯」から、この名前で指す |
| 順番 | seq | 数 | ○ | ○ |  | 取り込みでは 10 刻みで振る |
| 種類 | kind | 選択（periodic、absolute） | ○ |  |  | periodic = 毎週くり返す。absolute = 日時で区切る（1 つの名前に 1 行まで） |
| 曜日 | days | 選択（monday、tuesday、wednesday、thursday、friday、saturday、sunday、daily、weekdays、weekend）。複数可 |  |  |  | periodic だけ |
| 開始の時刻 | start_time | 文字 |  |  |  | 8:00 の形（24 時間） |
| 終了の曜日 | end_days | 選択（monday、tuesday、wednesday、thursday、friday、saturday、sunday、daily、weekdays、weekend）。複数可 |  |  |  | 開始と違う曜日に終わるときだけ |
| 終了の時刻 | end_time | 文字 |  |  |  | 18:00 の形 |
| 開始の日 | start_date | 文字 |  |  |  | absolute だけ。2026-01-31 の形 |
| 終了の日 | end_date | 文字 |  |  |  | absolute だけ。2026-12-31 の形 |

## オブジェクトグループ

<a id="object_groups"></a>内部名 `object_groups`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  | ACL の行の「送信元のグループ」「宛先のグループ」「サービスのグループ」から、この名前で指す |
| 種類 | kind | 選択（network、service） | ○ |  |  | network = アドレスのまとまり。service = プロトコルとポートのまとまり |
| 説明 | description | 文字 |  |  |  |  |

## オブジェクトグループの中身

<a id="object_group_entries"></a>内部名 `object_group_entries`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| グループ名 | group | 参照（object_groups.name） | ○ | ○ |  |  |
| 順番 | seq | 数 | ○ | ○ |  | グループの中で書く順。取り込みでは 10 刻みで振る |
| アドレス | address | 文字 |  |  |  | network のグループだけ。192.0.2.10（ホスト）、192.0.2.32/27（ネットワーク）、192.0.2.100-192.0.2.110（範囲） |
| プロトコル | protocol | 文字 |  |  |  | service のグループだけ。tcp、udp、tcp-udp（両方）、icmp、ip、esp など、か番号 |
| 送信元ポート | src_port | 文字 |  |  |  | tcp・udp・tcp-udp だけ。80、1000-2000、>1023、<1024 |
| 宛先ポート | dst_port | 文字 |  |  |  | 送信元ポートと同じ書き方 |
| ICMP の種類 | icmp_type | 文字 |  |  |  | icmp だけ。番号か、メーカーの語（echo など） |
| 中に入れるグループ | nested | 参照（object_groups.name） |  |  |  | 同じ種類のグループを、この行に入れる（1 行に 1 つ） |

## DHCP のオプション

<a id="dhcp_options"></a>内部名 `dhcp_options`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| プール名 | pool | 参照（dhcp_pools.name） | ○ | ○ |  |  |
| オプションの番号 | code | 数（0〜254） | ○ | ○ |  | 例 150（TFTP サーバ）、43（ベンダー固有の情報）、66（TFTP サーバの名前） |
| 値の形 | kind | 選択（ip、hex、ascii） | ○ |  |  | ip = IPv4 アドレスの並び。hex = 16 進の文字（0102ab の形）。ascii = 文字 |
| 値 | value | 文字 | ○ |  |  | ip はカンマで並べる（192.0.2.150,192.0.2.151）。hex は区切りの点を入れずに書く |

## ログの対象ごとの重要度

<a id="log_subsystems"></a>内部名 `log_subsystems`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 対象 | subsystem | 文字 | ○ | ○ |  | 機器の中の機能の名前（メーカーの語）。全部は、機器のシートの「ログに残す重要度」に書く |
| 重要度 | severity | 選択（emergencies、alerts、critical、errors、warnings、notifications、informational、debugging） | ○ |  |  |  |

## AAA の方式

<a id="aaa_methods"></a>内部名 `aaa_methods`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 種類 | kind | 選択（authentication、authorization、accounting） | ○ | ○ |  | authentication = 認証（だれか確かめる）、authorization = 許可（何をしてよいか）、accounting = 記録 |
| 対象 | service | 選択（login、enable、ppp、dot1x、exec、commands、network、system、connection） | ○ | ○ |  | login = ログイン、enable = 特権モード、ppp = PPP の相手、dot1x = 802.1X、exec = ログインした後のシェル、commands = 打ったコマンド、network = ネットワークの利用、system = 機器の出来事、connection = 機器から外へのつなぎ |
| 権限の段 | level | 数（0〜15） |  | ○ |  | 対象 commands の行だけ。その段のコマンドに当てる |
| リスト名 | list | 文字 | ○ | ○ |  | default か、名前。名前のリストは、遠隔ログイン・コンソールの「AAA のリスト」から指す |
| 方式 | methods | 文字。複数可 |  |  |  | 試す順に並べる。local（機器のユーザ）・local_case（大文字小文字を区別する local）・enable（特権パスワード）・line（回線パスワード）・none（確かめない）・if_authenticated（認証済みなら許す）・tacacs（全部の TACACS+ サーバ）・radius（全部の RADIUS サーバ）・group:<名前>（AAA のサーバグループ） |
| 記録の時 | record | 選択（start_stop、stop_only、none） |  |  |  | 種類 accounting の行だけ。start_stop = 始めと終わり、stop_only = 終わりだけ、none = 記録しない |
| 全部のグループへ送る | broadcast | 有効・無効 |  |  |  | 種類 accounting の行だけ。記録を、並べたグループのどれにも送る |

## AAA のサーバ

<a id="aaa_servers"></a>内部名 `aaa_servers`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 方式 | protocol | 選択（tacacs、radius） | ○ | ○ |  | tacacs = TACACS+ |
| 名前 | name | 文字 | ○ | ○ |  | サーバの名前。名前を付けない書き方のサーバは、アドレスをそのまま書く |
| アドレス | address | IPv4 か IPv6 のアドレス | ○ |  |  |  |
| 共有鍵 | key | 秘密の値 |  |  |  | 画面とレポートでは伏せます |
| 応答を待つ時間（秒） | timeout | 数（1〜1000） |  |  |  |  |
| ポート（TACACS+） | port | 数（1〜65535） |  |  |  |  |
| 認証のポート（RADIUS） | auth_port | 数（0〜65535） |  |  |  | 0 = このサーバに認証を頼まない |
| 記録のポート（RADIUS） | acct_port | 数（0〜65535） |  |  |  | 0 = このサーバに記録を送らない |
| 送り直す回数（RADIUS） | retransmit | 数（0〜100） |  |  |  |  |
| 1 本の接続を使い続ける（TACACS+） | single_connection | 有効・無効 |  |  |  |  |
| グループの中だけのサーバ | group_only | 有効・無効 |  |  |  | サーバグループの中だけで決めたサーバ。グループの「サーバ」にアドレスを並べる |

## AAA のサーバグループ

<a id="aaa_server_groups"></a>内部名 `aaa_server_groups`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 方式 | protocol | 選択（tacacs、radius） | ○ | ○ |  |  |
| グループ名 | name | 文字 | ○ | ○ |  | AAA の方式の group:<名前> から指す |
| サーバ | servers | 文字。複数可 |  |  |  | 試す順に、AAA のサーバの「名前」を並べる |
| 送信元 IF | source_if | IF 名 |  |  |  |  |
| VRF | vrf | 参照（vrfs.name） |  |  |  |  |
| サーバへ送るユーザ名 | user_name_format | 選択（as_entered、without_domain、with_domain） |  |  |  | RADIUS だけ。as_entered = 入力したとおり。without_domain = 「@ドメイン」を外す。with_domain = 「@ドメイン」を付ける。空 = 機器の既定 |

## OSPF 外部経路の集約

<a id="ospf_summaries"></a>内部名 `ospf_summaries`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| プロセス番号 | process_id | 数 | ○ | ○ |  |  |
| 集約する範囲 | prefix | IPv4 ネットワーク | ○ | ○ |  | 再配布した外部経路（自分が入れた経路）のうち、この範囲のものを 1 つにまとめて広告する |
| 広告する | advertise | 有効・無効 |  |  |  | 無効 = 範囲の経路を広告しない（隠す）。空 = 広告する |
| タグ | tag | 数（0〜） |  |  |  | 集約した経路に付ける印 |

## BFD のひな形

<a id="bfd_templates"></a>内部名 `bfd_templates`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  | IF の BFD の設定（BFD のインタフェースの表）から、この名前で指す |
| 直結でない相手 | multihop | 有効・無効 |  |  |  | 有効 = 直結でない相手（マルチホップ）用。空 = 直結の相手（シングルホップ）用 |
| 送る間隔（ミリ秒） | min_tx | 数（1〜9999） |  |  |  |  |
| 受ける間隔（ミリ秒） | min_rx | 数（1〜9999） |  |  |  |  |
| 断とみなす回数 | multiplier | 数（3〜50） |  |  |  | この回数だけ続けて届かなければ断 |

## キーチェーン

<a id="key_chains"></a>内部名 `key_chains`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  | OSPF・冗長化などの認証から、この名前で指す |
| 鍵番号 | key_id | 数（0〜2147483647） | ○ | ○ |  |  |
| 鍵 | key_string | 秘密の値 |  |  |  | 画面とレポートでは伏せます |
| 受け付ける期間 | accept_lifetime | 文字 |  |  |  | 「始め 終わり」。時刻は 00:00:00 Jan 1 2026 の形、終わりは時刻か infinite か「duration 秒」。空 = いつでも |
| 送る期間 | send_lifetime | 文字 |  |  |  | 受け付ける期間と同じ形。空 = いつでも |
| 認証の方式 | algorithm | 選択（hmac_sha_1、hmac_sha_256、aes_128_cmac） |  |  |  | 空 = 使う側（OSPF など）が決める |

## BFD のインタフェース

<a id="bfd_interfaces"></a>内部名 `bfd_interfaces`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| IF 名 | if_name | IF 名 | ○ | ○ |  |  |
| 送る間隔（ミリ秒） | interval | 数（1〜9999） |  |  |  | 3 つの数は組で書く。ひな形とどちらか 1 つ |
| 受ける間隔（ミリ秒） | min_rx | 数（1〜9999） |  |  |  |  |
| 断とみなす回数 | multiplier | 数（3〜50） |  |  |  |  |
| ひな形 | template | 参照（bfd_templates.name） |  |  |  |  |
| エコーで確かめる | echo | 有効・無効 |  |  |  | 無効 = エコーを使わない。空 = 機器の既定（Cisco は使う） |

## ブリッジグループ

<a id="bridge_groups"></a>内部名 `bridge_groups`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| ブリッジグループ | group | 数（1〜65535） | ○ | ○ |  | グループに入れる IF は、インタフェースの表の「ブリッジグループ」に書く。この表は、グループごとの設定があるときだけ |
| スパニングツリーの種類 | protocol | 選択（ieee、dec、vlan-bridge、ibm） |  |  |  | ブリッジグループで動かすスパニングツリー |
| 優先度 | priority | 数（0〜65535） |  |  |  |  |
| MAC アドレスを忘れるまでの時間（秒） | aging_time | 数（10〜1000000） |  |  |  |  |
| 覚える MAC の数 | table_size | 数（0〜65535）。ほかに unlimited |  |  |  | unlimited = 上限なし |
| IPv4 をブリッジする | bridge_ip | 有効・無効 |  |  |  | 無効 = このグループでは IPv4 をブリッジしない。空 = 機器の既定（する） |
| IPv6 をブリッジする | bridge_ipv6 | 有効・無効 |  |  |  |  |
| PPPoE だけをブリッジする | bridge_only_pppoe | 有効・無効 |  |  |  |  |

## BGP 集約経路

<a id="bgp_aggregates"></a>内部名 `bgp_aggregates`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| VRF | vrf | 参照（vrfs.name） |  | ○ |  | 空 = VRF なし（全体の経路表） |
| 集約した経路 | prefix | IPv4 ネットワーク | ○ | ○ |  | 中に入る経路が BGP の表に 1 つでもあれば、この経路を広告する |
| 細かい経路を広告しない | summary_only | 有効・無効 |  |  |  | 有効 = 集約した経路だけを広告する |
| 元の経路の AS を残す | as_set | 有効・無効 |  |  |  | 有効 = 集約した経路に、元の経路が通ってきた AS の集まりを付ける |
| 広告しない細かい経路 | suppress_map | 文字 |  |  |  | この方針に合う細かい経路を広告しない。Cisco だけ |
| 集約に使う経路 | advertise_map | 文字 |  |  |  | 集約経路の属性を、この方針に合う経路だけから作る。Cisco だけ |
| 集約経路に付ける値 | attribute_map | 文字 |  |  |  | 集約経路に値を付ける経路制御の方針。Cisco だけ |

## OSPF バーチャルリンク

<a id="ospf_virtual_links"></a>内部名 `ospf_virtual_links`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| プロセス番号 | process_id | 数 | ○ | ○ |  |  |
| 通るエリア | area | 文字 | ○ | ○ |  | バックボーンにじかにつながらないエリアを、このエリアを通してつなぐ |
| 相手のルータ ID | router_id | IPv4 アドレス | ○ | ○ |  |  |
| Hello 間隔（秒） | hello | 数 |  |  |  |  |
| Dead 間隔（秒） | dead | 数 |  |  |  |  |

## OSPFv3 再配布の指定

<a id="ospfv3_redistribute"></a>内部名 `ospfv3_redistribute`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| プロセス番号 | process_id | 数 | ○ | ○ |  |  |
| 再配布の元 | source | 選択（connected、static、bgp、rip） | ○ | ○ |  | OSPFv3 の表の「再配布する経路」に入っている種類。行がない種類は、指定なしで再配布する |
| メトリック | metric | 数 |  |  |  |  |
| メトリックの種類 | metric_type | 選択（1、2） |  |  |  |  |
| タグ | tag | 数 |  |  |  |  |
| 経路制御の条件 | filter | 文字 |  |  |  | 経路制御の方針の表の名前。方針を追加コンフィグに書くときは、その名前 |

## BGP IPv6 再配布の指定

<a id="bgp_ipv6_redistribute"></a>内部名 `bgp_ipv6_redistribute`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 再配布の元 | source | 選択（connected、static、ospf） | ○ | ○ |  | BGP の表の「IPv6 の再配布」に入っている種類。行がない種類は、指定なしで再配布する |
| メトリック | metric | 数 |  |  |  |  |
| 経路制御の条件 | filter | 文字 |  |  |  | 経路制御の方針の表の名前。方針を追加コンフィグに書くときは、その名前 |

## RIP

<a id="rip_processes"></a>内部名 `rip_processes`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 種類 | family | 選択（ipv4、ipv6） | ○ | ○ |  | ipv4 = RIP、ipv6 = RIPng |
| 版 | version | 選択（1、2） |  |  |  | RIP（ipv4）だけ。IF ごとの「送る版」「受ける版」が空の IF に効く |
| クラスの境目で集約する | auto_summary | 有効・無効 |  |  |  | RIP（ipv4）だけ。何も書かないときの動きがメーカーで逆（Cisco は集約する、NEC IX はしない） |
| 既定を「送らない」にする | passive_default | 有効・無効 |  |  |  | IF の「送る」が空の IF では送らない（Cisco の passive-interface default） |
| デフォルト経路を広告する | default_originate | 有効・無効 |  |  |  |  |
| 広告するデフォルト経路のメトリック | default_originate_metric | 数（1〜15） |  |  |  |  |
| デフォルト経路の広告の条件 | default_originate_filter | 文字 |  |  |  | 経路制御の方針の名前（Cisco） |
| 再配布のメトリックの既定 | default_metric | 数（1〜16） |  |  |  |  |
| 優先度（distance） | distance | 数（10〜255） |  |  |  |  |
| 更新を送る間隔（秒） | timer_update | 数（1〜） |  |  |  |  |
| 経路を無効とみなすまで（秒） | timer_invalid | 数（1〜） |  |  |  | 最後の更新から数える |
| より良い経路を受け付けない時間（秒） | timer_holddown | 数（0〜） |  |  |  | Cisco だけ |
| 経路を消すまで（秒） | timer_flush | 数（1〜） |  |  |  | 最後の更新から数える（無効とみなすまで ＋ 無効になってから消すまで） |
| 受信フィルタ | prefix_list_in | 文字 |  |  |  | 受け取る経路を絞るプレフィックスリストの名前（ipv6 の行は IPv6 プレフィックスリスト） |
| 送信フィルタ | prefix_list_out | 文字 |  |  |  |  |

## RIP インタフェース

<a id="rip_interfaces"></a>内部名 `rip_interfaces`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 種類 | family | 選択（ipv4、ipv6） | ○ | ○ |  | ipv4 = RIP、ipv6 = RIPng |
| IF 名 | if_name | IF 名 | ○ | ○ |  | 行があれば、その IF で RIP が動く |
| 送る | send | 有効・無効 |  |  |  | 無効 = 経路を送らない（受けるだけ）。空 = 送る |
| 受ける | receive | 有効・無効 |  |  |  | 無効 = 経路を受けない。空 = 受ける |
| 送る版 | send_version | 選択（1、2）。複数可 |  |  |  | RIP（ipv4）だけ。空 = プロセスの「版」 |
| 受ける版 | receive_version | 選択（1、2）。複数可 |  |  |  |  |
| 版 2 をブロードキャストで送る | v2_broadcast | 有効・無効 |  |  |  |  |
| 認証 | auth_mode | 選択（text、md5） |  |  |  | RIP（ipv4）の版 2 だけ。NEC IX は text だけ |
| 認証の鍵 | auth_key | 秘密の値 |  |  |  | 画面とレポートでは伏せます |
| 認証の鍵番号 | auth_key_id | 数（0〜） |  |  |  | md5 のとき。空 = 1 |
| メトリックに足す値 | metric_offset | 数（1〜16） |  |  |  |  |
| スプリットホライズン | split_horizon | 選択（split_horizon、poisoned_reverse、none） |  |  |  | split_horizon = 受けた IF へは送らない、poisoned_reverse = 受けた IF へは届かない経路として送る、none = 何もしない |
| 集約して送る経路 | summary | IPv4 か IPv6 のネットワーク。複数可 |  |  |  |  |
| この IF でデフォルト経路を広告する | default_originate | 有効・無効 |  |  |  |  |
| 広告するデフォルト経路のメトリック | default_originate_metric | 数（1〜15） |  |  |  |  |
| 受信フィルタ | prefix_list_in | 文字 |  |  |  |  |
| 送信フィルタ | prefix_list_out | 文字 |  |  |  |  |

## RIP 再配布

<a id="rip_redistribute"></a>内部名 `rip_redistribute`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 種類 | family | 選択（ipv4、ipv6） | ○ | ○ |  | ipv4 = RIP、ipv6 = RIPng |
| 再配布する経路 | source | 選択（connected、static、ospf、bgp） | ○ | ○ |  | ipv6 の行の ospf は OSPFv3 |
| OSPF のプロセス番号 | process_id | 数 |  |  |  | 再配布する経路が ospf のとき。空なら、機器に 1 つだけあるプロセス |
| メトリック | metric | 数（1〜16） |  |  |  |  |
| タグ | tag | 数（0〜65535） |  |  |  | NEC IX だけ |
| 経路制御の条件 | filter | 文字 |  |  |  | 経路制御の方針の名前 |

## 冗長化（IPv6 の VRRP）

<a id="ipv6_fhrp"></a>内部名 `ipv6_fhrp`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| IF 名 | if_name | IF 名 | ○ | ○ |  |  |
| グループ番号 | group | 数（1〜255） | ○ | ○ |  | IPv6 の VRRP は版 3（VRRPv3）。NEC IX は、IPv4 の VRRP と同じ番号を機器の中で使えない |
| 仮想リンクローカルアドレス | link_local | IPv6 アドレス | ○ |  |  | 例 fe80::1。同じグループの機器で同じ値にする |
| 仮想グローバルアドレス | addresses | IPv6 アドレス。複数可 |  |  |  | 長さを付けずに書く（例 2001:db8:0:1::1） |
| 優先度 | priority | 数（1〜254） |  |  | ○ |  |
| 切り戻し | preempt | 有効・無効 |  |  | ○ |  |
| 切り戻し待ち（秒） | preempt_delay | 数 |  |  |  |  |
| 広告間隔（ミリ秒） | advert_interval | 数（10〜40000） |  |  | ○ | IPv4 の冗長化（秒）と単位が違う。例 1000 = 1 秒 |
| 回線監視 | track | 参照（tracks.id） |  |  |  |  |
| 監視断のときの減点 | track_decrement | 数（1〜255） |  |  |  |  |

## EIGRP

<a id="eigrp_processes"></a>内部名 `eigrp_processes`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 種類 | family | 選択（ipv4、ipv6） | ○ | ○ |  | ipv4 = EIGRP、ipv6 = EIGRP for IPv6 |
| VRF | vrf | 参照（vrfs.name） |  | ○ |  | 空 = VRF に入れない（全体の経路表） |
| AS 番号 | as_number | 数（1〜65535） | ○ |  |  | EIGRP の AS 番号。隣のルータと同じ番号にする |
| 名前付きの書き方の名前 | name | 文字 |  |  |  | 空 = クラシックの書き方（Cisco の router eigrp <AS 番号>）。名前を書くと、名前付きの書き方（router eigrp <名前> の下の address-family）で書く。同じ名前の行は 1 つの router eigrp の下にまとめる |
| ルータ ID | router_id | IPv4 アドレス |  |  |  |  |
| 動かす | enabled | 有効・無効 |  |  |  | 無効 = 設定を残したまま止める（shutdown）。空 = 動かす |
| クラスの境目で集約する | auto_summary | 有効・無効 |  |  |  | ipv4 だけ。空 = 機器の既定（Cisco の IOS 15.0(1)M からは集約しない） |
| 既定を受動にする | passive_default | 有効・無効 |  |  |  | IF の「受動」が空の IF では、隣接を作らない（Cisco の passive-interface default） |
| スタブ（広告する経路） | stub | 選択（connected、static、summary、redistributed、receive_only）。複数可 |  |  |  | 値があれば、スタブのルータとして動く。広告する経路の種類を並べる。receive_only = 何も広告しない（ほかの値と並べない） |
| 再配布のメトリックの既定（帯域 kbps） | default_metric_bandwidth | 数（1〜4294967295） |  |  |  | 再配布の行にメトリックが無いときに使う値。帯域・遅延・信頼性・負荷・MTU の 5 つを組で書く |
| 再配布のメトリックの既定（遅延 10 マイクロ秒） | default_metric_delay | 数（1〜4294967295） |  |  |  |  |
| 再配布のメトリックの既定（信頼性） | default_metric_reliability | 数（0〜255） |  |  |  | 255 = 100% |
| 再配布のメトリックの既定（負荷） | default_metric_load | 数（1〜255） |  |  |  | 255 = 100% |
| 再配布のメトリックの既定（MTU） | default_metric_mtu | 数（1〜65535） |  |  |  |  |
| 優先度（内部経路） | distance_internal | 数（1〜255） |  |  |  | 空 = 機器の既定（Cisco は 90）。外部経路の優先度と組で書く |
| 優先度（外部経路） | distance_external | 数（1〜255） |  |  |  | 空 = 機器の既定（Cisco は 170） |
| 不等コストの負荷分散（倍率） | variance | 数（1〜128） |  |  |  | 最良の経路のメトリックの何倍までの経路にも振り分けるか。空 = 機器の既定（1 = 等コストだけ） |
| 負荷分散する経路の数 | maximum_paths | 数（1〜32） |  |  |  | 空 = 機器の既定 |
| 応答を待つ時間（分） | active_time | 数（1〜65535）。ほかに disabled |  |  |  | 問い合わせの返事を待つ時間（この時間を過ぎると、隣接を切る）。disabled = 待ち続ける。空 = 機器の既定 |
| 隣接の変化の記録 | log_neighbor_changes | 有効・無効 |  |  |  | 空 = 機器の既定（Cisco は記録する） |
| 受信フィルタ（プレフィックスリスト） | filter_in_prefix_list | 文字 |  |  |  | 受け取る経路を絞るプレフィックスリストの名前（ipv6 の行は IPv6 プレフィックスリスト） |
| 送信フィルタ（プレフィックスリスト） | filter_out_prefix_list | 文字 |  |  |  |  |
| 受信フィルタ（ACL） | filter_in_acl | 文字 |  |  |  | ipv4 だけ。標準 ACL の名前か番号 |
| 送信フィルタ（ACL） | filter_out_acl | 文字 |  |  |  | ipv4 だけ |
| 受信フィルタ（経路制御の方針） | filter_in_policy | 文字 |  |  |  | ipv4 だけ。経路制御の方針の名前 |
| メトリックの重み（K 値） | metric_weights | 数。複数可 |  |  |  | K1〜K5 を順に 5 つ（名前付きの書き方は K6 まで 6 つも可）。隣どうしで同じにする。空 = 機器の既定（1 0 1 0 0） |
| 経路のホップ数の上限 | max_hops | 数（1〜255） |  |  |  | これより遠い経路は届かないものとして広告する。空 = 機器の既定（100） |
| 経路表に入れるときのメトリックの割る数 | rib_scale | 数（1〜255） |  |  |  | 名前付きの書き方だけ。空 = 機器の既定（128） |
| 隣接の警告を記録する間隔（秒） | log_neighbor_warnings | 数（1〜65535） |  |  |  | 同じ警告を繰り返し記録する間隔。空 = 機器の既定（10） |
| 出来事の記録の行数 | event_log_size | 数（0〜4294967295） |  |  |  | 空 = 機器の既定（500） |
| 受信フィルタ（広告したルータのプレフィックスリスト） | filter_in_gateway | 文字 |  |  |  | 経路を広告したルータのアドレスを見るプレフィックスリスト。ipv4 だけ |
| 止めずに再起動する（NSF） | nsf | 有効・無効 |  |  |  | Cisco だけ |

## EIGRP インタフェース

<a id="eigrp_interfaces"></a>内部名 `eigrp_interfaces`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 種類 | family | 選択（ipv4、ipv6） | ○ | ○ |  | ipv4 = EIGRP、ipv6 = EIGRP for IPv6 |
| IF 名 | if_name | IF 名 | ○ | ○ |  | 行があれば、その IF で EIGRP が動く。どの EIGRP の行に入るかは、IF の VRF で決まる |
| 受動 | passive | 有効・無効 |  |  |  | 有効 = 経路は広告するが、隣接を作らない。空 = EIGRP の行の「既定を受動にする」に従う |
| Hello の間隔（秒） | hello | 数（1〜65535） |  |  |  | 空 = 機器の既定（Cisco は 5 秒。遅い NBMA は 60 秒） |
| ホールドタイム（秒） | hold | 数（1〜65535） |  |  |  | 相手が切れたとみなすまで。空 = 機器の既定（Cisco は 15 秒。遅い NBMA は 180 秒） |
| 認証 | auth_mode | 選択（md5） |  |  |  |  |
| 認証の鍵 | auth_key | 秘密の値 |  |  |  | 画面とレポートでは伏せます |
| 認証の鍵番号 | auth_key_id | 数（0〜2147483647） |  |  |  | 空 = 1 |
| 集約して送る経路 | summary | IPv4 か IPv6 のネットワーク。複数可 |  |  |  |  |
| スプリットホライズン | split_horizon | 有効・無効 |  |  |  | 無効 = 受けた IF へも経路を送り返す（ハブ・アンド・スポーク）。空 = 機器の既定（有効） |
| 自分をネクストホップにする | next_hop_self | 有効・無効 |  |  |  | 無効 = 受けた経路のネクストホップを変えずに広告する（DMVPN のスポーク間の直接の通信）。空 = 機器の既定（有効） |
| EIGRP が使う帯域の上限（%） | bandwidth_percent | 数（1〜999999） |  |  |  | IF の帯域のうち、EIGRP の通信に使ってよい割合。空 = 機器の既定（50%） |
| 受信フィルタ（プレフィックスリスト） | filter_in_prefix_list | 文字 |  |  |  | この IF で受け取る経路だけに当てる |
| 送信フィルタ（プレフィックスリスト） | filter_out_prefix_list | 文字 |  |  |  |  |
| 受信フィルタ（ACL） | filter_in_acl | 文字 |  |  |  | ipv4 だけ |
| 送信フィルタ（ACL） | filter_out_acl | 文字 |  |  |  | ipv4 だけ |
| 決まった相手だけと話す（静的ネイバー） | neighbors | IPv4 アドレス。複数可 |  |  |  | 書くと、この IF ではマルチキャストの Hello を止め、並べたアドレスの相手とだけ隣接する。ipv4 だけ |

## EIGRP 再配布

<a id="eigrp_redistribute"></a>内部名 `eigrp_redistribute`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 種類 | family | 選択（ipv4、ipv6） | ○ | ○ |  | ipv4 = EIGRP、ipv6 = EIGRP for IPv6 |
| VRF | vrf | 参照（vrfs.name） |  | ○ |  | 再配布を受ける EIGRP の VRF。空 = 全体の経路表 |
| 再配布する経路 | source | 選択（connected、static、ospf、bgp、rip、eigrp） | ○ | ○ |  | ipv6 の行の ospf は OSPFv3 |
| 元のプロセス番号 | process_id | 数 |  |  |  | ospf = OSPF のプロセス番号（空なら、機器に 1 つだけあるプロセス）。eigrp = 元の EIGRP の AS 番号（要る）。bgp の AS 番号は BGP の表から取る |
| メトリック（帯域 kbps） | metric_bandwidth | 数（1〜4294967295） |  |  |  | 帯域・遅延・信頼性・負荷・MTU の 5 つを組で書く。空 = EIGRP の行の「再配布のメトリックの既定」 |
| メトリック（遅延 10 マイクロ秒） | metric_delay | 数（1〜4294967295） |  |  |  |  |
| メトリック（信頼性） | metric_reliability | 数（0〜255） |  |  |  |  |
| メトリック（負荷） | metric_load | 数（1〜255） |  |  |  |  |
| メトリック（MTU） | metric_mtu | 数（1〜65535） |  |  |  |  |
| 経路制御の条件 | filter | 文字 |  |  |  | 経路制御の方針の名前 |
| 送るときの絞り込み（ACL） | filter_out_acl | 文字 |  |  |  | この元から再配布した経路のうち、EIGRP で送るものを選ぶ標準 ACL。ipv4 の connected・static・rip の行だけ |

## IP サービスの全体設定

<a id="ip_services"></a>内部名 `ip_services`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| DHCP のサーバと中継を使う | dhcp_service | 有効・無効 |  |  |  | 無効 = DHCP のサーバと中継を、機器全体で止める。空 = 機器の既定（使う） |
| DHCP のアドレスの衝突を記録する | dhcp_conflict_logging | 有効・無効 |  |  |  | 空 = 機器の既定（記録する） |
| 配る前に確かめる ping の数 | dhcp_ping_packets | 数（0〜10） |  |  |  | 0 = 確かめない。空 = 機器の既定（2） |
| 確かめる ping の待ち（ミリ秒） | dhcp_ping_timeout | 数（1〜） |  |  |  | 空 = 機器の既定（500） |
| DHCP の貸し出しの控えの置き場所 | dhcp_databases | 文字。複数可 |  |  |  | 覚えた貸し出しを書き出す先（flash:dhcp.db、tftp://192.0.2.69/dhcp.db など） |
| DHCP の中継で option 82 を付ける | dhcp_relay_option82 | 有効・無効 |  |  |  |  |
| DHCP の中継で option 82 を全部の IF で信じる | dhcp_relay_trust_all | 有効・無効 |  |  |  |  |
| NAT の変換を消すまで（ポートを使わない変換） | nat_timeout | 文字 |  |  |  | 秒か never（消さない）。空 = 機器の既定 |
| NAT の変換を消すまで（TCP） | nat_tcp_timeout | 文字 |  |  |  | 秒か never（消さない）。空 = 機器の既定 |
| NAT の変換を消すまで（UDP） | nat_udp_timeout | 文字 |  |  |  | 秒か never（消さない）。空 = 機器の既定 |
| NAT の変換を消すまで（DNS） | nat_dns_timeout | 文字 |  |  |  | 秒か never（消さない）。空 = 機器の既定 |
| NAT の変換を消すまで（ICMP） | nat_icmp_timeout | 文字 |  |  |  | 秒か never（消さない）。空 = 機器の既定 |
| NAT の変換を消すまで（TCP の SYN だけ） | nat_syn_timeout | 文字 |  |  |  | 秒か never（消さない）。空 = 機器の既定 |
| NAT の変換を消すまで（TCP の FIN・RST の後） | nat_finrst_timeout | 文字 |  |  |  | 秒か never（消さない）。空 = 機器の既定 |
| NAT の変換を syslog に記録する | nat_log | 有効・無効 |  |  |  |  |
| ACL の記録の間隔（ミリ秒） | acl_log_interval | 数（0〜） |  |  |  | ACL の log の行が記録を出す間隔 |
| ICMP の到達不能を返す間隔（ミリ秒） | icmp_unreachable_interval | 数（1〜） |  |  |  | 到達不能を 1 つ返したら、この時間は返さない。空 = 機器の既定（500） |
| ICMP の到達不能を返す間隔（分割禁止の通信。ミリ秒） | icmp_unreachable_df_interval | 数（1〜） |  |  |  | 分割禁止（DF）で大きすぎた通信への返事。上の値とは別に数える |
| 機器あての通信の QoS ポリシー（受信） | copp_input | 文字 |  |  |  | 機器そのものあての通信に当てる QoS のポリシー名（CoPP） |
| 機器からの通信の QoS ポリシー（送信） | copp_output | 文字 |  |  |  |  |

## フローの記録の形

<a id="flow_records"></a>内部名 `flow_records`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  |  |
| 説明 | description | 文字 |  |  |  |  |
| フローを分ける項目 | matches | 文字。複数可 |  |  |  | この項目が同じ通信を 1 つのフローにする。機器の語を _ でつなぐ（ipv4_source_address、transport_destination-port） |
| 集める項目 | collects | 文字。複数可 |  |  |  | フローごとに数える・控える項目。書き方は上と同じ（counter_bytes_long） |

## フローの送り先

<a id="flow_exporters"></a>内部名 `flow_exporters`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  |  |
| 説明 | description | 文字 |  |  |  |  |
| 送り先（コレクタ） | destination | IPv4 アドレス |  |  |  |  |
| 送り先の VRF | vrf | 参照（vrfs.name） |  |  |  |  |
| 送信元 IF | source_if | IF 名 |  |  |  |  |
| 送り先の UDP ポート | port | 数（1〜65535） |  |  |  |  |
| 形式 | version | 選択（netflow-v5、netflow-v9、ipfix） |  |  |  | 空 = 機器の既定（NetFlow v9） |
| テンプレートを送り直す間隔（秒） | template_timeout | 数（1〜86400） |  |  |  |  |
| 送る通信の DSCP | dscp | 数（0〜63） |  |  |  |  |

## フローの監視

<a id="flow_monitors"></a>内部名 `flow_monitors`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  |  |
| 説明 | description | 文字 |  |  |  |  |
| 記録の形 | record | 参照（flow_records.name）。ほかに netflow* |  |  |  | シート「フローの記録の形」の名前か、機器が用意した形（netflow ipv4 original-input など） |
| 送り先 | exporters | 参照（flow_exporters.name）。複数可 |  |  |  |  |
| 続くフローを送る間隔（秒） | active_timeout | 数（1〜） |  |  |  | 空 = 機器の既定（1800） |
| 止まったフローを送るまで（秒） | inactive_timeout | 数（1〜） |  |  |  | 空 = 機器の既定（15） |
| 覚えるフローの数 | cache_entries | 数（1〜） |  |  |  |  |
| 受信を見る IF | if_input | IF 名。複数可 |  |  |  | この監視を受信の向きに当てる IF |
| 送信を見る IF | if_output | IF 名。複数可 |  |  |  |  |

## 固定の MAC アドレス

<a id="mac_static"></a>内部名 `mac_static`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| MAC アドレス | mac | 文字 | ○ | ○ |  | 0000.5e00.5301 の形 |
| VLAN | vlan | 数（1〜4094） | ○ | ○ |  |  |
| 出すポート | if_name | IF 名 |  |  |  | この MAC あてのフレームを出すポート |
| 捨てる | drop | 有効・無効 |  |  |  | 有効 = この MAC の通信を捨てる（ポートは書かない） |

## ファイアウォールのゾーン

<a id="fw_zones"></a>内部名 `fw_zones`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| ゾーン名 | name | 文字 | ○ | ○ |  | default = どのゾーンにも入れていない IF のゾーン。self（機器自身）は初めからあるので、行を作らない |
| 説明 | description | 文字 |  |  |  |  |
| 属する IF | interfaces | IF 名。複数可 |  |  |  | このゾーンに入れる IF。1 つの IF は 1 つのゾーンだけ（V-345） |

## ゾーンの組

<a id="fw_zone_pairs"></a>内部名 `fw_zone_pairs`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 組の名前 | name | 文字 | ○ | ○ |  |  |
| 送信元のゾーン | source | 参照（fw_zones.name）。ほかに self | ○ |  |  | 通信を始める側のゾーン。self = 機器自身 |
| 宛先のゾーン | destination | 参照（fw_zones.name）。ほかに self | ○ |  |  | 通信の行き先のゾーン。self = 機器自身 |
| 説明 | description | 文字 |  |  |  |  |
| ポリシー名 | policy | 参照（fw_policies.policy） |  |  |  | この向きの通信に当てるファイアウォールのポリシー。空 = 何も通さない（V-343） |

## ファイアウォールの見分け方

<a id="fw_classes"></a>内部名 `fw_classes`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| クラス名 | name | 文字 | ○ | ○ |  |  |
| 合わせ方 | match | 選択（any、all） | ○ |  |  | any = どれかの条件に合えば、all = すべての条件に合えば |
| アプリケーション | app | 文字 |  |  |  | 空 = 通信の種類とアドレスで見分けるクラス（L3/L4）。http・smtp・imap・pop3・sip・h323・aol など = その通信の中身を見るクラス（アプリケーションの検査。条件は「アプリケーションの条件」） |

## ファイアウォールの見分け方の条件

<a id="fw_class_matches"></a>内部名 `fw_class_matches`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| クラス名 | class | 参照（fw_classes.name） | ○ | ○ |  |  |
| 順番 | seq | 数 | ○ | ○ |  | 書いた順に 10 刻みで振る。条件は上から順に見る |
| プロトコル | protocol | 文字 |  |  |  | 条件の列（プロトコル・ACL・ほかのクラス）は 1 行に 1 つだけ（V-344）。機器が見分けるプロトコルの名前（tcp・udp・icmp・http・dns など） |
| ACL | acl | 文字 |  |  |  | ACL の名前か番号（IPv6 の ACL の名前でもよい。V-340） |
| ほかのクラス | class_ref | 参照（fw_classes.name） |  |  |  | ほかのクラスに合う通信 |
| アプリケーションの条件 | app_match | 文字 |  |  |  | アプリケーションのクラスの条件を、機器の書き方の match の後ろの語で（例: request method post、request uri regex RE-SAMPLE、req-resp protocol violation） |

## ファイアウォールのポリシー

<a id="fw_policies"></a>内部名 `fw_policies`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| ポリシー名 | policy | 文字 | ○ | ○ |  |  |
| クラス名 | class | 参照（fw_classes.name）。ほかに default | ○ | ○ |  | ファイアウォールの見分け方のクラス名か、default（どのクラスにも当たらない通信） |
| 順番 | seq | 数 | ○ |  |  | ポリシーの中でクラスを見る順（小さい順）。default は最後 |
| 動作 | action | 選択（inspect、pass、drop、allow、reset） |  |  |  | inspect = 通して戻りの通信も通す（状態を見る）、pass = この向きだけ通す、drop = 捨てる。空 = 動作を書かない（捨てる）。アプリケーションのポリシーでは allow = 通す、reset = TCP の接続を切る |
| 記録する | log | 有効・無効 |  |  |  | pass・drop の通信をログに残す（V-344） |
| 検査の設定 | parameter | 参照（fw_parameters.name） |  |  |  | inspect で使う「ファイアウォールの検査の設定」の名前。空 = 機器の既定（V-344） |
| 絞る速さ（bps） | police_rate | 数（8000〜128000000000） |  |  |  | inspect の通信の上限（V-344） |
| 絞るバースト（バイト） | police_burst | 数（1000〜2000000000） |  |  |  |  |
| アプリケーション | app | 文字 |  |  |  | 空 = ゾーンの組に当てるポリシー（L3/L4）。http・smtp・im など = その通信の中身を見るポリシー（アプリケーションの検査。動作は allow・reset と「記録する」） |
| アプリケーションの検査のポリシー | app_policy | 参照（fw_policies.policy） |  |  |  | inspect のクラスに当てる、アプリケーションのポリシーの名前（V-344） |

## ファイアウォールの検査の設定

<a id="fw_parameters"></a>内部名 `fw_parameters`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 種類 | kind | 選択（map、device、classic） | ○ | ○ |  | map = 名前を付けた設定（ポリシーの inspect が指す）、device = 機器全体の設定、classic = 古い検査（CBAC）の全体の設定 |
| 名前 | name | 文字 |  | ○ |  | map の行は要る（global = 全体に効く設定、default = 既定の設定）。classic の行は VRF の名前（空 = VRF の外の全体）。device の行は空（V-344） |
| 警告を出す | alert | 有効・無効 |  |  |  | 攻撃らしい通信を見つけたときの知らせ |
| 通信の記録を出す | audit_trail | 有効・無効 |  |  |  | 検査した通信の始まりと終わりの記録 |
| 捨てた通信を記録する | log_dropped | 有効・無効 |  |  |  |  |
| DNS の待ち時間（秒） | dns_timeout | 数（1〜） |  |  |  |  |
| ICMP の無通信で消す時間（秒） | icmp_idle | 数（1〜2147483） |  |  |  |  |
| UDP の無通信で消す時間（秒） | udp_idle | 数（1〜2147483） |  |  |  |  |
| TCP の無通信で消す時間（秒） | tcp_idle | 数（1〜2147483） |  |  |  |  |
| TCP の終了を待つ時間（秒） | tcp_finwait | 数（1〜2147483） |  |  |  |  |
| TCP の確立を待つ時間（秒） | tcp_synwait | 数（1〜2147483） |  |  |  |  |
| 確立前の通信の数（消すのをやめる） | max_incomplete_low | 数（1〜） |  |  |  | 確立前の通信がこの数まで減ったら、消すのをやめる。「消し始める」と組で書く |
| 確立前の通信の数（消し始める） | max_incomplete_high | 数（1〜） |  |  |  |  |
| 1 分の新しい通信の数（消すのをやめる） | one_minute_low | 数（1〜） |  |  |  |  |
| 1 分の新しい通信の数（消し始める） | one_minute_high | 数（1〜） |  |  |  |  |
| 1 つの宛先への確立前の TCP の数 | tcp_host_max_incomplete | 数（1〜2147483647） |  |  |  |  |
| 超えた宛先を止める時間（分） | tcp_host_block_time | 数（0〜） |  |  |  | 「1 つの宛先への確立前の TCP の数」と組で書く |
| 通信の数の上限 | sessions_max | 数（1〜2147483647） |  |  |  | map の行だけ |
| TCP のウィンドウスケールを厳しく見ない | tcp_window_scale_loose | 有効・無効 |  |  |  |  |
| ゾーンの組が合わない通信を捨てる | zone_mismatch_drop | 有効・無効 |  |  |  | map・device の行だけ |
| TCP の無通信で消す時間（攻撃のとき・秒） | tcp_idle_ageout | 数（1〜2147483） |  |  |  | 確立前の通信が多いとき（攻撃のとき）に縮める時間。map の行だけ |
| TCP の終了を待つ時間（攻撃のとき・秒） | tcp_finwait_ageout | 数（1〜2147483） |  |  |  |  |
| TCP の確立を待つ時間（攻撃のとき・秒） | tcp_synwait_ageout | 数（1〜2147483） |  |  |  |  |
| UDP の無通信で消す時間（攻撃のとき・秒） | udp_idle_ageout | 数（1〜2147483） |  |  |  |  |
| ICMP の無通信で消す時間（攻撃のとき・秒） | icmp_idle_ageout | 数（1〜2147483） |  |  |  |  |
| 捨てた通信のまとめを記録する | log_summary | 有効・無効 |  |  |  | map の行だけ |
| まとめる通信の数 | log_summary_flows | 数（1〜） |  |  |  | 空 = 機器の既定（16） |
| まとめを記録する間隔（秒） | log_summary_interval | 数（1〜） |  |  |  |  |
| 決めた時間の新しい通信の数（消し始める） | sessions_rate_high | 数（1〜） |  |  |  | 「1 分の新しい通信の数」の時間を決めて書く形。map の行だけ |
| 決めた時間の新しい通信の数（消すのをやめる） | sessions_rate_low | 数（1〜） |  |  |  |  |
| 新しい通信の数を数える時間（秒） | sessions_rate_time | 数（1〜2147483） |  |  |  | 「決めた時間の新しい通信の数」と組で書く |
| 検査していない TCP を捨てる | tcp_block_non_session | 有効・無効 |  |  |  | 古い検査（classic）の行だけ。検査中の通信でない TCP（SYN の無いもの）を捨てる |

## 古い検査の規則（CBAC）

<a id="fw_inspect_rules"></a>内部名 `fw_inspect_rules`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 規則の名前 | name | 文字 | ○ | ○ |  |  |
| プロトコル | protocol | 文字 | ○ | ○ |  | 検査するプロトコルの名前（tcp・udp・icmp・ftp・dns など） |
| 警告を出す | alert | 有効・無効 |  |  |  | 空 = 全体の設定のとおり |
| 通信の記録を出す | audit_trail | 有効・無効 |  |  |  | 空 = 全体の設定のとおり |
| 機器自身の通信も検査する | router_traffic | 有効・無効 |  |  |  | tcp・udp・h323 だけ |
| 無通信で消す時間（秒） | timeout | 数（1〜） |  |  |  |  |
| Java を許す送信元の ACL | java_list | 文字 |  |  |  | http の行だけ。この番号の標準 ACL が許す送信元のほかからの Java アプレットを捨てる |
| 通信の数の上限 | max_sessions | 数（1〜） |  |  |  | この規則で検査する通信の数の上限（規則の 1 つの行に書く） |

## 古い検査の適用（CBAC）

<a id="fw_inspect_bindings"></a>内部名 `fw_inspect_bindings`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| IF 名 | if_name | IF 名 | ○ | ○ |  |  |
| 向き | direction | 選択（in、out） | ○ | ○ |  | in = IF に入る通信で始まるものを検査、out = IF から出る通信で始まるものを検査 |
| 規則の名前 | name | 参照（fw_inspect_rules.name） | ○ |  |  |  |

## ファイアウォールの正規表現

<a id="fw_regex"></a>内部名 `fw_regex`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  | アプリケーションの条件が指す名前（例: request uri regex <名前>） |
| 順番 | seq | 数 | ○ | ○ |  | 書いた順に 10 刻みで振る。どれかの式に合えば合う |
| 正規表現 | pattern | 文字 | ○ |  |  | 機器の書き方のまま（引用符も含めて） |

## PPP の細かい設定

<a id="ppp_options"></a>内部名 `ppp_options`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| IF | if_name | IF 名 | ○ | ○ |  | PPP を使う IF（Dialer、Virtual-Template、シリアル、Multilink など） |
| PPP でつなぐ | encap_ppp | 有効・無効 |  |  |  | PPPoE のシートに行がある IF では書かない（そちらが書く） |
| 相手に求める認証（順） | auth_methods | 選択（chap、pap、ms-chap、eap）。複数可 |  |  |  | PPPoE・L2TP のシートの「認証方式」で書けない並びのときだけ書く（例: pap,chap）。書いた順に試す |
| かかってきたときだけ認証を求める | auth_callin | 有効・無効 |  |  |  |  |
| 認証の方式リスト | auth_list | 文字 |  |  |  | AAA の方式リストの名前（default も可） |
| 相手が認証を断ってもつなぐ | auth_optional | 有効・無効 |  |  |  |  |
| CHAP を断る | chap_refuse | 選択（all、callin） |  |  |  | all = いつも断る、callin = 相手の求めには答えないが、こちらからは求める |
| PAP を断る | pap_refuse | 有効・無効 |  |  |  |  |
| DNS サーバのもらい方 | ipcp_dns | 選択（request、request_accept、accept、reject） |  |  |  | request = 相手に求める、request_accept = 求めて、どのアドレスでも受ける、accept = 言われたアドレスを受ける、reject = 断る |
| WINS サーバのもらい方 | ipcp_wins | 選択（request、request_accept、accept、reject） |  |  |  |  |
| サブネットマスクのもらい方 | ipcp_mask | 選択（request、reject） |  |  |  |  |
| つながったらデフォルト経路を作る | ipcp_default_route | 有効・無効 |  |  |  | PPP がつながっている間だけ、この IF 向きのデフォルト経路を持つ |
| 相手のアドレスの扱い | ipcp_address | 選択（accept、required、unique）。複数可 |  |  |  | accept = どのアドレスでも受ける、required = アドレスが決まらなければ切る、unique = 使用中のアドレスなら切る |
| 相手に合わせて MTU を変える | mtu_adaptive | 選択（on、proxy） |  |  |  | proxy = 手前の機器（LAC）が決めた値に合わせる |
| LCP を始めるまでの待ち（秒） | lcp_delay | 数（0〜255） |  |  |  |  |
| LCP を始めるまでの待ちの端数（ミリ秒） | lcp_delay_ms | 数（0〜999） |  |  |  |  |
| LCP の待ちに足すばらつきの上限（秒） | lcp_delay_random | 数（1〜255） |  |  |  |  |
| LCP の待ちの間の求めを捨てる | lcp_delay_discard | 有効・無効 |  |  |  |  |
| つながったらすぐ LCP に答える | lcp_fast_start | 有効・無効 |  |  |  | 空 = 機器の既定（答える） |
| LCP の応答を先読みする | lcp_predictive | 有効・無効 |  |  |  |  |
| 認証の応答を待つ時間（秒） | timeout_authentication | 数（0〜255） |  |  |  |  |
| PPP の無通信で切る時間（秒） | timeout_idle | 数（1〜） |  |  |  |  |
| ネットワーク層が決まるのを待つ時間（秒） | timeout_ncp | 数（1〜） |  |  |  |  |
| 応答を待って送り直すまでの時間（秒） | timeout_retry | 数（0〜255） |  |  |  |  |
| 無通信の時間を認証サーバに決めさせる | timeout_aaa | 選択（on、inbound） |  |  |  | inbound = 入ってくる通信だけで数える |
| 認証のやり直しを許す回数 | max_bad_auth | 数（0〜） |  |  |  |  |
| 設定の求めを送る回数 | max_configure | 数（1〜255） |  |  |  |  |
| 設定の断りを送る回数 | max_failure | 数（1〜255） |  |  |  |  |
| 切断の求めを送る回数 | max_terminate | 数（1〜255） |  |  |  |  |
| 回線を束ねる（Multilink PPP） | multilink | 有効・無効 |  |  |  |  |
| 束の番号 | multilink_group | 数（1〜） |  |  |  | この IF が入る束（Multilink の IF の番号） |
| 束の回線の最小数 | multilink_links_min | 数（0〜255） |  |  |  |  |
| 束の回線の最大数 | multilink_links_max | 数（1〜255） |  |  |  |  |
| 束の分割の遅れの上限（ミリ秒） | multilink_fragment_delay | 数（0〜1000） |  |  |  |  |
| 束で小さいパケットを割り込ませる | multilink_interleave | 有効・無効 |  |  |  |  |
| 束で名乗る値 | multilink_endpoint | 文字 |  |  |  | hostname、none、ip <アドレス>、mac <IF>、phone <番号>、string <文字> |
| 束で受け取れる大きさ（バイト） | multilink_mrru_local | 数（128〜16384） |  |  |  |  |
| 束で相手に求める大きさの下限（バイト） | multilink_mrru_remote | 数（128〜16384） |  |  |  |  |
| 束に回線を足すのを待つ時間（秒） | timeout_multilink_link_add | 数（1〜65535） |  |  |  |  |
| 束から回線を外すまでの時間（秒） | timeout_multilink_link_remove | 数（1〜65535） |  |  |  |  |
| つなぎっぱなしにする | persistent | 有効・無効 |  |  |  | 通信が無くても回線をつないだままにする |
| つなぎ直すまでの待ち（秒） | persistent_delay | 数（1〜） |  |  |  | 次の 3 つは、書けるのは 1 つだけ |
| 起動のあと、つなぐまでの待ち（秒） | persistent_initial_delay | 数（1〜） |  |  |  |  |
| つなぎ直しの回数の上限 | persistent_max_attempts | 数（1〜） |  |  |  |  |
| かける番号 | dial_string | 文字 |  |  |  | 電話番号か、モデムに渡す文字 |
| かける番号のクラス | dial_string_class | 文字 |  |  |  |  |
| 回線の中で発信の合図を送る | in_band | 有効・無効 |  |  |  |  |
| 回線の見張りの番号 | watch_group | 数（1〜255） |  |  |  | 「回線の見張り」のシートの番号。その経路が消えたら、この IF でつなぐ |
| 無通信で切る時間（秒） | idle_timeout | 数（0〜） |  |  |  | 通信が無いまま、この時間が過ぎたら回線を切る。0 = 切らない。PPPoE の IF は PPPoE のシートの同じ列に書く |
| つなぐきっかけの通信 | dial_trigger | 文字 |  |  |  | ip（IP の通信すべて）か、ACL の番号。この通信が来たら回線をつなぐ。PPPoE の IF は PPPoE のシートの同じ列に書く |
| IPv6 の通信でもつなぐ | dial_trigger_ipv6 | 有効・無効 |  |  |  | IPv6 の通信すべてを、つなぐきっかけにする |
| 回線が落ちたらモデムを止めておく時間（秒） | pulse_time | 数（0〜） |  |  |  | 回線が落ちたとき、モデムへの合図（DTR）を止めておく時間。モデムをやり直させる |

## 回線の見張り

<a id="dialer_watch_groups"></a>内部名 `dialer_watch_groups`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 番号 | group | 数（1〜255） | ○ | ○ |  | 「PPP の細かい設定」の「回線の見張りの番号」が指す |
| 見張る経路 | routes | IPv4 ネットワーク。複数可 |  |  |  | この経路がすべて経路表から消えたら、予備の回線をつなぐ |
| VRF | vrf | 文字 |  |  |  | 見張る経路の VRF（空 = グローバル）。1 つの番号に 1 つ |
| つなぐまでの待ち（秒） | delay_connect | 数（1〜2147483） |  |  |  |  |
| 切るまでの待ち（秒） | delay_disconnect | 数（1〜2147483） |  |  |  |  |
| 起動のあと、経路を確かめるまでの待ち（秒） | initial_check_delay | 数（1〜2147483） |  |  |  |  |

## PPPoE の受け口

<a id="pppoe_servers"></a>内部名 `pppoe_servers`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  | PPPoE のグループの名前 |
| 受け口の IF | virtual_template | IF 名 | ○ |  |  | つないできた相手ごとの IF の元になる IF（Cisco は Virtual-Template）。インタフェースのシートに行を持つ |
| PPPoE を受ける IF | access_ifs | IF 名。複数可 |  |  |  |  |
| 名乗る名前 | ac_name | 文字 |  |  |  | 空 = 機器のホスト名 |
| セッション数の上限 | sessions_max | 数（0〜） |  |  |  |  |
| 通知を出すセッション数 | sessions_max_threshold | 数（0〜） |  |  |  |  |
| MAC アドレスごとの上限 | sessions_per_mac | 数（0〜） |  |  |  |  |
| VLAN ごとの上限 | sessions_per_vlan | 数（1〜65535） |  |  |  |  |
| 内側の VLAN ごとの上限 | sessions_per_vlan_inner | 数（1〜65535） |  |  |  |  |
| 利用者の認証 | auth | 選択（chap、pap、chap_pap、mschap_v2） |  |  |  |  |
| 払い出すアドレスの先頭 | pool_start | IPv4 アドレス |  |  |  |  |
| 払い出すアドレスの末尾 | pool_end | IPv4 アドレス |  |  |  |  |
| 配る DNS サーバ | dns_servers | IPv4 アドレス。複数可 |  |  |  | 2 つまで |

## 認証の条件

<a id="auth_classes"></a>内部名 `auth_classes`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  | 「認証の進め方」の「条件」が指す |
| 条件の合わせ方 | match | 選択（all、any、none） | ○ |  |  | all = 下の条件すべてに合う。any = どれか 1 つに合う。none = どれにも合わない |

## 認証の条件の中身

<a id="auth_class_conditions"></a>内部名 `auth_class_conditions`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 条件の名前 | class | 文字 | ○ | ○ |  | 「認証の条件」の名前 |
| 順番 | seq | 数（1〜） | ○ | ○ |  | 取り込みは書いた順に 10・20・30 … |
| 合わないとき | negate | 有効・無効 |  |  |  | 有効 = この条件に合わないときに真（Cisco の no-match） |
| 見るもの | kind | 選択（method、result_type、activated_template、authorization_status、authorizing_method_priority、current_method_priority） | ○ |  |  | method = 認証の方式。result_type = 認証の結果。activated_template = 使っているサービスのテンプレート。authorization_status = 許可の状態。…_priority = 方式の優先度 |
| 方式 | method | 選択（dot1x、mab、webauth） |  |  |  | kind が method のとき必須。result_type では、その方式の結果だけを見る |
| 値 | value | 文字 |  |  |  | result_type = 結果（success、authoritative、aaa-timeout、agent-not-found、method-timeout、none）。activated_template = テンプレートの名前。authorization_status = authorized か unauthorized。…_priority = 比べ方と優先度（eq 10・gt 20・lt 30） |

## 認証の進め方

<a id="auth_policy_rules"></a>内部名 `auth_policy_rules`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| ポリシー名 | policy | 文字 | ○ | ○ |  | スイッチポートの「認証の進め方のポリシー」が指す |
| きっかけ | event | 文字 | ○ | ○ |  | session-started（端末を見つけた）、authentication-success、authentication-failure、agent-found、aaa-available、violation、inactivity-timeout など（Cisco の語） |
| 条件の見方 | event_match | 選択（all、first） |  |  |  | all = 合う条件すべての動作をする。first = 最初に合った条件だけ。同じきっかけの行は同じ値 |
| 条件の順番 | class_seq | 数（1〜254） | ○ | ○ |  |  |
| 条件 | class | 文字 | ○ |  |  | 「認証の条件」の名前か always（いつも） |
| 動作の進め方 | class_run | 選択（all、until_failure、until_success） |  |  |  | all = すべて。until_failure = 失敗するまで（Cisco の既定）。until_success = 成功するまで。空 = 書かない |
| 動作の順番 | action_seq | 数（1〜254） | ○ | ○ |  |  |
| 動作 | action | 選択（authenticate、terminate、activate_template、deactivate_template、authorize、unauthorize、pause_reauth、resume_reauth、restart、clear_session、clear_auth_hosts、restrict、protect、replace、err_disable） | ○ |  |  | authenticate = 認証する、terminate = その方式をやめる、activate_template・deactivate_template = サービスのテンプレートを使う・やめる、authorize・unauthorize = 許可する・取り消す、pause_reauth・resume_reauth = 認証し直すのを止める・戻す、restart = 待って最初からやり直す、clear_session = セッションを消す、clear_auth_hosts = ポートの認証済みの端末を消す、restrict・protect・replace・err_disable = 違反のときの扱い |
| 方式 | method | 選択（dot1x、mab、webauth） |  |  |  | authenticate・terminate のとき必須 |
| サービスのテンプレート | template | 文字 |  |  |  | activate_template・deactivate_template のとき必須 |
| Web 認証の設定の名前 | webauth_params | 文字 |  |  |  |  |
| 方式の優先度 | priority | 数（1〜254） |  |  |  | 小さいほど優先。空 = dot1x・mab・webauth の順 |
| やり直す回数 | retries | 数（0〜） |  |  |  |  |
| やり直すまでの待ち（秒） | retry_time | 数（0〜） |  |  |  | 「やり直す回数」と組で書く |
| やり直すまでの時間（秒） | seconds | 数（1〜65535） |  |  |  | restart のとき必須 |

## 認証のサービスのテンプレート

<a id="service_templates"></a>内部名 `service_templates`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  |  |
| 説明 | description | 文字 |  |  |  |  |
| 入れる VLAN | vlan | 数（1〜4094） |  |  |  |  |
| 音声 VLAN を許す | voice_vlan | 有効・無効 |  |  |  |  |
| 掛ける ACL | acl | 文字 |  |  |  |  |
| 無通信で切る時間（分） | inactivity_minutes | 数（1〜65535） |  |  |  |  |
| 切る前に端末を確かめる | inactivity_probe | 有効・無効 |  |  |  | 「無通信で切る時間」と一緒に書く |
| 通信を問わず切る時間（分） | absolute_minutes | 数（1〜65535） |  |  |  |  |
| リンクの暗号化（MACsec）の方針 | linksec | 選択（must_secure、must_not_secure、should_secure） |  |  |  |  |

## 端末の守りのポリシー

<a id="fhs_policies"></a>内部名 `fhs_policies`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 種類 | kind | 選択（device_tracking、ra_guard、ipv6_snooping、dhcpv6_guard） | ○ | ○ |  | device_tracking = 端末のアドレスを覚えて見張る。ra_guard = 不正なルータ広告を止める。ipv6_snooping = IPv6 の端末を覚える（古い名前）。dhcpv6_guard = 不正な DHCPv6 サーバを止める |
| 名前 | name | 文字 | ○ | ○ |  |  |
| つながる機器の役 | device_role | 選択（node、switch、host、monitor、router、client、server） |  |  |  | device_tracking・ipv6_snooping は node・switch、ra_guard は host・monitor・router・switch、dhcpv6_guard は client・server |
| 確かめ方 | security_level | 選択（glean、guard、inspect） |  |  |  | glean = 覚えるだけ。guard = 確かめて覚える（既定）。inspect = 中身も確かめる |
| 端末を定期的に確かめる | tracking | 選択（enable、disable） |  |  |  |  |
| 信頼するポート | trusted_port | 有効・無効 |  |  |  |  |
| 覚えるアドレスの上限 | limit_address_count | 数（1〜） |  |  |  |  |
| 見ないプロトコル | protocols_off | 選択（arp、dhcp4、dhcp6、ndp、dhcp）。複数可 |  |  |  | アドレスを覚えるのに使わないもの（既定はすべて使う）。dhcp は ipv6_snooping の語 |
| RA の M フラグ | managed_flag | 選択（on、off） |  |  |  | この値でない RA を止める（ra_guard） |
| RA の O フラグ | other_flag | 選択（on、off） |  |  |  |  |
| RA のルータ優先度の上限 | router_preference_max | 選択（high、medium、low） |  |  |  |  |
| RA のホップ数の上限 | hop_limit_max | 数（1〜255） |  |  |  |  |
| RA のホップ数の下限 | hop_limit_min | 数（1〜255） |  |  |  |  |
| RA で許すプレフィックスのリスト | ra_prefix_list | 文字 |  |  |  |  |
| RA を許す送信元の ACL | ra_acl | 文字 |  |  |  |  |
| 許す DHCPv6 サーバの ACL | server_acl | 文字 |  |  |  |  |
| DHCPv6 で許すプレフィックスのリスト | reply_prefix_list | 文字 |  |  |  |  |
| DHCPv6 サーバの優先度の下限 | preference_min | 数（0〜255） |  |  |  |  |
| DHCPv6 サーバの優先度の上限 | preference_max | 数（0〜255） |  |  |  |  |

## VLAN の端末の守り

<a id="vlan_fhs"></a>内部名 `vlan_fhs`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| VLAN | vlans | 文字 | ○ | ○ |  | 10 か 10-20,30 の形 |
| 機器追跡のポリシー | device_tracking_policy | 文字 |  |  |  |  |
| RA ガードのポリシー | ra_guard_policy | 文字 |  |  |  |  |
| IPv6 スヌーピングのポリシー | ipv6_snooping_policy | 文字 |  |  |  |  |
| DHCPv6 ガードのポリシー | dhcpv6_guard_policy | 文字 |  |  |  |  |

## 認証と機器追跡の全体設定

<a id="auth_settings"></a>内部名 `auth_settings`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 認証済みの端末の移動 | mac_move | 選択（permit、deny） |  |  |  | permit = 別のポートへ移ってもよい。deny = 許さない |
| 課金の記録に載せる属性のリスト | accounting_filter_list | 文字 |  |  |  |  |
| サーバが止まったとき端末に成功を伝える | dot1x_critical_eapol | 有効・無効 |  |  |  |  |
| サーバが戻ったあと認証し直すまでの待ち（802.1X・ミリ秒） | dot1x_critical_recovery_delay | 数（1〜） |  |  |  |  |
| サーバが戻ったあと認証し直すまでの待ち（ミリ秒） | auth_critical_recovery_delay | 数（1〜） |  |  |  |  |
| 802.1X の準備の確かめの待ち（秒） | dot1x_test_timeout | 数（1〜） |  |  |  |  |
| 端末のアドレスを追跡する（古い形） | ip_device_tracking | 有効・無効 |  |  |  |  |
| 追跡する端末を定期的に確かめる | device_tracking_polling | 有効・無効 |  |  |  |  |
| 確かめの送信元を自動で決める | device_tracking_auto_source | 有効・無効 |  |  |  | VLAN の IF のアドレスか、0.0.0.0 にしない |
| RADIUS の Service-Type（属性 6）の送り方 | radius_service_type | 選択（mandatory、on_for_login_auth、support_multiple） |  |  |  |  |
| RADIUS の要求に端末のアドレス（属性 8）を入れる | radius_framed_ip | 有効・無効 |  |  |  |  |
| RADIUS の要求に Class（属性 25）を入れる | radius_class | 有効・無効 |  |  |  |  |
| RADIUS で送る MAC アドレスの形（属性 31） | radius_mac_format | 選択（default、ietf、ietf_lower、ietf_upper、unformatted） |  |  |  | default = 0000.5e00.5301、ietf = 00-00-5E-00-53-01、unformatted = 00005e005301 |
| RADIUS の Calling-Station-ID にポートの詳しい情報を送る | radius_nas_port_detail | 選択（on、mac_only） |  |  |  |  |
| 止まった RADIUS サーバを飛ばす時間（分） | radius_dead_time | 数（0〜1440） |  |  |  |  |
| RADIUS サーバを止まったとみなす時間（秒） | radius_dead_seconds | 数（1〜120） |  |  |  |  |
| RADIUS サーバを止まったとみなす回数 | radius_dead_tries | 数（1〜100） |  |  |  |  |
| RADIUS でメーカーの属性を使う | radius_vsa_send | 選択（all、accounting、authentication）。複数可 |  |  |  | all = すべて。accounting・authentication = 課金・認証だけ |

## ポートの VLAN ごとのスパニングツリー

<a id="stp_port_vlans"></a>内部名 `stp_port_vlans`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| IF 名 | if_name | IF 名 | ○ | ○ |  |  |
| 木の種類 | kind | 選択（vlan、mst） | ○ | ○ |  | vlan = VLAN ごとの木（PVST）。mst = MST のインスタンス |
| VLAN・インスタンス | ids | 文字 | ○ | ○ |  | 番号。まとめて書くときは 10,20,30-40 |
| パスコスト | cost | 数（1〜） |  |  |  |  |
| ポートの優先度 | port_priority | 数（0〜240） |  |  |  | 16 刻み |

## VLAN ごとの IGMP スヌーピング

<a id="igmp_snooping_vlans"></a>内部名 `igmp_snooping_vlans`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| VLAN | vlan | 数（1〜4094） | ○ | ○ |  |  |
| IGMP スヌーピング | enabled | 有効・無効 |  |  |  | 空 = 全体の設定のとおり。無効 = この VLAN では使わない |
| 問い合わせ役 | querier | 有効・無効 |  |  |  |  |
| 問い合わせの送信元アドレス | querier_address | IPv4 アドレス |  |  |  |  |
| 抜けたらすぐ止める | immediate_leave | 有効・無効 |  |  |  | 端末が抜けたら、問い合わせをせずにそのポートへの送信を止める |
| マルチキャストのルータがつながるポート | mrouter_ifs | IF 名。複数可 |  |  |  |  |

## マルチキャストの固定のメンバー

<a id="igmp_snooping_static"></a>内部名 `igmp_snooping_static`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| VLAN | vlan | 数（1〜4094） | ○ | ○ |  |  |
| グループのアドレス | group | IPv4 アドレス | ○ | ○ |  |  |
| ポート | if_name | IF 名 | ○ | ○ |  | IGMP の報告が無くても、このグループを流すポート |

## ARP の ACL

<a id="arp_acl_entries"></a>内部名 `arp_acl_entries`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| ACL 名 | acl | 文字 | ○ | ○ |  |  |
| 順番 | seq | 数（1〜） | ○ | ○ |  | 上から 10,20,30… の順。機器には番号を書かず、この順に並べる |
| 動作 | action | 選択（permit、deny） | ○ |  |  |  |
| ARP の種類 | packets | 選択（request） |  |  |  | request = 要求だけ。空 = 要求と応答 |
| 送り主の IP アドレス | sender_ip | 文字 | ○ |  |  | any、1 つのアドレス（192.0.2.10）、アドレスとマスク（192.0.2.0 0.0.0.255 の形。機器の書き方のまま） |
| 送り主の MAC アドレス | sender_mac | 文字 | ○ |  |  | any、1 つのアドレス（0000.5e00.5310）、アドレスとマスク（空白で区切る） |
| 記録する | log | 有効・無効 |  |  |  |  |

## ARP 検査の ACL

<a id="arp_inspection_filters"></a>内部名 `arp_inspection_filters`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| VLAN | vlans | 文字 | ○ | ○ |  | 番号。まとめて書くときは 10,20,30-40 |
| ARP の ACL | acl | 文字 | ○ |  |  |  |
| ACL に無いものは捨てる | static | 有効・無効 |  |  |  | 有効 = ACL の終わりの暗黙の拒否で捨てる（DHCP スヌーピングの組を見ない） |

## VLAN のアクセスマップ

<a id="vlan_map_entries"></a>内部名 `vlan_map_entries`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| マップ名 | map | 文字 | ○ | ○ |  |  |
| 順番 | seq | 数（0〜65535） | ○ | ○ |  |  |
| 当てる IP の ACL | match_ip_acls | 文字。複数可 |  |  |  |  |
| 当てる MAC の ACL | match_mac_acls | 文字。複数可 |  |  |  |  |
| 動作 | action | 選択（forward、drop） |  |  |  | 空 = 機器の既定（forward） |

## VLAN のアクセスマップを掛ける VLAN

<a id="vlan_filters"></a>内部名 `vlan_filters`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| マップ名 | map | 文字 | ○ | ○ |  |  |
| VLAN | vlans | 文字。複数可 |  |  |  | 例 10,20,30-40 |

## MAC の ACL

<a id="mac_acl_entries"></a>内部名 `mac_acl_entries`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| ACL 名 | acl | 文字 | ○ | ○ |  |  |
| 順番 | seq | 数（1〜） | ○ | ○ |  | 上から 10,20,30… の順 |
| 動作 | action | 選択（permit、deny） | ○ |  |  |  |
| 送信元の MAC アドレス | src | 文字 | ○ |  |  | any、1 つのアドレス（0000.5e00.5320）、アドレスとマスク（空白で区切る） |
| 宛先の MAC アドレス | dst | 文字 | ○ |  |  | 送信元と同じ書き方 |
| 種類（EtherType など） | protocol | 文字 |  |  |  | 機器の語（aarp・decnet-iv など）か番号（0〜65535）。空 = すべて |
| CoS | cos | 数（0〜7） |  |  |  |  |

## LAG の IF の設定

<a id="lag_interfaces"></a>内部名 `lag_interfaces`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| IF 名 | if_name | IF 名 | ○ | ○ |  | LAG の IF（Cisco は Port-channel<番号>） |
| 使えるメンバーの最小数 | min_links | 数（2〜8） |  |  |  | 使えるメンバーがこれより少なくなったら、LAG を落とす |
| 使うメンバーの最大数 | max_bundle | 数（1〜8） |  |  |  | 超えた分は予備にする（LACP） |
| 予備へすぐ切り替える | fast_switchover | 有効・無効 |  |  |  |  |
| すぐ切り替えたあとの待ち（秒） | fast_switchover_dampening | 数（30〜180） |  |  |  | 「予備へすぐ切り替える」と一緒に書く |

## 携帯の回線のモデム

<a id="cellular_modems"></a>内部名 `cellular_modems`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| モデム | controller | 文字 | ○ | ○ |  | モデムの位置（スロット/サブスロット/ポート。0/1/0 の形）。同じ位置の IF（Cellular0/1/0 など）がこのモデムで通信する |
| 通信に使うプロファイル（SIM 1） | data_profile | 数（1〜16） |  |  |  | 1 枚目の SIM（スロット 0）で通信に使う接続先（「携帯の回線の接続先」の番号） |
| 網に登録するプロファイル（SIM 1） | attach_profile | 数（1〜16） |  |  |  | 1 枚目の SIM が携帯の網に登録するときに使う接続先 |
| 通信に使うプロファイル（SIM 2） | data_profile_sim2 | 数（1〜16） |  |  |  | 2 枚目の SIM（スロット 1） |
| 網に登録するプロファイル（SIM 2） | attach_profile_sim2 | 数（1〜16） |  |  |  |  |
| SIM に当てるプロファイル（古い形） | sim_profile | 数（1〜16） |  |  |  | 通信と登録を分けない古い機器の書き方 |
| 先に使う SIM | primary_sim | 選択（1、2） |  |  |  | 空 = 1 枚目（スロット 0） |
| もう 1 枚の SIM に切り替えるまでの時間（分） | failover_timer | 数（1〜7） |  |  |  | 使っている SIM がつながらなくなってから切り替えるまで |
| SIM の切り替えを試す回数 | max_retry | 数（1〜65535） |  |  |  |  |
| GPS を使う | gps | 選択（standalone） |  |  |  | standalone = モデムだけで位置を求める |
| 通信できないモデムを自動でやり直す | link_recovery | 有効・無効 |  |  |  | 空 = 機器の既定（やり直す）。無効 = やり直さない |
| やり直しを考える電波の強さ（dBm） | link_recovery_rssi | 数（-150〜0） |  |  |  |  |
| やり直しの見張りの間隔（秒） | link_recovery_monitor | 数（1〜） |  |  |  |  |
| やり直しの前の待ち（秒） | link_recovery_wait | 数（1〜） |  |  |  |  |
| やり直すまでの回数 | link_recovery_debounce | 数（1〜） |  |  |  |  |

## 携帯の回線の接続先

<a id="cellular_profiles"></a>内部名 `cellular_profiles`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| モデム | controller | 文字 | ○ | ○ |  | 「携帯の回線のモデム」の位置（0/1/0 の形） |
| 番号 | profile_id | 数（1〜16） | ○ | ○ |  |  |
| 接続先（APN） | apn | 文字 | ○ |  |  | 通信事業者から示された名前 |
| 認証 | auth | 選択（none、chap、pap、pap_chap） |  |  |  | 空 = 機器の既定。chap・pap・pap_chap には利用者名とパスワードが要る |
| 利用者名 | username | 文字 |  |  |  |  |
| パスワード | password | 秘密の値 |  |  |  | 画面とレポートでは伏せます |
| 通信の種類 | pdn_type | 選択（ipv4、ipv6、ipv4v6） |  |  |  |  |
| SIM | sim | 選択（1、2） |  |  |  | この接続先を書き込む SIM。空 = 使っている SIM |
| モデムにある接続先を書き換えない | keep_modem | 有効・無効 |  |  |  | 同じ番号の接続先がモデムにすでにあれば、そのままにする |

## NetFlow の全体設定（従来の形）

<a id="netflow_settings"></a>内部名 `netflow_settings`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 送信元 IF | source_if | IF 名 |  |  |  | 送る統計の送信元アドレスにする IF。空 = 送り出す IF のアドレス |
| 形式 | version | 選択（1、5、9） |  |  |  | 空 = 機器の既定（5） |
| AS 番号の入れ方 | version_as | 選択（origin-as、peer-as） |  |  |  | 形式 5・9 で、送信元・宛先の AS 番号として、元の AS か隣の AS を入れる |
| BGP のネクストホップを入れる | version_bgp_nexthop | 有効・無効 |  |  |  |  |
| テンプレートを送り直す間隔（パケット） | template_refresh | 数（1〜600） |  |  |  | 形式 9 |
| テンプレートを送り直す間隔（分） | template_timeout | 数（1〜3600） |  |  |  |  |
| 続くフローを送る間隔（分） | active_timeout | 数（1〜60） |  |  |  | 空 = 機器の既定（30） |
| 止まったフローを送るまで（秒） | inactive_timeout | 数（10〜600） |  |  |  | 空 = 機器の既定（15） |
| 覚えるフローの数 | cache_entries | 数（1024〜） |  |  |  |  |
| 通信量の多い相手を数える数 | top_talkers | 数（1〜200） |  |  |  | 機器の中で見る一覧（top talkers）の数。空 = 数えない |
| 多い相手の並べ方 | top_talkers_sort | 選択（bytes、packets） |  |  |  |  |
| 多い相手の一覧を保つ時間（ミリ秒） | top_talkers_timeout | 数（1〜3600000） |  |  |  |  |

## NetFlow の送り先（従来の形）

<a id="netflow_destinations"></a>内部名 `netflow_destinations`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 送り先（コレクタ） | address | IPv4 アドレス | ○ | ○ |  |  |
| 送り先の UDP ポート | port | 数（1〜65535） | ○ | ○ |  |  |
| 送り先の VRF | vrf | 参照（vrfs.name） |  |  |  |  |

## DHCP のクラス

<a id="dhcp_classes"></a>内部名 `dhcp_classes`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  |  |
| 中継情報の形 | relay_info | 文字。複数可 |  |  |  | 中継の機器が付ける情報（option 82）を 16 進で。末尾の * はそれ以降を問わない（例 0104000102*）。どれかに合えばこのクラス。空 = どの端末も当てはまる |

## DHCP のプールのクラス

<a id="dhcp_pool_classes"></a>内部名 `dhcp_pool_classes`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| プール | pool | 参照（dhcp_pools.name） | ○ | ○ |  |  |
| 順番 | seq | 数（1〜） | ○ | ○ |  | 小さい順に試す |
| クラス | class | 参照（dhcp_classes.name） | ○ |  |  |  |
| 配るアドレスの先頭 | range_start | IPv4 アドレス |  |  |  | 空 = プールのネットワーク全体 |
| 配るアドレスの末尾 | range_end | IPv4 アドレス |  |  |  |  |

## SNMP グループ

<a id="snmp_groups"></a>内部名 `snmp_groups`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| グループ名 | name | 文字 | ○ | ○ |  |  |
| 版 | version | 選択（1、2c、3） | ○ | ○ |  |  |
| セキュリティの段（版 3） | security_level | 選択（noauth、auth、priv） |  | ○ |  | 版 3 のグループだけ。noauth = 認証なし、auth = 認証あり、priv = 認証と暗号化 |
| コンテキスト | context | 文字 |  | ○ |  | 空 = コンテキストなし |
| 読めるビュー | read_view | 文字 |  |  |  | SNMP ビューの名前。空 = 機器の既定のビュー |
| 書けるビュー | write_view | 文字 |  |  |  | 空 = 書き込みを許さない |
| 通知のビュー | notify_view | 文字 |  |  |  |  |
| 接続元の制限 | acl | 文字 |  |  |  | ACL の名前か番号 |
| 接続元の制限（IPv6） | ipv6_acl | 文字 |  |  |  |  |

## SNMP ビュー

<a id="snmp_views"></a>内部名 `snmp_views`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| ビュー名 | name | 文字 | ○ | ○ |  |  |
| MIB の枝 | oid | 文字 | ○ | ○ |  | 見せる（か隠す）MIB の枝。名前（iso、system）か番号（1.3.6.1.2.1） |
| 見せる／隠す | mode | 選択（included、excluded） | ○ |  |  | included = この枝を見せる、excluded = この枝を隠す |

## 管理の全体設定

<a id="mgmt_settings"></a>内部名 `mgmt_settings`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| ログインを止める時間（秒） | login_block_seconds | 数（1〜） |  |  |  | ログインの失敗が続いたとき、ログインを受け付けない時間。下の 2 つと一緒に書く |
| ログインを止める失敗の回数 | login_block_attempts | 数（1〜） |  |  |  |  |
| 失敗を数える時間（秒） | login_block_within | 数（1〜） |  |  |  |  |
| 止めている間も通す接続元 | login_quiet_acl | 文字 |  |  |  | ログインを止めている間も、ここに当たる接続元は通す（ACL の名前か番号） |
| ログインの試しの間隔（秒） | login_delay | 数（1〜10） |  |  |  |  |
| ログインの失敗を記録する | login_log_failure | 有効・無効 |  |  |  |  |
| ログインの成功を記録する | login_log_success | 有効・無効 |  |  |  |  |
| パスワードの最短の長さ | password_min_length | 数（0〜16） |  |  |  |  |
| 記録するログイン失敗の回数 | auth_failure_rate | 数（2〜1024） |  |  |  | この回数の失敗で記録を出し、ログインを少し止める |
| 特権パスワードのハッシュの方式 | enable_algorithm | 選択（md5、sha256、scrypt） |  |  |  | 平文で書いた特権パスワードを、機器がどの方式でハッシュにするか |
| SSH サーバの暗号方式 | ssh_server_encryption | 文字。複数可 |  |  |  | 使う順。機器の語（aes256-ctr など） |
| SSH サーバの改ざん検出の方式 | ssh_server_mac | 文字。複数可 |  |  |  |  |
| SSH サーバの鍵交換の方式 | ssh_server_kex | 文字。複数可 |  |  |  |  |
| SSH サーバのホスト鍵の方式 | ssh_server_hostkey | 文字。複数可 |  |  |  |  |
| SSH サーバが受ける公開鍵の方式 | ssh_server_publickey | 文字。複数可 |  |  |  |  |
| SSH サーバの認証の順 | ssh_server_authentication | 選択（publickey、keyboard、password）。複数可 |  |  |  | publickey = 公開鍵、keyboard = 対話、password = パスワード |
| SSH クライアントの暗号方式 | ssh_client_encryption | 文字。複数可 |  |  |  |  |
| SSH クライアントの改ざん検出の方式 | ssh_client_mac | 文字。複数可 |  |  |  |  |
| SSH の鍵交換の最小の長さ（ビット） | ssh_dh_min_size | 数 |  |  |  |  |
| SSH の出来事を記録する | ssh_logging | 有効・無効 |  |  |  |  |
| SSH に使う RSA 鍵の名前 | ssh_keypair | 文字 |  |  |  |  |
| SSH の通信の DSCP | ssh_dscp | 数（0〜63） |  |  |  |  |
| SSH で線につなぐポート | ssh_line_ports | 文字。複数可 |  |  |  | 「ポート:線のグループ」。そのポートへの SSH を、同じ番号の「線のグループ」の線につなぐ（例 2001:1） |
| Web の管理: 無通信で切る時間（秒） | http_idle_timeout | 数（1〜） |  |  |  | 下の 2 つと一緒に書く |
| Web の管理: つなぎの最長の時間（秒） | http_life_timeout | 数（1〜） |  |  |  |  |
| Web の管理: 1 つのつなぎの要求の上限 | http_max_requests | 数（1〜） |  |  |  |  |
| Web の管理: 同時のつなぎの上限 | http_max_connections | 数（1〜） |  |  |  |  |
| Web の管理（HTTPS）の暗号方式 | https_ciphers | 文字。複数可 |  |  |  | 機器の語（aes-256-cbc-sha など） |
| Web の管理（HTTPS）の証明書の置き場所 | https_trustpoint | 文字 |  |  |  | 「証明書の置き場所」の名前 |
| HTTP クライアントの送信元 IF | http_client_source_if | IF 名 |  |  |  |  |
| Web の管理（HTTP）のポート | http_port | 数（1〜65535） |  |  |  |  |
| Web の管理（HTTPS）のポート | https_port | 数（1〜65535） |  |  |  |  |
| Web の管理のファイルの置き場所 | http_path | 文字 |  |  |  |  |
| Web の管理: 画面の無操作で切る時間（秒） | http_session_idle_timeout | 数（1〜） |  |  |  |  |
| Web の管理（HTTPS）で相手の証明書を確かめる | https_client_auth | 有効・無効 |  |  |  |  |
| Web の管理（HTTP）で動かす機能 | http_modules | 文字 |  |  |  | all = 全部、none = なし、ほかは機能の一覧の名前 |
| Web の管理（HTTPS）で動かす機能 | https_modules | 文字 |  |  |  |  |
| SNMP のエンジン ID | snmp_engine_id | 文字 |  |  |  | この機器のエンジン ID（16 進）。空 = 機器が決める |
| IF の番号（ifIndex）を再起動の後も変えない | snmp_ifindex_persist | 有効・無効 |  |  |  |  |
| SNMP のパケットの最大の大きさ（バイト） | snmp_packet_size | 数（484〜） |  |  |  |  |
| SNMP 通知の待ち行列の長さ | snmp_queue_length | 数（1〜） |  |  |  |  |
| SNMP 通知を送り直す間隔（秒） | snmp_trap_timeout | 数（1〜） |  |  |  |  |
| SNMP のシャーシの名前 | snmp_chassis_id | 文字 |  |  |  |  |
| SNMP からの再起動を許す | snmp_system_shutdown | 有効・無効 |  |  |  |  |
| SNMP の確認付き通知の送信元 IF | snmp_inform_source_if | IF 名 |  |  |  |  |
| リンクの通知を標準（IETF）の形にする | snmp_trap_link_ietf | 有効・無効 |  |  |  |  |
| SNMP のマネージャとして動く | snmp_manager | 有効・無効 |  |  |  |  |
| SNMP が使う TFTP サーバの制限 | snmp_tftp_acl | 文字 |  |  |  | ACL の名前か番号 |
| SNMP の通信の DSCP | snmp_dscp | 数（0〜63） |  |  |  |  |
| SNMP の確認付き通知を送り直す回数 | snmp_inform_retries | 数（0〜） |  |  |  |  |
| SNMP の確認付き通知の返事を待つ時間（秒） | snmp_inform_timeout | 数（0〜） |  |  |  |  |
| SNMP の確認付き通知の返事待ちの上限 | snmp_inform_pending | 数（1〜） |  |  |  |  |
| SNMP のコンテキスト | snmp_contexts | 文字。複数可 |  |  |  |  |
| 特権モードに入った人を記録する | log_userinfo | 有効・無効 |  |  |  |  |
| ログの種類ごとの数を数える | log_count | 有効・無効 |  |  |  |  |
| ログの待ち行列の上限 | log_queue_limit | 数（1〜） |  |  |  |  |
| SNMP で読めるログの履歴の数 | log_history_size | 数（0〜500） |  |  |  |  |
| SNMP の履歴に残す重要度 | log_history_level | 選択（emergencies、alerts、critical、errors、warnings、notifications、informational、debugging） |  |  |  |  |
| ログの仕組みを使う | log_enabled | 有効・無効 |  |  |  | 無効 = コンソール以外へのログを全部止める。空 = 機器の既定（使う） |
| ログに通し番号を付ける種類 | log_message_counters | 選択（debug、log、syslog）。複数可 |  |  |  | debug・log・syslog（転送するログ） |
| ログ転送の送信元 IF（VRF ごと） | log_source_vrf_ifs | 文字。複数可 |  |  |  | 「VRF:IF」。その VRF の転送先へ送るときの送信元 |
| デバッグの表示を機器内ログにも出す | log_buginf | 有効・無効 |  |  |  |  |
| ログのフィルタからの設定変更を許す | log_esm_config | 有効・無効 |  |  |  |  |
| 再起動のときに残すログの重要度 | log_reload_level | 選択（emergencies、alerts、critical、errors、warnings、notifications、informational、debugging） |  |  |  |  |
| 再起動のときに残すログの数 | log_reload_limit | 数（1〜） |  |  |  |  |
| NTP の出来事を記録する | ntp_logging | 有効・無効 |  |  |  |  |
| NTP の相手の数の上限 | ntp_max_associations | 数（1〜） |  |  |  |  |
| NTP で時刻を合わせる距離の上限 | ntp_maxdistance | 数（1〜16） |  |  |  |  |
| 時刻が大きく外れたら合わせない | ntp_panic_update | 有効・無効 |  |  |  |  |
| 親の時刻が無いときに名乗る階層 | ntp_orphan | 数（1〜16） |  |  |  |  |
| NTP のブロードキャストの遅れの見積もり（マイクロ秒） | ntp_broadcastdelay | 数（1〜） |  |  |  |  |
| 設定していない相手からの対等の同期を受ける | ntp_passive | 有効・無効 |  |  |  |  |
| 設定の変更を記録する | archive_log | 有効・無効 |  |  |  |  |
| 設定の変更の記録の数 | archive_log_size | 数（1〜1000） |  |  |  |  |
| 設定の変更を syslog に出す | archive_log_notify | 有効・無効 |  |  |  |  |
| syslog に出す形 | archive_log_notify_format | 選択（plaintext、xml） |  |  |  |  |
| 設定の変更の記録でパスワードを伏せる | archive_log_hidekeys | 有効・無効 |  |  |  |  |
| 設定を保存するたびに控えを取る | archive_write_memory | 有効・無効 |  |  |  |  |
| ファイル操作の確認 | file_prompt | 選択（alert、noisy、quiet） |  |  |  | quiet = 聞かない、alert = 壊す操作だけ聞く、noisy = 全部聞く |
| ソフトウェアを自動で確かめる | file_verify_auto | 有効・無効 |  |  |  |  |
| 時刻を保存する間隔（時間） | clock_save_interval | 数（8〜24） |  |  |  |  |
| 起動のときに保存した時刻から始める | clock_initialize_nvram | 有効・無効 |  |  |  |  |
| ユーザを締め出すログインの失敗の回数 | local_auth_max_fail | 数（1〜） |  |  |  | 機器のユーザがこの回数ログインに失敗すると、そのユーザを締め出す（権限 15 のユーザは締め出さない）。空 = 締め出さない |

## 機器の動きの全体設定

<a id="system_settings"></a>内部名 `system_settings`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| X.25 の PAD のサービス | service_pad | 有効・無効 |  |  |  | 無効 = 止める。空 = 機器の既定 |
| 設定をネットワークから自動で読む | service_config | 有効・無効 |  |  |  |  |
| TCP の小さいパケットをまとめる（Nagle） | service_nagle | 有効・無効 |  |  |  |  |
| ログインのときに線の番号を出す | service_linenumber | 有効・無効 |  |  |  |  |
| 保存する設定を圧縮する | service_compress_config | 有効・無効 |  |  |  |  |
| UDP の小さいサーバ（echo など） | service_udp_small_servers | 有効・無効 |  |  |  |  |
| TCP の小さいサーバ（echo など） | service_tcp_small_servers | 有効・無効 |  |  |  |  |
| 統計を読み直す間隔（秒） | service_counters_max_age | 数（0〜60） |  |  |  |  |
| 雑音のある線でシェルの始まりを待つ | service_exec_wait | 有効・無効 |  |  |  |  |
| 設定モードのプロンプトを出す | service_prompt_config | 有効・無効 |  |  |  |  |
| 下位のカードのログを出す | service_slave_log | 有効・無効 |  |  |  |  |
| プロトコル変換のつなぎを記録する | service_pt_vty_logging | 有効・無効 |  |  |  |  |
| 使っていない Telnet の受信を止める | service_telnet_zeroidle | 有効・無効 |  |  |  |  |
| パスワードを忘れたときの復旧を許す | service_password_recovery | 有効・無効 |  |  |  |  |
| 経路を指定した通信（ソースルート）を通す | ip_source_route | 有効・無効 |  |  |  | 無効 = 捨てる。空 = 機器の既定（通す） |
| BOOTP のサーバ | bootp_server | 有効・無効 |  |  |  |  |
| Finger のサービス | finger | 有効・無効 |  |  |  |  |
| PPP の相手の ARP を広告する | gratuitous_arps | 有効・無効 |  |  |  |  |
| TCP のつなぎを待つ時間（秒） | tcp_synwait_time | 数（5〜300） |  |  |  |  |
| TCP で経路の MTU を探る | tcp_path_mtu_discovery | 有効・無効 |  |  |  |  |
| 経路の MTU を探り直す間隔（分） | tcp_path_mtu_age | 文字 |  |  |  | 分か infinite（探り直さない） |
| TCP の選択的な確認応答（SACK） | tcp_selective_ack | 有効・無効 |  |  |  |  |
| TCP のタイムスタンプ | tcp_timestamp | 有効・無効 |  |  |  |  |
| TCP のウィンドウの大きさ（バイト） | tcp_window_size | 数（0〜） |  |  |  |  |
| 機器自身の TCP の MSS（バイト） | tcp_mss | 数（68〜10000） |  |  |  |  |
| TCP の混雑の通知（ECN） | tcp_ecn | 有効・無効 |  |  |  |  |
| TCP の送信待ちの上限（パケット） | tcp_queuemax | 数（1〜） |  |  |  |  |
| TCP のつなぎを確かめる間隔（秒） | tcp_keepalive_interval | 数（1〜） |  |  |  |  |
| TCP のつなぎを確かめる回数 | tcp_keepalive_retries | 数（1〜） |  |  |  |  |
| Telnet で 1 度に読む文字数 | tcp_chunk_size | 数（0〜） |  |  |  |  |
| Telnet の送信元 IF | telnet_source_if | IF 名 |  |  |  |  |
| 名前を補うドメインの一覧 | domain_list | 文字。複数可 |  |  |  | ドメインの無い名前に、順に付けて引く |
| DNS の返事を待つ時間（秒） | dns_timeout | 数（1〜） |  |  |  |  |
| DNS を聞き直す回数 | dns_retry | 数（0〜） |  |  |  |  |
| DNS サーバを順番に使う | dns_round_robin | 有効・無効 |  |  |  |  |
| DNS サーバとして動く | dns_server | 有効・無効 |  |  |  |  |
| 空きメモリの下限（プロセッサ。KB） | memory_low_processor | 数（1〜） |  |  |  | 空きがこれを下回ると知らせる |
| 空きメモリの下限（入出力。KB） | memory_low_io | 数（1〜） |  |  |  |  |
| 異常終了の記録を残す数 | crashinfo_max_files | 数（1〜32） |  |  |  |  |
| 異常終了の記録の大きさ（KB） | crashinfo_buffersize | 数（32〜100） |  |  |  |  |
| メモリの写し（コア）のファイル名 | core_file | 文字 |  |  |  |  |
| コアを送る方式 | core_protocol | 選択（ftp、rcp、tftp） |  |  |  |  |
| コアを送る先 | core_server | IPv4 アドレス |  |  |  |  |
| メモリのあふれを直して続ける対象 | memory_ignore_overflow | 選択（processor、io）。複数可 |  |  |  | processor・io。あふれを見つけても止まらずに直す |
| CPU の履歴に残す使用率の下限（%） | cpu_stats_entry_percent | 数（1〜100） |  |  |  |  |
| CPU の履歴の長さ（秒） | cpu_stats_size | 数（5〜86400） |  |  |  |  |
| 割り込みの処理に続けて使う時間（マイクロ秒） | scheduler_interrupt_time | 数（400〜60000） |  |  |  | 次の列と一緒に書く |
| その後プロセスに渡す時間（マイクロ秒） | scheduler_process_time | 数（100〜4000） |  |  |  |  |
| プロセスを動かさずにいられる最長の時間（ミリ秒） | scheduler_interval | 数（500〜） |  |  |  |  |
| 止まったプロセスの扱い | scheduler_watchdog | 選択（hang、normal、reload、terminate） |  |  |  |  |

## CPU 使用率の知らせ

<a id="cpu_thresholds"></a>内部名 `cpu_thresholds`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 対象 | type | 選択（total、process、interrupt） | ○ | ○ |  | total = 全体、process = プロセス、interrupt = 割り込み |
| 上がったと知らせる使用率（%） | rising | 数（1〜100） | ○ |  |  |  |
| 上がったと見る時間（秒） | rising_interval | 数（5〜86400） | ○ |  |  |  |
| 下がったと知らせる使用率（%） | falling | 数（1〜100） |  |  |  | 次の列と一緒に書く |
| 下がったと見る時間（秒） | falling_interval | 数（5〜86400） |  |  |  |  |

## 端末の線の設定

<a id="terminal_lines"></a>内部名 `terminal_lines`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 線 | line | 選択（console、aux、vty） | ○ | ○ |  | console = コンソール、aux = 補助ポート、vty = 遠隔ログインの線（全部の範囲に同じ設定） |
| 通信が無いと切る時間（分） | session_timeout | 数（0〜） |  |  |  |  |
| 出力も通信として数える | session_timeout_output | 有効・無効 |  |  |  |  |
| 使っていても切る時間（分） | absolute_timeout | 数（0〜） |  |  |  |  |
| ログインしたときの権限の段 | privilege_level | 数（0〜15） |  |  |  |  |
| 外へつなげる方式 | transport_output | 文字。複数可 |  |  |  | この線から外へつなぐときに使える方式（none・all・telnet・ssh など。機器の語） |
| 語を打ったときに試す方式 | transport_preferred | 文字 |  |  |  | none = コマンドでない語をホスト名として試さない |
| 受ける方式（コンソール・補助ポート） | transport_input | 文字。複数可 |  |  |  | 遠隔ログインの線は「遠隔ログイン」の表の「許可する方式」に書く |
| 中断の文字 | escape_character | 文字 |  |  |  | 文字コードの数か、break・default・none・soft |
| 画面の行数 | length | 数（0〜512） |  |  |  | 0 = 止めずに流す |
| 画面の桁数 | width | 数（0〜512） |  |  |  |  |
| コマンドの履歴の数 | history_size | 数（0〜256） |  |  |  |  |
| シェルを動かす | exec | 有効・無効 |  |  |  | 無効 = この線でログインさせない（出る方向だけに使う） |
| ログインの後のバナーを出す | exec_banner | 有効・無効 |  |  |  |  |
| 接続したときのバナーを出す | motd_banner | 有効・無効 |  |  |  |  |
| ログインの入力を待つ時間（秒） | login_timeout | 数（0〜300） |  |  |  |  |
| 無操作切断（分。補助ポート） | idle_timeout | 数（0〜） |  |  |  | コンソールは「機器」、遠隔ログインの線は「遠隔ログイン」の表に書く |
| 無操作切断（秒の端数。補助ポート） | idle_timeout_sec | 数（0〜59） |  |  |  |  |
| 認証（コンソール・補助ポート） | auth | 選択（local、password） |  |  |  | local = 機器のユーザ、password = 回線パスワード。遠隔ログインの線は「遠隔ログイン」の表に書く |
| 回線パスワード（コンソール・補助ポート） | password | 秘密の値 |  |  |  | 機器が暗号化した形は「7 <値>」 画面とレポートでは伏せます |
| 接続元の制限を VRF からの接続にも当てる | acl_vrf_also | 有効・無効 |  |  |  |  |
| 外へつなぐ先の制限 | acl_out | 文字 |  |  |  |  |
| 接続元の制限（補助ポート） | acl_in | 文字 |  |  |  |  |
| 接続元の制限（IPv6） | ipv6_acl_in | 文字 |  |  |  |  |
| 外へつなぐ先の制限（IPv6） | ipv6_acl_out | 文字 |  |  |  |  |
| 線のグループ | rotary | 数（1〜127） |  |  |  |  |
| 同時に開けるつなぎの数 | session_limit | 数（0〜） |  |  |  |  |
| ログインしたら自動で打つコマンド | autocommand | 文字 |  |  |  |  |
| 端末を一時的に閉じられる | lockable | 有効・無効 |  |  |  |  |
| 端末の種類 | terminal_type | 文字 |  |  |  |  |
| 8 ビットの文字（漢字など）を通す | international | 有効・無効 |  |  |  |  |
| マスクの見せ方 | netmask_format | 選択（bit-count、decimal、hexadecimal） |  |  |  |  |
| 速さ（bps） | speed | 数（0〜） |  |  |  |  |
| ストップビット | stopbits | 選択（1、1.5、2） |  |  |  |  |
| データのビット数 | databits | 選択（5、6、7、8） |  |  |  |  |
| パリティ | parity | 選択（none、even、odd、space、mark） |  |  |  |  |
| フロー制御 | flowcontrol | 選択（hardware） |  |  |  |  |

## 名前とアドレスの対応

<a id="host_names"></a>内部名 `host_names`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| VRF | vrf | 参照（vrfs.name） |  | ○ |  | 空 = VRF なし |
| 名前 | name | 文字 | ○ | ○ |  |  |
| アドレス | addresses | IPv4 か IPv6 のアドレス。複数可 | ○ |  |  | その名前で引けるアドレス（8 個まで） |

## コマンドの別名

<a id="command_aliases"></a>内部名 `command_aliases`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| モード | mode | 文字 | ○ | ○ |  | 別名が使えるモード（機器の語。exec・configure・interface など） |
| 別名 | alias | 文字 | ○ | ○ |  |  |
| 元のコマンド | command | 文字 | ○ |  |  |  |

## コマンドの権限の段

<a id="command_privileges"></a>内部名 `command_privileges`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| モード | mode | 文字 | ○ | ○ |  | コマンドのモード（機器の語。exec・configure・interface など） |
| コマンド | command | 文字 | ○ | ○ |  |  |
| 権限の段 | level | 数（0〜15） | ○ |  |  | このコマンドを打てる、いちばん低い段 |
| 下のコマンドも同じ段にする | all | 有効・無効 |  |  |  |  |

## メニュー

<a id="menus"></a>内部名 `menus`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| メニュー名 | name | 文字 | ○ | ○ |  |  |
| 順番 | seq | 数（1〜） | ○ | ○ |  |  |
| 行 | statement | 文字 | ○ |  |  | メニューの 1 行（メーカーの書き方のまま。例 text 1 Show the version） |

## 決まった時刻に打つコマンド

<a id="kron_policies"></a>内部名 `kron_policies`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  |  |
| 順番 | seq | 数（1〜） | ○ | ○ |  |  |
| コマンド | command | 文字 | ○ |  |  | 打つコマンド（1 行） |
| 誤りが出たら止める | conditional | 有効・無効 |  |  |  | 有効 = コマンドが誤りになったら、後ろを打たない。同じ名前の行で同じ値にする |
| 書き方のメーカー | vendor | 文字 | ○ |  |  | コマンドの書き方のメーカーパックの ID（cisco_ios など）。同じメーカーへはそのまま書き、別のメーカーへは直せるものだけ直して書く |

## コマンドを打つ予定

<a id="kron_occurrences"></a>内部名 `kron_occurrences`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  | 名前の無いメーカー（NEC IX）は取り込みで振る。比べるときは中身で行を合わせる |
| 時刻の決まり | schedule | 文字 | ○ |  |  | at 時:分 [月 日] [曜日]（その時刻）か in [[日:]時:]分（今から） |
| 繰り返し | repeat | 選択（oneshot、recurring、system-startup） | ○ |  |  | oneshot = 1 回、recurring = 繰り返す、system-startup = 起動のとき |
| 動かすユーザ | user | 文字 |  |  |  |  |
| 打つコマンドの名前 | policies | 文字。複数可 | ○ |  |  | 「決まった時刻に打つコマンド」の名前。書いた順 |

## 出来事で動く手順

<a id="event_applets"></a>内部名 `event_applets`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  |  |
| 順番 | seq | 数（1〜） | ○ | ○ |  |  |
| 行 | statement | 文字 | ○ |  |  | 手順の 1 行（メーカーの書き方のまま。例 event syslog pattern SAMPLE、action 1.0 cli command enable） |
| 手順の指定 | options | 文字 |  |  |  | 名前の後ろに付ける指定（authorization bypass など）。順番 1 の行に書く |
| 書き方のメーカー | vendor | 文字 | ○ |  |  | 行の書き方のメーカーパックの ID（cisco_ios など）。同じメーカーへはそのまま書き、別のメーカーへは直せるものだけ直して書く |

## 手順が使う変数

<a id="event_variables"></a>内部名 `event_variables`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 変数名 | name | 文字 | ○ | ○ |  |  |
| 値 | value | 文字 | ○ |  |  |  |

## SSH の公開鍵

<a id="ssh_public_keys"></a>内部名 `ssh_public_keys`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| ユーザ名 | user | 文字 | ○ | ○ |  |  |
| 鍵の種類 | key_type | 文字 | ○ |  |  | ssh-rsa など |
| 鍵の指紋 | key_hash | 文字 | ○ |  |  | 公開鍵の指紋（16 進）。機器は、鍵そのものを入れても指紋にして保存する |
| 鍵の名前 | comment | 文字 |  |  |  |  |

## 証明書の置き場所

<a id="pki_trustpoints"></a>内部名 `pki_trustpoints`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  |  |
| 証明書の取り方 | enrollment | 選択（url、terminal、selfsigned） |  |  |  | url = 認証局に申し込む、terminal = 貼り付ける、selfsigned = 自分で署名する |
| 認証局の URL | enrollment_url | 文字 |  |  |  |  |
| PEM の形でやり取りする | enrollment_pem | 有効・無効 |  |  |  |  |
| 証明書の持ち主の名前 | subject_name | 文字 |  |  |  | 例 cn=rt-a01.example.com,o=Example |
| シリアル番号を入れる | serial_number | 有効・無効 |  |  |  | 無効 = 入れない（聞かれない） |
| 入れる IP アドレス | ip_address | 文字 |  |  |  | アドレスか IF 名。none = 入れない |
| 失効の確かめ方 | revocation_check | 選択（crl、ocsp、none）。複数可 |  |  |  | 試す順。crl・ocsp・none |
| RSA 鍵の名前 | rsakeypair | 文字 |  |  |  |  |
| RSA 鍵の長さ（ビット） | rsakeypair_bits | 数（360〜） |  |  |  |  |
| 送信元 IF | source_if | IF 名 |  |  |  |  |
| VRF | vrf | 参照（vrfs.name） |  |  |  |  |
| 自動で取り直す時期（有効期間の %） | auto_enroll | 数（0〜100） |  |  |  |  |
| 取り直すときに鍵も作り直す | auto_enroll_regenerate | 有効・無効 |  |  |  |  |
| 署名のハッシュ | hash | 選択（md5、sha1、sha256、sha384、sha512） |  |  |  |  |
| 使い道 | usage | 文字。複数可 |  |  |  | ike・ssl-client・ssl-server など（機器の語） |

## 機種固有の設定

<a id="platform_lines"></a>内部名 `platform_lines`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| インタフェース | if_name | IF 名 |  | ○ |  | IF の下に書く行なら、その IF。空 = 機器全体の行 |
| かたまり | section | 文字 |  | ○ |  | この行が入るかたまりの最初の行（例: redundancy）。かたまりの中のかたまりは「 / 」でつなぐ。空 = いちばん上の行 |
| 設定の行 | line | 文字 | ○ | ○ |  | その機種・ソフトウェアだけの設定の行。機器の書き方のまま持ち、同じメーカーへはそのまま書く。別のメーカーへは書かずに知らせる |
| 行の中の秘密 | secret | 秘密の値 |  |  |  | 行の中の秘密の値（鍵・パスワード）。行の中では <secret-1>、<secret-2> … と書き、値はこの列に空白で区切って順に持つ。生成が行に戻して書く 画面とレポートでは伏せます |
| 書き方のメーカー | vendor | 文字 | ○ |  |  | この行の書き方のメーカーパックの ID（cisco_ios など） |
| 順番 | seq | 数（1〜） |  |  |  | コンフィグに書く順番（小さい順）。空の行は後ろ。コンフィグには出ない コンフィグには書きません |

## 経路の全体設定

<a id="routing_settings"></a>内部名 `routing_settings`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| マルチキャストを転送する | multicast_routing | 有効・無効 |  |  |  | 全体の経路表で IP マルチキャストを転送する。空 = 機器の既定（転送しない） |
| 送信元を決めたマルチキャスト（SSM）の範囲 | pim_ssm | 文字 |  |  |  | default = SSM の決まった範囲（232 で始まるアドレス）。ほかは範囲を言う標準 ACL の番号か名前。Cisco だけ |
| BFD のゆっくりの間隔（ミリ秒） | bfd_slow_timers | 数（1000〜30000） |  |  |  | エコーで確かめている間などに、BFD の制御パケットを送る間隔。空 = 機器の既定（1000）。Cisco だけ |
| 監視の計測の相手をする | sla_responder | 有効・無効 |  |  |  | ほかの機器の計測（IP SLA の UDP・TCP の計測）に答える。Cisco だけ |
| MPLS のラベル転送（機器全体） | mpls_ip | 有効・無効 |  |  |  | 無効 = 機器全体でラベル転送を止める。空 = 機器の既定（IF で有効にすれば動く）。Cisco だけ |
| ラベルを配るプロトコル | mpls_label_protocol | 選択（ldp、tdp） |  |  |  | 空 = 機器の既定。Cisco だけ |
| LDP のルータ ID にする IF | mpls_ldp_router_id_if | IF 名 |  |  |  | この IF のアドレスを LDP のルータ ID にする。Cisco だけ |
| LDP のルータ ID をすぐ切り替える | mpls_ldp_router_id_force | 有効・無効 |  |  |  | 「LDP のルータ ID にする IF」がある行にだけ書ける |
| マルチキャストを分散して転送する | multicast_distributed | 有効・無効 |  |  |  | マルチキャストの転送を、ラインカード（ハードウェア）で行う（Cisco の distributed）。「マルチキャストを転送する」がある行にだけ書ける。Cisco だけ |
| Auto-RP の知らせを通す | pim_autorp_listener | 有効・無効 |  |  |  | スパースモードの IF で、Auto-RP の 2 つの決まったグループだけをデンスモードのように流す。Cisco だけ |
| BSR に名乗り出る IF | pim_bsr_candidate_if | IF 名 |  |  |  | 集合点を配る機器（BSR）の候補になる。この IF のアドレスで名乗る |
| BSR のハッシュのマスク長 | pim_bsr_hash_mask | 数（0〜32） |  |  |  | 同じ集合点に寄せるグループの範囲。空 = 機器の既定（Cisco 0） |
| BSR の優先度 | pim_bsr_priority | 数（0〜255） |  |  |  | 大きいほど BSR に選ばれる。空 = 機器の既定（0） |
| 集合点に名乗り出る IF | pim_rp_candidate_if | IF 名 |  |  |  | BSR に、集合点（RP）の候補として名乗り出る。この IF のアドレスで名乗る |
| 名乗り出て受け持つグループ（ACL） | pim_rp_candidate_group_acl | 参照（acls.name） |  |  |  | 受け持つグループを言う標準 ACL。空 = 全部のグループ。Cisco の書き方 |
| 名乗り出て受け持つグループ（範囲） | pim_rp_candidate_group_prefix | IPv4 ネットワーク |  |  |  | 受け持つグループをプレフィックスで言う。空 = 全部のグループ。NEC IX の書き方 |
| 集合点の候補の優先度 | pim_rp_candidate_priority | 数（0〜255） |  |  |  | 小さいほど集合点に選ばれる。空 = 機器の既定 |
| Auto-RP で集合点を名乗る IF | pim_rp_announce_if | IF 名 |  |  |  | Auto-RP で、この IF のアドレスを集合点として知らせる。Cisco だけ |
| Auto-RP の名乗りの届く範囲（TTL） | pim_rp_announce_scope | 数（1〜255） |  |  |  | 「Auto-RP で集合点を名乗る IF」がある行に書く。Cisco だけ |
| Auto-RP で受け持つグループ（ACL） | pim_rp_announce_group_acl | 参照（acls.name） |  |  |  | 空 = 全部のグループ。Cisco だけ |
| Auto-RP で集合点を配る IF | pim_rp_discovery_if | IF 名 |  |  |  | Auto-RP の配り役（マッピングエージェント）になる。空で「配る範囲」があれば、IF を決めずに配る。Cisco だけ |
| Auto-RP の配る範囲（TTL） | pim_rp_discovery_scope | 数（1〜255） |  |  |  | 値があれば Auto-RP の配り役になる。Cisco だけ |
| MSDP で名乗る IF | msdp_originator_if | IF 名 |  |  |  | MSDP の送信元の知らせ（SA）に、この IF のアドレスを集合点として書く。Cisco だけ |
| LDP で明示のヌルラベルを配る | mpls_ldp_explicit_null | 有効・無効 |  |  |  | 直結の経路に、暗黙（implicit null）でなく明示のヌルラベルを配る。Cisco だけ |
| LDP のグレースフルリスタート | mpls_ldp_graceful_restart | 有効・無効 |  |  |  | 空 = 機器の既定（しない）。Cisco だけ |
| LDP のセッションを守る | mpls_ldp_session_protection | 有効・無効 |  |  |  | リンクが切れても、遠回りの経路で LDP のセッションを保つ。Cisco だけ |
| LDP とそろうまで IGP が待つ時間（ミリ秒） | mpls_ldp_igp_sync_holddown | 数（1〜2147483647） |  |  |  | 空 = 機器の既定（いつまでも待つ）。Cisco だけ |
| LDP のセッションの保持時間（秒） | mpls_ldp_holdtime | 数（15〜65535） |  |  |  | 空 = 機器の既定（180）。Cisco だけ |
| traceroute で MPLS の区間を見せない | mpls_ttl_hide | 選択（all、forwarded、local） |  |  |  | ラベルを付けるとき IP の TTL を写さない。all = すべて、forwarded = 中継する通信だけ、local = 機器が出す通信だけ。空 = 機器の既定（写す）。Cisco だけ |
| 送信元の木へ移る速さ（kbps） | pim_spt_threshold | 文字 |  |  |  | 受け手の側のルータが、集合点を通る木から送信元からの最短の木へ移る通信の速さ。数（kbps）か infinity（移らない）。空 = 機器の既定（すぐ移る）。Cisco だけ |
| 送信元の木へ移る速さを決めるグループ（ACL） | pim_spt_group_acl | 参照（acls.name） |  |  |  | 空 = 全部のグループ。前の列がある行だけ。Cisco だけ |
| 集合点への登録の送信元 IF | pim_register_source_if | IF 名 |  |  |  | 送信元の側のルータが集合点へ送る登録（Register）の送信元のアドレスを、この IF のアドレスにする。空 = 集合点へ出ていく IF のアドレス。Cisco だけ |
| 集合点への登録の送信の上限 | pim_register_rate_limit | 数（1〜2000000000） |  |  |  | IOS XE・IOS 15.0(1)M 以降は 1 秒あたりのビット数（8000 から）、それより前はパケット数。機器の書き方の数のまま持つ。空 = 上限なし。Cisco だけ |
| 集合点が受け付ける登録（ACL） | pim_accept_register_acl | 参照（acls.name） |  |  |  | 集合点が、この拡張 ACL に合う（送信元, グループ）の登録だけを受け付ける。空 = 全部。Cisco だけ |
| 参加を受け付ける集合点 | pim_accept_rps | 文字。複数可 |  |  |  | 「集合点のアドレス」か「auto-rp」（Auto-RP で知った集合点）。後ろに「:グループの ACL」を付けられる（例: 192.0.2.1:10）。並べた集合点あての参加（Join）だけを受け付ける。空 = 全部。Cisco だけ |
| IGMP で受け付けるグループの数の上限（機器全体） | igmp_limit | 数（1〜64000） |  |  |  | 端末の参加で作る状態の数の上限。空 = 上限なし。Cisco だけ |

## BGP VPN ネイバー

<a id="bgp_vpn_neighbors"></a>内部名 `bgp_vpn_neighbors`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 種類 | family | 選択（vpnv4、vpnv6） | ○ | ○ |  | vpnv4 = VRF の IPv4 の経路、vpnv6 = VRF の IPv6 の経路を、ラベルを付けて交換する |
| ネイバーアドレス | neighbor | IPv4 アドレス | ○ | ○ |  | BGP ネイバーの表の、VRF が空の行のアドレス。行があれば、そのネイバーと VPN の経路を交換する |
| 送るコミュニティ | send_community | 選択（standard、extended、both） |  |  |  | standard = コミュニティ、extended = 拡張コミュニティ（ルートターゲット）、both = 両方 |
| ネクストホップを自分にする | next_hop_self | 有効・無効 |  |  |  |  |
| ルートリフレクタのクライアント | route_reflector_client | 有効・無効 |  |  |  |  |
| 受信の経路制御 | filter_in | 文字 |  |  |  | 経路制御の方針の名前 |
| 送信の経路制御 | filter_out | 文字 |  |  |  | 経路制御の方針の名前 |

## 拡張コミュニティのリスト

<a id="extcommunity_lists"></a>内部名 `extcommunity_lists`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 名前 | name | 文字 | ○ | ○ |  | 番号も名前として持つ |
| 順番 | seq | 数 | ○ | ○ |  | 書いた順に 10 刻みで振る。行どうしは、どれかに合えばよい |
| 動作 | action | 選択（permit、deny） | ○ |  |  |  |
| 種類 | type | 選択（standard、expanded） | ○ |  |  | standard = ルートターゲットなどを並べる。expanded = 正規表現 |
| ルートターゲット | rt | 文字。複数可 |  |  |  | standard の行。64496:100 の形 |
| Site of Origin | soo | 文字。複数可 |  |  |  | standard の行。64496:100 の形 |
| 正規表現 | regex | 文字 |  |  |  | expanded の行 |

## EIGRP メトリックの上乗せ

<a id="eigrp_offsets"></a>内部名 `eigrp_offsets`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 種類 | family | 選択（ipv4、ipv6） | ○ | ○ |  | ipv4 = EIGRP、ipv6 = EIGRP for IPv6 |
| VRF | vrf | 参照（vrfs.name） |  | ○ |  | 空 = 全体の経路表 |
| 向き | direction | 選択（in、out） | ○ | ○ |  | in = 受けた経路、out = 送る経路 |
| IF 名 | if_name | IF 名 |  | ○ |  | 空 = 全部の IF |
| 対象の経路（ACL） | acl | 文字 | ○ |  |  | 標準 ACL の番号か名前。0 = 全部の経路 |
| 足すメトリック | offset | 数（0〜2147483647） | ○ |  |  |  |

## EIGRP 集約経路のメトリック

<a id="eigrp_summary_metrics"></a>内部名 `eigrp_summary_metrics`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 種類 | family | 選択（ipv4） | ○ | ○ |  | ipv4 = EIGRP（名前付きの書き方だけ） |
| VRF | vrf | 参照（vrfs.name） |  | ○ |  | 空 = 全体の経路表 |
| 集約経路 | prefix | IPv4 ネットワーク | ○ | ○ |  |  |
| 帯域（kbps） | bandwidth | 数（0〜4294967295） |  |  |  | 帯域・遅延・信頼性・負荷・MTU の 5 つは組で書く |
| 遅延（10 マイクロ秒） | delay | 数（0〜4294967295） |  |  |  |  |
| 信頼性 | reliability | 数（0〜255） |  |  |  |  |
| 負荷 | load | 数（0〜255） |  |  |  |  |
| MTU | mtu | 数（0〜65535） |  |  |  |  |
| 優先度（distance） | distance | 数（1〜255） |  |  |  |  |

## BFD の直結でない相手

<a id="bfd_maps"></a>内部名 `bfd_maps`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| VRF | vrf | 参照（vrfs.name） |  | ○ |  | 空 = 全体の経路表 |
| 相手の範囲 | destination | IPv4 ネットワーク | ○ | ○ |  |  |
| 自分の範囲 | source | IPv4 ネットワーク | ○ | ○ |  |  |
| ひな形 | template | 参照（bfd_templates.name） | ○ |  |  | 「直結でない相手」が有効の BFD のひな形 |

## マルチキャストの集合点（RP）

<a id="pim_rps"></a>内部名 `pim_rps`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| VRF | vrf | 参照（vrfs.name） |  | ○ |  | 空 = 全体の経路表 |
| RP のアドレス | address | IPv4 アドレス | ○ | ○ |  |  |
| 受け持つグループ（ACL） | group_acl | 参照（acls.name） |  |  |  | この RP を使うグループを言う標準 ACL。空 = 全部のグループ |
| 自動で知った RP より優先する | override | 有効・無効 |  |  |  | Auto-RP・BSR で知った RP より、この行を使う。Cisco だけ |
| 受け持つグループ（範囲） | group_prefix | IPv4 ネットワーク |  |  |  | この RP を使うグループをプレフィックスで言う。NEC IX の書き方（Cisco は「受け持つグループ（ACL）」） |

## マルチキャストの静的な経路

<a id="multicast_routes"></a>内部名 `multicast_routes`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 送信元の範囲 | source | IPv4 ネットワーク | ○ | ○ |  | この範囲から来るマルチキャストを、下の向きから受けたものとして扱う（RPF の確かめに使う。ユニキャストの経路表より先に見る） |
| 受ける相手のアドレス | rpf_address | IPv4 アドレス |  |  |  | 「受ける IF」とどちらか 1 つ |
| 受ける IF | rpf_if | IF 名 |  |  |  | 「受ける相手のアドレス」とどちらか 1 つ |
| 優先度（distance） | distance | 数（0〜255） |  |  |  | 空 = 機器の既定（0） |

## MSDP の相手

<a id="msdp_peers"></a>内部名 `msdp_peers`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 相手のアドレス | peer | IPv4 アドレス | ○ | ○ |  | ほかのドメインの集合点と、マルチキャストの送信元を知らせ合う（MSDP）。Cisco だけ |
| 接続の送信元 IF | connect_source | IF 名 |  |  |  | TCP の接続に使う自分のアドレスの IF |
| 相手の AS 番号 | remote_as | 数（1〜4294967295） |  |  |  |  |
| 説明 | description | 文字 |  |  |  |  |
| メッシュグループ | mesh_group | 文字 |  |  |  | 同じ名前の相手どうしは、知らせを互いに送り直さない |
| 受ける知らせのフィルタ（ACL） | sa_filter_in | 参照（acls.name） |  |  |  | この相手から受ける送信元の知らせ（SA）を ACL で絞る |
| 送る知らせのフィルタ（ACL） | sa_filter_out | 参照（acls.name） |  |  |  | この相手へ送る送信元の知らせ（SA）を ACL で絞る |

## スイッチの QoS の対応表

<a id="switch_qos_maps"></a>内部名 `switch_qos_maps`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 対応表 | kind | 選択（cos_dscp、prec_dscp、dscp_cos、policed_dscp、dscp_mutation、in_cos_queue、in_dscp_queue、out_cos_queue、out_dscp_queue） | ○ | ○ |  | cos_dscp = CoS から機器の中の DSCP へ、prec_dscp = precedence から DSCP へ、dscp_cos = DSCP から送るときの CoS へ、policed_dscp = 上限を超えた DSCP を付け直す、dscp_mutation = DSCP を別の DSCP に付け替える（名前ごと。ポートが選ぶ）、in_… / out_… = その印の通信を入れる受信・出力の待ち行列 |
| 表の名前 | map_name | 文字 |  | ○ |  | dscp_mutation だけ。ほかは空 |
| 元の値 | from_value | 数（0〜63） | ○ | ○ |  | CoS・precedence は 0〜7、DSCP は 0〜63 |
| 行き先 | to_value | 数（0〜63） | ○ |  |  | 付ける値（DSCP・CoS）か、入れる待ち行列の番号（1 から） |
| 捨て始める段 | threshold | 数（1〜3） |  |  |  | 待ち行列の対応だけ。混んだとき、段の小さい通信から捨てる（段ごとの割合は「スイッチの QoS の待ち行列」）。空 = 機器の既定 |

## スイッチの QoS の待ち行列

<a id="switch_qos_queues"></a>内部名 `switch_qos_queues`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| 向き | direction | 選択（input、output） | ○ | ○ |  | input = 受信の待ち行列（機器に 1 組・2 つ）、output = 出力の待ち行列の組（ポートが組を選ぶ。1 組に 4 つ） |
| 待ち行列の組 | queue_set | 数（1〜2） |  | ○ |  | 出力だけ。受信は空 |
| 待ち行列 | queue | 数（1〜4） | ○ | ○ |  |  |
| バッファの割合（%） | buffer_percent | 数（0〜100） |  |  |  | 組の待ち行列のすべてにそろえて書く |
| 捨て始める段 1（%） | drop1_percent | 数（1〜3200） |  |  |  | 待ち行列のバッファに対する割合。段 2 と組で書く |
| 捨て始める段 2（%） | drop2_percent | 数（1〜3200） |  |  |  |  |
| 確保するバッファ（%） | reserved_percent | 数（1〜100） |  |  |  | 出力だけ。段 1・2・最大と組で書く |
| 使えるバッファの最大（%） | max_percent | 数（1〜3200） |  |  |  | 出力だけ |
| 帯域の比 | weight | 数（1〜100） |  |  |  | 受信だけ。2 つの待ち行列にそろえて書く |
| 優先の帯域（%） | priority_percent | 数（0〜40） |  |  |  | 受信だけ。値のある待ち行列を優先して送る（1 つだけ）。0 = 優先の待ち行列を使わない |

## スイッチの QoS（ポート）

<a id="switch_qos_ports"></a>内部名 `switch_qos_ports`

| 見出し | 内部名 | 型 | 必 | キー | 明示 | 説明 |
|---|---|---|---|---|---|---|
| 機器 | device | 参照（devices.hostname） | ○ | ○ |  | ホスト名。* は全機器、@グループ名 はそのグループの機器 |
| IF 名 | if_name | IF 名 | ○ | ○ |  | スイッチのポート（L2・L3） |
| 信頼する印 | trust | 選択（cos、dscp、precedence） |  |  |  | 受けたフレーム・パケットのどの印をそのまま使うか。空 = 信頼しない（既定の CoS にする） |
| 電話がつながっているときだけ信頼する | trust_phone | 有効・無効 |  |  |  | CDP で IP 電話が見えるときだけ「信頼する印」を使う |
| 印の無いフレームの CoS | default_cos | 数（0〜7） |  |  |  | タグの無いフレームと、信頼しないポートで使う CoS。空 = 0 |
| すべてのフレームを既定の CoS にする | cos_override | 有効・無効 |  |  |  | 信頼の設定より優先して、受けたすべてのフレームを「印の無いフレームの CoS」にする |
| VLAN の IF の QoS を使う | vlan_based | 有効・無効 |  |  |  | このポートの通信に、VLAN の IF に当てた QoS のポリシーを使う（ポートのポリシーは外れる） |
| DSCP の付け替えの表 | dscp_mutation | 文字 |  |  |  | 「スイッチの QoS の対応表」の dscp_mutation の表の名前。DSCP を信頼するポートで使う |
| 出力の待ち行列の組 | queue_set | 数（1〜2） |  |  |  | 空 = 1 |
| 帯域の比（待ち行列 1） | share1 | 数（1〜255） |  |  |  | 出力の待ち行列で帯域を分け合う比。4 つそろえて書く。空 = 機器の既定 |
| 帯域の比（待ち行列 2） | share2 | 数（1〜255） |  |  |  |  |
| 帯域の比（待ち行列 3） | share3 | 数（1〜255） |  |  |  |  |
| 帯域の比（待ち行列 4） | share4 | 数（1〜255） |  |  |  |  |
| 帯域の上限（待ち行列 1。1/値） | shape1 | 数（0〜65535） |  |  |  | ポートの速さの 1/値 を上限にする。0 = 上限なし（比で分け合う）。4 つそろえて書く |
| 帯域の上限（待ち行列 2。1/値） | shape2 | 数（0〜65535） |  |  |  |  |
| 帯域の上限（待ち行列 3。1/値） | shape3 | 数（0〜65535） |  |  |  |  |
| 帯域の上限（待ち行列 4。1/値） | shape4 | 数（0〜65535） |  |  |  |  |
| 待ち行列 1 を優先して送る | priority_queue | 有効・無効 |  |  |  | 出力の待ち行列 1 を、空になるまでほかより先に送る（待ち行列 1 の比・上限は使われない） |
| 出力の上限（ポートの速さの %） | limit_percent | 数（10〜90） |  |  |  | 空 = 上限なし（100 %） |
| 帯域の上限（待ち行列 1。bps） | shape_bps1 | 数（8000〜） |  |  |  | 待ち行列ごとの上限を速さで持つ（NEC QX の qos gts）。空 = 上限なし |
| 帯域の上限（待ち行列 2。bps） | shape_bps2 | 数（8000〜） |  |  |  |  |
| 帯域の上限（待ち行列 3。bps） | shape_bps3 | 数（8000〜） |  |  |  |  |
| 帯域の上限（待ち行列 4。bps） | shape_bps4 | 数（8000〜） |  |  |  |  |
| 上限の元になる速さ（Mbps） | speed_basis | 数（1〜） |  |  |  | 出力の上限（%）・帯域の上限（1/値）を別のメーカーで速さにするときのポートの速さ。取り込みが元の IF の種類から入れる。生成には使わない コンフィグには書きません |
