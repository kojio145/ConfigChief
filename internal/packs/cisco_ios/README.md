# Cisco IOS / IOS-XE パック（cisco_ios）

Cisco IOS 15 M&T と IOS-XE 16・17 の running-config を読み取り、設計データからコンフィグを生成するための決まりです。ルータのほか、ルータ内蔵のスイッチポートと Catalyst 系のスイッチ本体の VLAN・スイッチの行も扱います（「VLAN とスイッチ」の節）。

- 版: 0.2.0
- 読める行と入る表は「対応一覧」、書き方は「コンフィグの生成」の節です。「対応一覧」の表は、どれも生成できます
- **実機の出力では確かめていません**。構文はすべて下の公開資料で確かめたものです。画面に出る語の順番や大文字・小文字は、資料の出力例で見た範囲にとどまります

## 参照した資料

どれも Cisco の公開ページで、2026-11-14 から 2026-11-21 の間に読みました。

### 技術別のコマンドリファレンス

IOS 15 M&T と IOS-XE のルータで共通のものです。右の列は、章ごとの PDF で読み直した所と、そこで確かめた行です（かっこの中の日付は、その章の最終更新）。

| 資料の名前 | 最終更新 | 章ごとに読んだ所 |
|---|---|---|
| Cisco IOS Interface and Hardware Component Command Reference | 2023-10-05 | `tunnel destination`、`tunnel mode`、`tunnel source`、`tunnel vrf`。章「squelch through system jumbomtu」（`switchport private-vlan host-association <プライマリ> <セカンダリ>`・`switchport private-vlan mapping`。2026-12-01 に読みました）。`tunnel mode` の語の一覧（EtherIP がないこと）は、検索結果に出た要約だけで見ました（章の本文は開けませんでした） |
| Cisco IOS IP Addressing Services Command Reference | 2018-01-11 | `ip dhcp snooping`、`ip nhrp …`（DMVPN を表にしないと決めるために読みました）。`ip name-server [vrf <VRF>] <アドレス> …` は、検索結果に出た要約だけで見ました。章「ip dhcp-client network-discovery through ip nat sip-sbc」（2018-01-11。`ip name-server` に IPv6 のアドレスを書ける） |
| Cisco IOS IP Application Services Command Reference | 2020-04-26 | 章「threshold metric through track timer」（2011-07-19。`track ip sla` の `state`・`reachability`、`track ip route`、`track list boolean`。回線監視の置き換えにも使いました）、章「ip tcp adjust-mss through ipv6 tcp adjust-mss」。同じ章の `track ip route` の `ipv6` の形（`track <番号> ipv6 route <プレフィックス> reachability`） |
| Cisco IOS IP Routing: Protocol-Independent Command Reference | 2018-04-22 | 章「A through R」「S through T」（ルートマップ、ポリシールーティング、`ip route` の `tag`・`permanent`） |
| Cisco IOS Terminal Services Command Reference | 控えていません | 章「absolute-timeout through rxspeed」の `line`（構文 `line [aux \| console \| tty \| vty] line-number [ending-line-number]`、「The router has five virtual terminal lines by default」、例の `line vty 0 99` と `no line vty 5`） |
| Cisco IOS IP Routing: EIGRP Command Reference | 控えていません | 3 章とも（章「A through H」「I through R」「S through V」の PDF。2026-12-02 に読みました）。下の「EIGRP」の節 |
| Cisco IOS IP Routing: OSPF Command Reference | 2024-04-30 | 3 章とも。章「ip ospf fast-reroute per-prefix through R」（2014-10-08。`log-adjacency-changes`） |
| Cisco IOS IP Routing: BGP Command Reference | 2019-11-21 | 章「A through B」「C through I」「M through N」「O through show bgp」「show ip through Z」（ルートマップ・AS パスのリスト・コミュニティのリスト、`neighbor … send-community`。章「M through N」は、`neighbor activate` と `address-family ipv6` の例にも使いました） |
| Cisco IOS First Hop Redundancy Protocols Command Reference | 2020-06-21 | 章「A through I」（`fhrp version vrrp v3`: 「When VRRPv3 is in use, VRRPv2 is unavailable」）、章「Standby arp gratuitous through track vrrp」（`track (VRRP)`: `track <番号> [decrement <数>]`。VRRP の版 3 のグループの下）、章「VRRP authentication through VRRS mac-address」（古い形の `vrrp <グループ> timers advertise`。2026-11-21 に読みました） |
| Cisco IOS IP SLAs Command Reference | 2018-02-25 | `icmp-echo`（宛先は IPv4・IPv6 のアドレスか名前。`source-ip` に IPv6 を書けるかは書かれていません） |
| Cisco IOS Security Command Reference: Commands A to C | 2021-01-11 | `access-list (IP extended)` の項（ICMP・ポート・precedence・ToS の名前の一覧）。章「crypto aaa attribute list through crypto ipsec transform-set」「crypto isakmp aggressive-mode disable through crypto mib topn」（`crypto ipsec transform-set` の語の表（`esp-gcm`）、`crypto ipsec nat-transparency`、`crypto ipsec df-bit`、`crypto ipsec security-association …`、`crypto isakmp aggressive-mode disable`、`crypto isakmp invalid-spi-recovery`、`crypto isakmp identity`、`crypto isakmp key`、`crypto keyring`、`crypto isakmp profile`、`crypto ikev2 policy`・`proposal`（値の並び）、`crypto gdoi group`、`crypto map`） |
| 同 Commands D to L | 2019-12-17 | 章「database archive through dns」（`deny`・`deny (IP)`: ポートの名前と番号、ToS の名前と番号、TCP のフラグ）。`interface virtual-template`、`identity local`、`ivrf`、`keyring`、`key config-key password-encryption` |
| 同 Commands M to R | 2013-01-11 〜 2014-08-27 | 章「pac key through port-misuse」（`permit`: precedence・ToS の名前と番号）。`match identity`、`match (IKEv2 profile)`、`match (IKEv2 policy)`、`mode (IPSec)`（章「mitigation through outgoing」。2026-12-01 に読みました: 既定は tunnel、「This change applies only to the transform set just defined」）、`pre-shared-key`、`password encryption aes`、`proposal`、`ppp authentication`・`ppp authentication ms-chap-v2` |
| 同 Commands S to Z | 2024-08-28（章の PDF には、版の表記がないものがあります） | 章「sa ipsec through sessions maximum」（`service password-encryption`）、「set aggressive-mode client-endpoint through show content-scan」、「traffic-export through zone security」（`username` の `password <種別> <値>`）。`set nat demux`、`set peer (IPsec)`、`set transform-set`（6 つまで）、`set security-association idle-time`、`tunnel protection`、`tunnel protection ipsec policy`、`virtual-template (IKEv2 profile)`、`vrf (isakmp profile)` |
| Cisco IOS SNMP Support Command Reference | 2017-11-13 | 章「snmp-server engineID local through snmp trap link-status」（2017-11-13。`snmp-server host` の宛先は IPv4 か IPv6 のアドレス） |
| Cisco IOS Basic System Management Command Reference | 2019-12-13 | 章「A through M Commands」（`absolute`）・「N through T Commands」（`show time-range` の出力例）（2020-06-10）。章「N through T Commands」（2011-07-20。`ntp server [vrf <VRF>] <IPv4 アドレス>\|<IPv6 アドレス>`） |
| Cisco IOS Configuration Fundamentals Command Reference | 2011-09-28 | 章「A through B」（`banner exec`・`banner login`・`banner motd`）、「R through setup」（`service timestamps`）、「monitor event-trace through Q」（`periodic`）。`errdisable recovery`（2019-12-16） |
| Cisco IOS Embedded Syslog Manager Command Reference | 2017-09-06 | 「A through Z Commands」（2011-07-27。`logging host ipv6 <アドレス>`。IPv6 の形に VRF はない） |
| Cisco IOS Broadband Access Aggregation and DSL Command Reference | 2020-06-09 | `bba-group pppoe`、`pppoe enable [group <名前>]`、`pppoe-client dial-pool-number` の後ろの語 |
| Cisco IOS Multiprotocol Label Switching Command Reference | 2020-06-10 | — |
| Cisco IOS Dial Technologies Command Reference | 2017-09-20 | `peer default ip address`、`ppp ipcp dns`、`ip local pool` |
| Cisco IOS Terminal Services Command Reference | 2016-07-29 | — |
| Cisco IOS IPv6 Command Reference | 2019-12-13 | 章「a to clear ipv6 mld」「d to im」「ipv6 a to ipv6 g」「ipv6 mo to ipv6 ospf da」「ipv6 ospf de to ipv6 sp」「ipv6 su to m」「n to re」「ro to show bgp la」「sn to v」。章「ipv6 ospf de to ipv6 sp」（`ipv6 ospf encryption`: SPI は 256〜4294967295）、「ipv6 su to m」（`match ipv6 next-hop prefix-list`） |
| Cisco IOS Quality of Service Solutions Command Reference | 控えていません | 章「match access-group through mls ip pbr」（`match class-map`・`match cos`・`match input-interface`・`match not`・`match protocol`）、qos-n1 の章（`police` の 1 つの速さ・2 つの速さ・percent の形と動作の語）、qos-q1 の章（`queue-limit` の単位、`random-detect`）、qos-s1 の章（`set cos`・`set qos-group`・`shape` の average・peak・percent）。`match qos-group <0〜99>` は、検索結果に出た要約だけで見ました |
| Cisco IOS Wide-Area Networking Command Reference | 2015-04-05 | L2TPv3 の `l2tp-class`・`pseudowire-class`・`xconnect` と、その下の行 |
| Cisco IOS VPDN Command Reference | 2019-12-16 | `vpdn enable`・`vpdn-group` と、その下の行 |
| Cisco IOS LAN Switching Command Reference | 2020-06-15 | `encapsulation dot1q`（`second-dot1q` も）、`vlan`、`spanning-tree`。`mac-address-table aging-time` の古い書き方と `vlan internal allocation policy`（2014-11-25） |
| Cisco IOS Bridging Command Reference と、Configuring Transparent Bridging（Bridging and IBM Networking Configuration Guide） | 2009-12 ／ 2007-09-09 | `bridge <番号> protocol`・`priority`、IF の下の `bridge-group` の語 |
| Cisco IOS Cisco Discovery Protocol Command Reference | 2011-09-28 | ルータの `cdp run`・`cdp enable`・`cdp timer`・`cdp holdtime` |

### 設定ガイド・技術資料

| 資料の名前 | 最終更新 | 使った所 |
|---|---|---|
| MPLS VPN VRF CLI for IPv4 and IPv6 VPNs（MPLS: Layer 3 VPNs Configuration Guide, Cisco IOS Release 15M&T） | 版の表記なし | — |
| Using the Cisco IOS Command-Line Interface（Configuration Fundamentals Configuration Guide, Cisco IOS Release 15.1S） | 版の表記なし | 端末ログの形だけに使いました |
| Controlling Switch Access with Passwords and Privilege Levels（Security Configuration Guide, Cisco IOS XE 17.10.x） | 版の表記なし | ハッシュの種別の番号だけに使いました |
| Troubleshoot Border Gateway Protocol Routes that Do Not Advertise（Cisco の技術資料。Document ID 19345） | 2023-08-07 | `mask` のない BGP の `network` の扱い |
| Cisco IOS XE Catalyst SD-WAN Qualified Command Reference Guide の章「BGP Commands」 | 2026-10-19 | `neighbor password [type] string` の種類 7 |
| CLI Book 1: Cisco Secure Firewall ASA Series General Operations CLI Configuration Guide, 9.23 の章「Addresses, Protocols, and Ports」（表「TCP and UDP Ports」） | 2026-10-26 | **別の製品の資料**で、UDP のポートの名前の番号だけに使いました（IOS のコマンドリファレンスは、UDP の名前を番号なしで並べています） |
| Mapping of Address and Port Using Encapsulation（IP Addressing Configuration Guide, Cisco IOS XE 17.x）と、同じ名前の章（IP Addressing: NAT Configuration Guide, Cisco IOS Release 15M&T。2015-11-23） | 2022-11-15 | MAP-E を表にしない判断だけに使いました（2 つの版の書き方が食い違っています） |
| VRRPv3 Protocol Support（Network Services Configuration Guide, Cisco IOS XE 17.x） | 版の表記なし | VRRP の版 3 の手順と例（`vrrp <グループ> address-family ipv4\|ipv6`、`address <アドレス> primary\|secondary`、`priority`、`preempt delay minimum`、`no preempt`、`timers advertise <ミリ秒>`（100〜40000）、`vrrpv2`、`exit-vrrp`）、既定値（優先度 100・切り戻し有効・1000 ミリ秒）、「VRRPv3 protocol does not support authentication」、IPv6 のグループにリンクローカルの primary が要ること。2026-11-21 に読みました |
| IPv6 Routing: OSPFv3 Authentication Support with IPsec（IP Routing: OSPF Configuration Guide） | 2026-10-14 | `ipv6 ospf authentication` と `area … authentication` の構文と例 |
| Layer 2 Tunneling Protocol Version 3（LAN and WAN Configuration Guide, Cisco IOS XE 17.x） | 版の表記なし | L2TPv3 の手順の構文と設定例 |
| Configuring NAS-Initiated Dial-In VPDN Tunneling（VPDN Configuration Guide, Cisco IOS XE 16） | 2016-02-09 | LAC・LNS の手順の構文と設定例 |
| Quality of Service Configuration Guide, Cisco IOS XE 17.x の章「Queue Limits and WRED」 | 控えていません | `random-detect precedence-based` の語、`queue-limit` と `random-detect` を同じクラスに書いた例。2026-12-01 に読みました |
| IEEE 802.1Q-in-Q VLAN Tag Termination（LAN and WAN Configuration Guide, Cisco IOS XE 17.x） | 版の表記なし | 二重タグ（`encapsulation dot1q … second-dot1q`） |
| Configuring Internet Key Exchange Version 2 and FlexVPN Site-to-Site（FlexVPN and Internet Key Exchange Version 2 Configuration Guide, Cisco IOS XE Fuji 16.7.x） | 版の表記なし | IKEv2 の手順と設定例 |
| FlexVPN and Internet Key Exchange Version 2 Configuration Guide, Cisco IOS XE Gibraltar 16.12.x | 版の表記なし | IKEv2 の仮想テンプレートの例、`match fvrf`・`ivrf` の説明 |
| Appendix: IKEv2 and Legacy VPNs（Security and VPN Configuration Guide, Cisco IOS XE 17.x） | 版の表記なし | クリプトマップと動的なマップに `set ikev2-profile` を書いた例だけに使いました |
| Security and VPN Configuration Guide, Cisco IOS XE 17.x「IPv6 Virtual Tunnel Interface」「Session Initiation Protocol Triggered VPN」 | 2021-01-11 | IPv6 の例の食い違い、`nat force-encap` |
| Security for VPNs with IPsec Configuration Guide, Cisco IOS XE 16「IPsec Virtual Tunnel Interfaces」 | 2016-02-16 | 仮想テンプレートの設定例、VRF を仮想テンプレート・ISAKMP プロファイルに書いた例 |
| Internet Key Exchange for IPsec VPNs Configuration Guide, Cisco IOS XE 16「VRF-Aware IPsec」 | 2016-02-16 | キーリング・ISAKMP プロファイル・クリプトマップの例 |
| Security for VPNs with IPsec Configuration Guide, Cisco IOS XE Everest 16.6 | 版の表記なし | トランスフォームの語の表（GCM の決まり。SHA-2 の ESP の語は、この表にありません） |
| L2TP IPsec Support for NAT and PAT Windows Clients（Security for VPNs with IPsec Configuration Guide, Cisco IOS Release 15M&T） | 版の表記なし | L2TP/IPsec の受け口の設定例（トランスポートモードのトランスフォームセット・動的なクリプトマップ・`set nat demux`） |
| Migration from IPsec Static Crypto Maps and Dynamic Crypto Map to IPsec Virtual Tunnel Interface – Cisco IOS XE（White paper） | 2021 | 設定例の `esp-sha256-hmac`、IPsec プロファイルの下の `set isakmp-profile` |
| Configure a Multi-SA Virtual Tunnel Interface on a Cisco IOS XE Router（Document ID 214728） | 2022-07-22 | トンネル IF の `tunnel protection ipsec policy ipv4 <リスト>` の設定例 |
| Cisco cBR Converged Broadband Routers Layer 2 and Layer 3 VPN Configuration Guide for Cisco IOS XE Bengaluru 17.6.x「IPsec Security Support」 | 版の表記なし | `crypto ipsec transform-set <名前> esp-aes esp-sha256-hmac` の手順の行 |
| Cisco IOS XE Catalyst SD-WAN Qualified Command Reference Guide「Crypto Commands」 | 版の表記なし（2026-12-01 に読みました） | `set pfs` の構文の行（`group21`・`group24`。コマンドリファレンス S to Z の `set pfs` は `group20` までです）。IKEv2 のキーリングの `peer` に `hostname` と `address` を並べた例 |
| Security for VPNs with IPsec Configuration Guide, Cisco IOS XE Gibraltar 16.11.x「Configuring Security for VPNs with IPsec」 | 版の表記なし（2026-12-01 に読みました） | 手順の `set pfs [group1｜group14｜group15｜group16｜group19｜group2｜group20｜group24｜group5]`、「Applying Crypto Map Sets to Interfaces」（`crypto map <名前> local-address <IF>`: 予備のインタフェースが同じマップを使う形） |
| Cisco の「Network as Code」のデータモデルのページ（IOS-XE の crypto） | 版の表記なし | トランスフォームセットの ESP の認証の選択肢（`esp-sha384-hmac`・`esp-sha512-hmac`）。**この 2 語は、コマンドリファレンスの語の表にはありません**（「確かめていないこと」の IPsec） |

### Catalyst 系のスイッチと、内蔵スイッチ付きのルータ

| 資料の名前 | 最終更新 | 使った所 |
|---|---|---|
| Command Reference, Cisco IOS XE 17.12.x（Catalyst 系のスイッチ。Interface and Hardware・Layer 2/3・VLAN・Security・Network Management・Stack Manager and High Availability の章） | 2023-07-28 | `vlan` の並び・`state`・`private-vlan`、`switchport trunk allowed vlan` の語、`switchport port-security mac-address`・`aging`、`storm-control`、`spanning-tree guard`・`cost`・`port-priority`・`link-type`・`bpdufilter`・`loopguard`・`pathcost`・`mst`、`channel-group … non-silent`・`channel-protocol`・`port-channel load-balance`・`lacp`、`speed`、`vtp`、`switch … priority`・`renumber`、`errdisable`、`monitor session`、`lldp` |
| VLAN / Layer 2 / IP Routing / Security / Network Management / Interface and Hardware / System Management / IP Addressing / Stacking and High Availability Configuration Guide, Cisco IOS XE 17.12.x（Catalyst 系のスイッチ） | 2023-07-28 | VLAN・トランク・音声 VLAN・スパニングツリーの追加機能・IP ルーティング、スパニングツリーの優先度の刻み、MST、プライベート VLAN、UDLD、LLDP、CDP、DHCP スヌーピング、ARP 検査、SPAN、保護ポート、MAC アドレステーブル、システム MTU |
| Layer 2 Configuration Guide, Cisco IOS XE 17.9.x（Catalyst 系のスイッチ。Optional Spanning-Tree Features） | 2022-07-29 | PortFast の `edge` の語の出方だけに使いました |
| ルータに差すレイヤ 2 のスイッチモジュールの設定ガイド（Layer 2 Gigabit EtherSwitch の Configuration Guide） | 2017-12-21 | ルータ内蔵のスイッチポートの行の並び |
| 内蔵スイッチ付きの小型ルータのソフトウェア設定ガイド: Cisco 800 Series Integrated Services Routers Software Configuration Guide（Product Overview、Basic Router Configuration、Configuring Ethernet Switches、Configuring a LAN with DHCP and VLANs の章）と、Cisco 1000 Series Integrated Services Router Software Configuration Guide（Configure ethernet switch ports、Basic Router Configuration の章） | 2016-12-30 / 2026-04-28 | ポートの名前・既定の設定・VLAN の作り方・設定例 |

## 確かめた機種と版

- 実機: なし
- 資料: 上のコマンドリファレンスは版を分けていません。IOS-XE 16 にも当てはまると明記したページは見つかっていません
- Catalyst 系のスイッチは、別系統のコマンドリファレンス（上の「Catalyst 系のスイッチと、内蔵スイッチ付きのルータ」）で確かめた、「VLAN とスイッチ」の節の行だけを扱います

## 別メーカーと組むとき・書き換えるときに効く、この機種の動き

チェックの指摘と直し方は、メーカーの名前を出さずに書いてあります。メーカーごとの話は、ここにまとめます（資料で確かめたことだけ。くわしくは各節）。

| 話 | この機種では | 関わるチェック |
|---|---|---|
| 「RA を送る」が空のとき | 何も書きません。資料では、`ipv6 nd ra suppress [all]` の既定は「Ethernet と FDDI の IF では RA を自動で送り、ほかの種類の IF では送らない」です（IPv6 Command Reference の `ipv6 nd ra suppress` の Command Default。2026-12-01 に読みました）。空のまま、RA を送る行を書かないと送らないメーカーへ書き換えると、RA が止まります。send か off を書いておくと、どのメーカーでも同じ動きになります | V-269 |
| L2TP（LNS）の「受け口の IF」 | `Virtual-Template<番号>` を 1 つ書きます（ほかの名前・2 つ以上は止まります。「コンフィグの生成」の「L2TP」） | V-241 |
| VRRP の版（IPv4） | 版 3 は `fhrp version vrrp v3` で、資料に「When VRRPv3 is in use, VRRPv2 is unavailable」とあります。版 3 のグループが版 2 の相手と話すには、グループの行の「版 2 の相手とも話す」（`vrrpv2`）を有効にします。IPv6 の VRRP は版 3 の形でだけ書けます（「コンフィグの生成」の「VRRP の版 3」） | V-291・X-405 |
| ネイバーの「コミュニティを送る」 | `neighbor … send-community` がないと、コミュニティを相手に送りません。送信の方針がコミュニティを付けるのに、この列が有効でないときは知らせます（G-614。「経路制御の方針」） | X-362 |
| L2 延伸（L2TPv3）・IPv6 の BGP | どちらも書けます（「対応一覧」の「L2TP」、「IPv6」の節）。相手の機器が書けないメーカーのときは、方式や設計を決め直すことになります | X-371・X-398 |

## 対応一覧

取り込める行と、入る表の一覧です。ここにある表は、どれも生成できます（決まりは「コンフィグの生成」の節）。読み方の細かい決まりは「読み方の決まり」の節です。

見本は `tests/import/`（取り込み）と `tests/render/`（生成）のフォルダにあります。`_adapt`・`_failed`・`_unused` の付いたフォルダは、置き換え・止まる場合・使われなかった値の見本です。

設計データの表のうち、SNMP ユーザ（snmp_users）とログの対象ごとの重要度（log_subsystems）は、このパックが読まず、書かない表です（値があれば G-602 で知らせます）。

### 機器の基本

| 分野 | 読める行 | 入る表 |
|---|---|---|
| 機器全体 | `hostname`、`ip domain name` / `ip domain-name`、`ip name-server <アドレス>`、`clock timezone`、`enable secret`、`snmp-server location` / `contact` | devices |
| 時刻の付け方 | `service timestamps log\|debug uptime`、`service timestamps log\|debug datetime [msec] [localtime] [show-timezone] [year]` | devices の「ログの時刻の付け方」「ログの時刻に足すもの」「デバッグの時刻の付け方」「デバッグの時刻に足すもの」 |
| パスワードの暗号化 | `service password-encryption`、`no service password-encryption` | devices の「パスワードを暗号化して保存」 |
| 機器内のログ | `logging buffered [<バイト>] [<重要度>]`、`no logging buffered` | devices の「機器内にログを溜める」「機器内ログの大きさ」「ログに残す重要度」 |
| コンソール | `line con 0` の下の `exec-timeout <分> [<秒>]`、`logging synchronous`、`login authentication <リスト>`（ほかの行は「読めなかった」のままです） | devices の「コンソールの無操作切断（分）」「（秒の端数）」「コンソールでログと入力を分ける」「コンソールの AAA のリスト」 |
| バナー | `banner motd`、`banner login`、`banner exec` | devices の「バナー（接続したとき）」「バナー」「バナー（ログインの後）」 |
| DNS サーバの VRF | `ip name-server vrf <VRF> <アドレス> …` | devices の「DNS サーバ」「DNS サーバの VRF」 |
| ユーザ | `username <名前> [privilege <数>] secret <種類> <値>`、`… secret <平文>` | users |
| 元に戻せる形のユーザ | `username <名前> [privilege <数>] password [0] <値>`、`… password 7 <値>` | users（「元に戻せる形で持つ」が有効。`7` は「パスワードの形」が encrypted） |
| リモート接続 | `line vty 0 <番号>` の下の `transport input`、`login local` / `login`、`login authentication <リスト>`（認証 aaa。AAA が有効でログインの行が無い線も aaa）、`logging synchronous`、`access-class <リスト> in`、`exec-timeout <分> 0`、`password`。`ip ssh version`。0 番から始まらない範囲（`line vty 5 15` など）は、下の「読み方の決まり」のとおり。範囲は「線の範囲」に入ります（`0-4`、`5-15`） | remote_access |
| 無操作切断の秒 | `line vty` の下の `exec-timeout <分> <秒>` | remote_access の「無操作切断（秒の端数）」 |
| 暗号化した形の秘密 | `line vty` の下の `password 7 <値>`、`ip ospf authentication-key 7 <値>`、`ip ospf message-digest-key <番号> md5 7 <値>`、`ppp chap password 7 <値>`、`ppp pap sent-username <名前> password 7 <値>` | それぞれの秘密の列に、`7 <値>` の形のまま |
| NTP | `ntp server <アドレス> [key <番号>] [prefer] [source <IF>]`、`ntp source <IF>`、`ntp authenticate`・`ntp authentication-key <番号> md5 <鍵> [7]`・`ntp trusted-key <番号>`（4 つがそろったときだけ、サーバの「認証の鍵」に入れます） | ntp_servers |
| syslog | `logging host <アドレス>` / `logging <アドレス>`、`logging facility`、`logging trap`、`logging source-interface` | syslog_servers |
| AAA（別紙 A 3.29） | `aaa new-model`、`aaa session-id common\|unique`、`aaa authentication login\|enable\|ppp\|dot1x <リスト> <方式>…`、`aaa authorization exec\|network\|commands <段> <リスト> <方式>…`、`aaa authorization config-commands`・`console`、`aaa accounting exec\|network\|system\|connection\|commands <段> <リスト> start-stop\|stop-only\|none [broadcast] [group <名前>…]`。方式は 4 つまで（`group <名前>`・`local`・`local-case`・`enable`・`line`・`none`・`if-authenticated`） | aaa_methods（方式は中立の語: `group tacacs+` → tacacs、`group radius` → radius、`group <名前>` → `group:<名前>`）、devices の「AAA を使う」ほか |
| AAA のサーバ | `tacacs server <名前>`（下に `address ipv4`・`key`・`timeout`・`port`・`single-connection`）、`radius server <名前>`（下に `address ipv4 <アドレス> [auth-port] [acct-port]`・`key`・`timeout`・`retransmit`）、`tacacs-server host <アドレス> …`、`radius-server host <アドレス> …`、`tacacs-server key`、`ip tacacs source-interface`、`ip radius source-interface` | aaa_servers（名前の無い書き方は、アドレスが名前）、devices |
| AAA のサーバグループ | `aaa group server tacacs+\|radius <名前>`、下に `server name <名前>`・`server <アドレス>`・`server-private <アドレス> …`・`ip vrf forwarding`・`ip tacacs\|radius source-interface` | aaa_server_groups（`server-private` のサーバは aaa_servers の「グループの中だけのサーバ」） |
| DNS・Web の管理・ファイル転送 | `[no] ip domain lookup`（`ip domain-lookup`）、`ip domain lookup source-interface`、`[no] ip http server`、`[no] ip http secure-server`、`ip http authentication local\|enable\|aaa`、`ip http access-class [ipv4] <リスト>`、`ip scp server enable`、`ip ftp\|tftp source-interface` | devices |
| SSH | `ip ssh time-out <秒>`、`ip ssh authentication-retries <回>`、`ip ssh source-interface <IF>` | remote_access |
| ログの残り | `logging console <重要度>`・`no logging console`、`logging monitor …`、`logging origin-id hostname\|ip\|ipv6\|string <文字>`、`logging rate-limit <数> [except <重要度>]`、`service sequence-numbers`、`service tcp-keepalives-in\|out` | devices |
| SNMP の通知 | `snmp-server enable traps [<語>…]`（1 行が 1 項目。語を `:` でつなぐ） | devices の「送る SNMP 通知の種類」 |
| NTP・時刻の残り | `ntp master [<階層>]`、`ntp update-calendar`、`ntp access-group peer\|serve\|serve-only\|query-only <リスト>`、`clock summer-time <名前> recurring\|date …`、`clock calendar-valid` | devices |
| 設定の控え・起動 | `archive` の下の `path`・`maximum`・`time-period`、`boot system <ファイル>` | devices |
| SNMP | `snmp-server community <名前> ro\|rw [<リスト>]`、`snmp-server host <アドレス> [version 1\|2c] <コミュニティ>`、`snmp-server trap-source <IF>` | snmp_communities、snmp_hosts |

### インタフェース・トンネル・PPPoE

| 分野 | 読める行 | 入る表 |
|---|---|---|
| インタフェース | `description`、`ip address <アドレス> <マスク> [secondary]`、`ip address dhcp` / `negotiated`、`ip unnumbered <IF>`、`no ip address`、`ipv6 address`、`shutdown`、`vrf forwarding` / `ip vrf forwarding`、`encapsulation dot1Q <番号>`、`mtu`、`ip mtu`、`ip tcp adjust-mss`、`bandwidth`、`speed`、`duplex`、`ip access-group <リスト> in\|out`、`ip nat inside\|outside`、`ip helper-address`、`no ip proxy-arp` | interfaces |
| トンネル（GRE など） | `tunnel source`、`tunnel destination`、`tunnel key`、`tunnel mode ipip` / `tunnel mode ipsec ipv4`（行がなければ GRE）、`keepalive <秒> <回数>` | tunnels |
| PPPoE | 物理側の `pppoe-client dial-pool-number <番号> [service-name <名前>]`。Dialer の下の `encapsulation ppp`、`dialer pool <番号>`、`ppp authentication chap\|pap\|chap pap callin`、`ppp chap hostname` / `password`、`ppp pap sent-username … password …` | pppoe |
| PPPoE（つなぎ方の細かい指定） | `pppoe-client dial-pool-number <番号> [dial-on-demand] [restart <秒>] [service-name <名前>\|"<空白のある名前>"] [mac-override]`、Dialer の下の `ppp authentication chap\|pap\|chap pap`（`callin` なし）、`dialer-group <番号>` と `dialer-list <番号> protocol ip permit\|list <ACL の番号>` | pppoe の「通信があるときだけつなぐ」「つなぎ直すまでの待ち」「サービス名」「MAC アドレスを論理 IF のものにする」「相手も認証する」「つなぐきっかけの通信」 |
| インタフェースの細かい設定（M31） | `delay`、`load-interval`、`carrier-delay`、`keepalive`、ICMP の 3 つ、`ip directed-broadcast`、`ip local-proxy-arp`、uRPF、`ip virtual-reassembly`、`ip route-cache …`、`ip flow`、`ip nbar protocol-discovery`、`ip accounting`、`arp timeout`、`hold-queue`、リンクのログ・SNMP 通知、`negotiation auto`、`media-type`、`mdix auto`、`flowcontrol`、`autostate`、`ip helper-address vrf\|global`、`ip address dhcp client-id`、ICMPv6 の 2 つ、トンネルの残り、Dialer の `dialer idle-timeout`（下の「インタフェースの細かい設定」） | interfaces・ipv6_interfaces・tunnels・pppoe |

### 経路・VRF・OSPF・BGP・冗長化

| 分野 | 読める行 | 入る表 |
|---|---|---|
| スタティックルート | `ip route [vrf <VRF>] <宛先> <マスク> <次ホップ>\|<IF> [<距離>] [name <名前>] [track <番号>]` | static_routes |
| スタティックルート（`dhcp`・`global`・`multicast`） | `ip route … [<IF>] dhcp [<距離>]`（DHCP でもらったゲートウェイ）、`global`（VRF の経路のネクストホップを全体の経路表で引く）、`multicast` | static_routes（next_hop が `dhcp`、next_hop_global、multicast） |
| VRF | `vrf definition <名前>` / `ip vrf <名前>` の下の `rd`、`description` | vrfs |
| OSPF | `router ospf <番号> [vrf <VRF>]` の下の `router-id`、`auto-cost reference-bandwidth`、`network <アドレス> <ワイルドカード> area <エリア>`、`area <エリア> stub\|nssa [no-summary]`、`area <エリア> range`、`redistribute`、`default-information originate [always]`、`passive-interface default` / `<IF>`。インタフェースの下の `ip ospf <番号> area <エリア>`、`ip ospf cost` / `priority` / `hello-interval` / `dead-interval` / `network` / `authentication` / `authentication-key` / `message-digest-key` | ospf_processes、ospf_interfaces、ospf_areas、ospf_ranges、ospf_redistribute |
| OSPF（隣接の変化の記録） | `log-adjacency-changes detail`、`no log-adjacency-changes` | ospf_processes（log_adjacency） |
| BGP | `router bgp <AS>` の下、`address-family ipv4` の下、`address-family ipv4 vrf <VRF>` の下の `bgp router-id`、`bgp log-neighbor-changes`、`neighbor <アドレス> remote-as` / `description` / `password` / `ebgp-multihop` / `update-source` / `shutdown` / `next-hop-self` / `soft-reconfiguration inbound` / `prefix-list <名前> in\|out` / `route-map <名前> in\|out`、`network <アドレス> mask <マスク>`、`redistribute` | bgp_processes、bgp_neighbors、bgp_networks、bgp_redistribute |
| HSRP | インタフェースの下の `standby version`、`standby <番号> ip` / `priority` / `preempt` / `timers` / `authentication text` / `track` | fhrp |
| VRRP（インタフェースに書く古い形） | `vrrp <番号> ip` / `priority` / `preempt` / `timers advertise` / `track` | fhrp |
| VRRP の版 3（IPv4・IPv6） | `fhrp version vrrp v3`、インタフェースの下の `vrrp <番号> address-family ipv4\|ipv6` と、その下の `address <アドレス> primary`・`address <IPv6 アドレス>/<長さ>`・`priority`・`preempt delay minimum <秒>`・`no preempt`・`timers advertise <ミリ秒>`・`track <番号> [decrement <数>]`・`vrrpv2`（ipv4 だけ）・`exit-vrrp` | devices の「VRRP の版（IPv4）」、fhrp（「版 2 の相手とも話す」も）、ipv6_fhrp |
| 経路・VRF・再配布の細かい指定 | `ip route … tag <数>`・`permanent`、VRF の下（`address-family ipv4` の下も）の `route-target export\|import\|both <値>`、OSPF の `redistribute … tag <数>`、BGP の `neighbor <アドレス> send-community [standard]`、BGP の `redistribute ospf <番号>` の番号 | static_routes の tag・permanent 列、vrfs の rt_import・rt_export 列、ospf_redistribute の tag 列、bgp_neighbors の send_community 列、bgp_redistribute の process_id 列 |
| ルートマップ・BGP・OSPF のそのほかの行 | 下の「経路制御・BGP・OSPF の残り」の節 | route_policies、bgp_neighbors、bgp_processes、bgp_networks、bgp_aggregates、ospf_processes、ospf_virtual_links、ipv6_interfaces、devices |
| RIP・RIPng | 下の「RIP と RIPng」の節 | rip_processes、rip_interfaces、rip_redistribute |
| EIGRP・EIGRP for IPv6 | 下の「EIGRP」の節 | eigrp_processes、eigrp_interfaces、eigrp_redistribute |

### 経路制御の方針

| 分野 | 読める行 | 入る表 |
|---|---|---|
| 経路制御の方針（ルートマップ） | `route-map <名前> permit\|deny <番号>` の下の `match ip address prefix-list <名前> …`、`match ip address <ACL> …`、`match as-path <番号>`、`match community <リスト> [exact]`、`match interface <IF> …`、`match metric <数>`、`match tag <数> …`、`set local-preference`、`set metric <数>`、`set metric-type type-1\|type-2\|internal`、`set as-path prepend <AS> …`、`set community <値> … [additive]`、`set community none`、`set weight`、`set origin igp\|incomplete`、`set tag`、`set ip next-hop <アドレス> …\|self`、`set ip default next-hop <アドレス> …`、`set interface <IF> …`、`set default interface <IF> …`。インタフェースの下の `ip policy route-map <名前>`、`ip local policy route-map <名前>` | route_policies、interfaces の policy_route 列、devices の local_policy_route 列 |
| AS パスのリスト | `ip as-path access-list <番号> permit\|deny <正規表現>` | as_path_lists |
| コミュニティのリスト | `ip community-list <1〜99> permit\|deny <値> …`、`ip community-list standard <名前> …`、`ip community-list <100〜500> permit\|deny <正規表現>`、`ip community-list expanded <名前> …` | community_lists（permit の 1 行だけの標準のリストは、方針の match_community 列） |

### アクセスリスト・NAT・回線監視・DHCP

| 分野 | 読める行 | 入る表 |
|---|---|---|
| アクセスリスト | `ip access-list standard\|extended <名前>` の下の各行（番号あり・なしの両方）、`remark`。`access-list <番号> …`（標準と拡張） | acls、acl_entries |
| アクセスリストの行の細かい条件 | TCP・UDP のポートの名前（`eq www`・`range bootps bootpc` など。「読み方の決まり」の「ポートの名前」）、`established`、TCP のフラグ（`ack` `fin` `psh` `rst` `syn` `urg`。1 行に 1 つ）、ICMP の `<種類> [<コード>]`（番号）とメッセージの名前（`echo`・`echo-reply`・`unreachable`・`port-unreachable`・`time-exceeded` など 44 語）、`dscp`・`precedence`・`tos`（名前は数に直します）、`time-range <名前>`、`fragments`、`log`・`log-input`。どのプロトコルの行でも、順番を問わずに読みます | acl_entries（flags・icmp_type・icmp_code・dscp・precedence・tos・time_range） |
| 番号のアクセスリスト | `access-list <100〜199・2000〜2699> permit\|deny …` の、名前付きのリストの行と同じ形（ポート・ICMP・フラグなど） | acls（名前が番号）、acl_entries |
| 時間帯 | `time-range <名前>` の下の `periodic <曜日…> <時:分> to [<曜日…>] <時:分>`、`absolute [start <時:分> <日> <月> <年>] [end <時:分> <日> <月> <年>]` | time_ranges |
| プレフィックスリスト | `ip prefix-list <名前> seq <番号> permit\|deny <アドレス>/<長さ> [ge <数>] [le <数>]` | prefix_lists |
| NAT | `ip nat inside source list <リスト> interface <IF> overload`、`ip nat inside source list <リスト> pool <名前> [overload]`、`ip nat pool`、`ip nat inside source static <内側> <外側>`、`ip nat inside source static tcp\|udp <内側> <ポート> <外側> <ポート>`、`ip nat inside source static tcp\|udp <内側> <ポート> interface <IF> <ポート>` | nat_rules |
| NAT（`extendable`・ネットワークの静的 NAT） | 静的 NAT・ポート転送の末尾の `extendable`、`ip nat inside source static network <内側> <外側> /<長さ>\|<マスク>` | nat_rules（extendable。種類 static_network） |
| 回線監視 | `track <番号> ip sla <番号> reachability`、`track <番号> interface <IF> line-protocol`、その下の `delay`。`ip sla <番号>` の下の `icmp-echo <アドレス> [source-interface <IF>]`、`frequency`、`timeout`。`ip sla schedule <番号> life forever start-time now` | tracks |
| 回線監視（`state`・経路・まとめる監視・しきい値） | `track <番号> ip sla <番号> state`、`track <番号> ip route <宛先>/<長さ> reachability`、`track <番号> list boolean and\|or` と下の `object <番号>`、`icmp-echo <宛先> source-ip <アドレス>`、`threshold <ミリ秒>` | tracks（up_when、type が route・list、members、list_rule、source_ip、threshold） |
| DHCP サーバ | `ip dhcp pool <名前>` の下の `network`、`default-router`、`dns-server`、`domain-name`、`lease`。`ip dhcp excluded-address <開始> [<終了>]` | dhcp_pools |
| DHCP サーバ（複数のゲートウェイ・貸し出し時間） | `default-router` に並べた 2 つ目以降（8 つまで）、分まで書いた `lease <日> <時> <分>`、`lease infinite` | dhcp_pools（default_routers_more、lease） |

### IPsec

仮想テンプレート・VRF・暗号化して保存した鍵などの見本は `tests/import/ipsec_vrf`・`ipsec_third`、`tests/render/ipsec_vrf`・`ipsec_third`・`ipsec_third_failed`、2 メーカーの間は `internal/ops/testdata/ipsec_h2` です。

| 分野 | 読める行 | 入る表 |
|---|---|---|
| IPsec（IKE 版 1・トンネル IF 型） | `crypto isakmp policy <番号>` の下の `encr` / `encryption`、`hash`、`authentication pre-share`、`group`、`lifetime`。`crypto isakmp key <鍵> address <アドレス>`（`0.0.0.0` は、アドレスの決まっていない相手の鍵）・`… hostname <名前>`、`crypto isakmp keepalive <秒> [<再送の間隔>] [periodic｜on-demand]`、`crypto isakmp nat keepalive <秒>`、`crypto ipsec transform-set <名前> [ah-…] <esp-…> [<esp-…>]` とその下の `mode tunnel｜transport`、`crypto ipsec profile <名前>` の下の `set transform-set`、`set pfs group<数>`（1・2・5・14・15・16・19・20・21・24）、`set security-association lifetime seconds｜kilobytes`・`set isakmp-profile <名前>`。トンネルの下の `tunnel protection ipsec profile <名前> [isakmp-profile｜ikev2-profile <名前>]`、`tunnel protection ipsec policy ipv4 <リスト>`（トンネルが相手に伝える範囲）。トランスフォームセットの語は `esp-gcm`・`esp-gcm 256`、`esp-sha256-hmac`・`esp-sha384-hmac`・`esp-sha512-hmac` も読みます。機器全体の `crypto isakmp identity address｜hostname`、`no crypto ipsec nat-transparency udp-encaps` | ipsec_tunnels、ipsec_selectors（トンネルが相手に伝える範囲）、ipsec_proposals（2 番目以降の候補）、tunnels |
| IPsec（IKE 版 1・クリプトマップ型） | `crypto map <名前> <番号> ipsec-isakmp` の下の `set peer <アドレス>`・`set peer <名前> [dynamic]`（2 行目以降は「予備の相手」）、`set transform-set <名前> …`（6 つまで）、`set pfs`、`set security-association lifetime seconds｜kilobytes`、`match address <リスト>`（リストの行は `permit ip｜udp｜tcp`、`any`・ホスト・ネットワーク、ポートは `eq <番号>`）、`set isakmp-profile <名前>`。インタフェースの下の `crypto map <名前>`。IKE のポリシー・鍵・トランスフォームセットは上と同じ | ipsec_tunnels、ipsec_selectors、ipsec_proposals |
| IPsec（動的なクリプトマップ） | `crypto map <名前> <番号> ipsec-isakmp dynamic <動的なマップ>` と、`crypto dynamic-map <名前> <番号>` の下の `set transform-set`、`set pfs`、`set security-association lifetime …`、`match address`、`set isakmp-profile`、`set ikev2-profile`。相手アドレスは `any` になります | ipsec_tunnels、ipsec_selectors |
| IPsec（ISAKMP プロファイル） | `crypto keyring <名前>` の下の `pre-shared-key address <アドレス>｜hostname <名前> key <鍵>`、`crypto isakmp profile <名前>` の下の `keyring`、`match identity address｜host｜user …`、`self-identity address｜fqdn｜user-fqdn <値>`、`keepalive <秒> retry <秒>` | ipsec_tunnels（鍵・自分の ID・相手の ID・相手監視） |
| IPsec（IKE 版 2） | `crypto ikev2 proposal <名前>` の下の `encryption`・`integrity`・`group`・`prf`（値は 1 つでも、空白で並べた 2 つ以上でも）、`crypto ikev2 policy <名前>` の下の `proposal`（2 つ目以降も）、`crypto ikev2 keyring <名前>` の下の `peer <名前>` と、その下の `address`・`hostname`・`pre-shared-key [local｜remote] [hex] <鍵>`、`crypto ikev2 profile <名前>` の下の `match identity remote address｜fqdn｜email｜key-id｜any …`、`identity local address｜fqdn｜email｜key-id <値>`、`authentication local｜remote pre-share`、`keyring [local] <名前>`、`lifetime`、`dpd <秒> <再送の間隔> on-demand｜periodic`、`nat keepalive <秒>`。機器全体の `crypto ikev2 dpd …`・`crypto ikev2 nat keepalive <秒>`。IPsec プロファイル・クリプトマップ・動的なマップの下の `set ikev2-profile <名前>` | ipsec_tunnels（並べた値は「（追加）」の列）、ipsec_proposals（2 つ目以降のプロポーザル） |
| L2TP を守る IPsec（L2TP/IPsec の受け口） | 上の IPsec の行のうち、トランスポートモードのトランスフォームセット（`mode transport`）・動的なクリプトマップ・`crypto map … ipsec-isakmp dynamic`・`address 0.0.0.0` の鍵、L2TP を選ぶアクセスリスト（`permit udp … eq 1701 …`）。LNS の行の「IPsec の設定名」が、その IPsec の行を指します | ipsec_tunnels、ipsec_selectors、l2tp_groups（IPsec の設定名） |
| 仮想テンプレート（dVTI） | `interface Virtual-Template<数> type tunnel` と、その下の `ip unnumbered`・`tunnel mode ipsec ipv4`・`tunnel source`・`tunnel protection ipsec profile`。`crypto isakmp profile` の下の `virtual-template <数>`・`match identity address 0.0.0.0`、`crypto ikev2 profile` の下の `virtual-template <数>` | IPsec の行（方式 tunnel_if・相手 any・トンネル IF が `Virtual-Template<数>`）、トンネルの行（種類 ipsec・宛先なし）、インタフェースの行 |
| トンネル IF 型で相手が名前 | `tunnel destination <名前>`（点のある名前）と、名前の鍵（`crypto isakmp key … hostname`、キーリングの `hostname`） | IPsec の行の相手アドレス（名前）、トンネルの「宛先（名前）」 |
| 外側の VRF | トンネル IF の `tunnel vrf <VRF>`、`crypto keyring <名前> vrf <VRF>`、ISAKMP プロファイルの `match identity address <アドレス> [<マスク>] <VRF>`、IKEv2 プロファイル・ポリシーの `match fvrf <VRF>｜any` | IPsec の行の「外側の VRF」（方式 policy の行は、マップを当てた IF の VRF） |
| 内側の VRF | トンネル IF の `vrf forwarding`（インタフェースの行の「VRF」）。方式 policy は、ISAKMP プロファイルの `vrf <VRF>`、IKEv2 プロファイルの `ivrf <VRF>` | インタフェースの「VRF」／IPsec の行の「内側の VRF」 |
| 暗号化して保存した鍵 | `crypto isakmp key 6 <値> …`、キーリングの `… key 6 <値>`、IKEv2 キーリングの `pre-shared-key [local｜remote] 6 <値>` | 鍵の列に `6 <値>` のまま（別紙 A 3.26） |
| クリプトマップの細かい指定 | 1 行目の `set peer <相手> default`、`set nat demux` | 「つなぎ直しは最初の相手から」「同じ NAT の後ろの端末を見分ける」 |
| NAT 越えを必ず使う（版 2） | IKEv2 プロファイルの `nat force-encap` | 「NAT 越えを必ず使う」 |
| 機器全体の有効時間 | `crypto ipsec security-association lifetime seconds｜kilobytes <数>` | 自分の有効時間を書いていない行の「IPsec 有効時間」「IPsec 有効量」 |
| 機器全体の動き | `crypto ipsec security-association replay disable`・`replay window-size <数>`、`crypto ipsec df-bit clear｜set｜copy`、`crypto ipsec security-association idle-time <秒>`、`crypto isakmp aggressive-mode disable`、`crypto isakmp invalid-spi-recovery` | IPsec の全体設定（ipsec_settings）の 1 行 |

### QoS

| 分野 | 読める行 | 入る表 |
|---|---|---|
| QoS（MQC） | `class-map [match-all\|match-any] <名前>` の下の `match access-group name <リスト>` / `<番号>`、`match [ip] dscp <値> …`（8 つまで）、`match [ip] precedence <値> …`（4 つまで）、`match any`。`policy-map <名前>` の下の `class <名前>\|class-default` と、その下の `priority [<kbps> [<バースト>]]`、`priority percent <%> [<バースト>]`、`priority level 1\|2`、`bandwidth <kbps>`、`bandwidth percent <%>`、`bandwidth remaining percent <%>`、`shape average <bps>[k\|m\|g] [<Bc> [<Be>]]`、`police [cir\|rate] <bps> [[bc] <バースト> [[be] <バースト>]] [conform-action transmit] [exceed-action drop\|transmit\|set-dscp-transmit <値>\|set-prec-transmit <値>]`（動作を下の行に書く形も）、`set [ip] dscp`、`set [ip] precedence`、`queue-limit <数> [packets]`、`fair-queue`、`service-policy <子>`。インタフェースの下の `service-policy input\|output <名前>`。拡張アクセスリストの `ip` などの行の末尾の `dscp <値>`・`precedence <値>` | qos_classes、qos_class_matches、qos_policies、qos_bindings、acl_entries の dscp・precedence 列 |
| QoS の条件 | `match [not] input-interface <IF>`、`match [not] cos <値> …`（4 つまで）、`match [not] qos-group <数>`、`match [not] protocol <名前>`、`match [not] class-map <名前>`。上の「QoS（MQC）」の条件（`access-group`・`dscp`・`precedence`）の `not` 付き | qos_class_matches の「受信 IF」「CoS」「QoS グループ」「プロトコル」「ほかのクラス」「条件を逆にする」 |
| QoS の動作 | `shape peak <bps> [<Bc> [<Be>]]`、`shape average\|peak percent <%>`、`police cir percent <%> …`、`police [cir] <bps> [bc <バイト>] pir <bps> [be <バイト>] …`、`violate-action drop\|transmit\|set-dscp-transmit <値>\|set-prec-transmit <値>`（1 行の形と、下の行に書く形）、`set cos <数>`、`set qos-group <数>`、`random-detect [dscp-based\|prec-based\|precedence-based]`、`queue-limit <数> bytes\|ms\|us` | qos_policies の「遅らせ方」「上限・遅らせる（%）」「上限・捨てる（%）」「最大の速さ・捨てる」「最大を超えたとき」「付ける CoS」「付ける QoS グループ」「混む前に間引く」「キューの長さの単位」 |
| QoS（MQC より前の形） | インタフェースの下の `traffic-shape rate <bps> [<Bc> [<Be>]]`、`rate-limit input\|output [access-group <番号>] <bps> <通常のバースト> <最大のバースト> conform-action transmit exceed-action drop\|transmit\|set-dscp-transmit <数>\|set-prec-transmit <数>`、`priority-group <番号>`、`custom-queue-list <番号>`。`priority-list <番号> protocol ip high\|medium\|normal\|low [list <リスト> \| tcp <ポート> \| udp <ポート>]`、`priority-list <番号> default <キュー>`、`priority-list <番号> queue-limit <4 つの数>`、`queue-list <番号> protocol ip <キュー> [list <リスト> \| tcp <ポート> \| udp <ポート>]`、`queue-list <番号> default <キュー>`、`queue-list <番号> queue <キュー> [byte-count <バイト>] [limit <数>]` | qos_classes、qos_class_matches、qos_policies、qos_bindings（`tcp`・`udp <ポート>` は acls、acl_entries も） |

### L2TP

| 分野 | 読める行 | 入る表 |
|---|---|---|
| L2 延伸（L2TPv3） | `l2tp-class <名前>` の下の `authentication`、`password [0] <値>`、`hostname <名前>`、`hello <秒>`。`pseudowire-class <名前>` の下の `encapsulation l2tpv3`、`protocol l2tpv3 [<クラス>]` / `protocol none`、`ip local interface <IF>`、`ip pmtu`、`ip dfbit set`、`sequencing transmit\|receive\|both`。インタフェースの下の `xconnect <相手> <回線番号> [encapsulation l2tpv3 [manual]] pw-class <名前>` と、その下の `l2tp id <自分> <相手>`、`l2tp cookie local\|remote <大きさ> <値> [<値>]`、`l2tp hello <クラス>` | l2tpv3 |
| L2TP（LNS・LAC） | `vpdn enable`。`vpdn-group <名前>` の下の `accept-dialin`（その下の `protocol l2tp`、`virtual-template <番号>`）、`request-dialin`（その下の `protocol l2tp`、`domain <名前>`）、`terminate-from hostname <名前>`、`initiate-to ip <アドレス>`、`local name <名前>`、`l2tp tunnel password [0] <値>`、`no l2tp tunnel authentication`。`interface Virtual-Template<番号>` の下の `peer default ip address pool <名前>`、`ppp authentication chap\|pap\|chap pap\|ms-chap-v2`、`ppp ipcp dns <アドレス> [<アドレス>]`。`ip local pool <名前> <先頭> <末尾>` | l2tp_groups |
| L2TP の利用者 | LNS がある機器の `username <名前> password [0] <値>`（権限なし） | l2tp_users |
| PPPoE を受ける側（LAC の配下） | `bba-group pppoe <名前>` の下の `virtual-template <番号>`、ポートの下の `pppoe enable group <名前>`、その `Virtual-Template` の下の `ppp authentication …` | l2tp_groups（役割 lac の行）の「PPPoE を受ける IF」「受け口の IF」「利用者の認証」 |

### VLAN とスイッチ、IPv6

| 分野 | 読める行 | 入る表 |
|---|---|---|
| VLAN・スイッチポート・LAG・スパニングツリー・ブリッジ・ポートミラー・CDP・LLDP・UDLD・DHCP スヌーピング | 下の「VLAN とスイッチ」の節 | vlans、switchports、lags、l2_settings、stp_vlans、stp_instances、mirror_sessions、bridge_groups、stack_members、interfaces |
| IPv6（アドレス・RA・DHCPv6・経路・フィルタ・プレフィックスリスト・OSPFv3・BGP・トンネル） | 下の「IPv6」の節 | ipv6_interfaces、ipv6_ra_prefixes、ipv6_routes、ipv6_acl_entries、ipv6_prefix_lists、ospfv3_processes、ospfv3_interfaces、ospfv3_areas、bgp_ipv6_neighbors、bgp_processes、tunnels、devices、interfaces |
| IPv6（TCP MSS・再配布の指定） | `ipv6 tcp adjust-mss <数>`、OSPFv3 の `redistribute connected\|static\|bgp <AS> [metric <数>] [metric-type 1\|2] [tag <数>] [route-map <名前>]`、BGP の `address-family ipv6` の下の `redistribute connected\|static\|ospf <番号> [metric <数>] [route-map <名前>]` | ipv6_interfaces（tcp_mss）、ospfv3_redistribute、bgp_ipv6_redistribute |
| IPv6（DHCPv6 サーバが配るプレフィックスとアドレス・OSPFv3 の認証） | 下の「IPv6」の節 | ipv6_interfaces、ospfv3_interfaces、ospfv3_areas |
| IPv6 の宛先（DNS・NTP・syslog・SNMP・回線監視） | 下の「IPv6」の節の「IPv6 の宛先」 | devices、ntp_servers、syslog_servers、snmp_hosts、tracks |

## 読み方の決まり

### 全般

- **古い書き方と新しい書き方の両方を読みます。** `ip domain name` と `ip domain-name`、`vrf definition` と `ip vrf`、`vrf forwarding` と `ip vrf forwarding`、`logging host <アドレス>` と `logging <アドレス>` などです。OS の違いではなく出た時期の違いで、1 台に両方が残ることがあります
- **マスクとワイルドカードは、長さの形に直して入れます。** とびとびのワイルドカード（長さに直せないもの）の行は「読めなかった」になります
- **全体に 1 行だけ書く設定**（`ntp source`、`logging facility`、`logging trap`、`logging source-interface`、`snmp-server trap-source`）は、それぞれのサーバの行に同じ値を入れます

### 機器の基本

- **`password` で書いたユーザは「元に戻せる形で持つ」が有効になります。** `secret` はハッシュで保存され、PPP の CHAP の相手として使えないため、`password` で書いたユーザは `password` のまま書きます。LNS がある機器の、権限のないこの形のユーザは「L2TP 接続ユーザ」に入ります（下の「L2TP」）
- **暗号化した形の秘密は、`7 <値>` のままセルに入ります**（別紙 A 3.26。「形」の列を持つユーザだけは、値だけを入れて形を encrypted にします）。平文に空白は入らないので、空白のある値は暗号化した形と分かります。チェック V-283 が、どのセルがその形かを知らせます
- **`line vty` が 2 つ以上の範囲に分かれているとき。** 機器は、最初の 5 本（`line vty 0 4`）と残り（`line vty 5 15` など）を別のまとまりで出し、範囲ごとに違う設定を書けます。表（remote_access）は機器に 1 行なので、0 番から始まる範囲だけが行を作ります。ほかの範囲は、**下の行が 0 番からの範囲と同じなら、同じ設定として「取り込み済み」**にし、その範囲を「線の範囲」に足します（`0-4, 5-15`。生成で、同じ範囲に同じ設定を書くためです）。1 行でも違えば、その範囲は「読めなかった」に残り、「線の範囲」にも入りません（2 つの範囲の値を 1 行に混ぜません）。規則は `vty` と `vty.more`（`same_as`。別紙 B 3.2）です。線の数は、コマンドリファレンス（Terminal Services Command Reference の `line`）に「The router has five virtual terminal lines by default」とあり、それより多い線は、番号を書いて作ります（同じ項の例に `line vty 0 99`、消すのは `no line vty 5`）。つまり、5 番以降の線が何本あるかは、機器ごとの設定です
- **DNS サーバは、全部が同じ VRF（か、全部が VRF なし）です。** 先に読んだ行と VRF が違う `ip name-server` の行は「読めなかった」になります

### 経路・VRF・OSPF・BGP

- **OSPF を動かすインタフェース。** `network` の行にアドレスが入るインタフェースと、`ip ospf <番号> area` を書いたインタフェースを、ospf_interfaces の行にします。どのインタフェースにも当たらない `network` の行は「読めなかった」に戻ります。`network` の行は、そのプロセスと同じ VRF のインタフェースにだけ当てます（`router ospf 1` と `router ospf 2 vrf <VRF>` が同じ範囲を書いていても、VRF のインタフェースは 2 のほうに入ります。見本は `tests/import/ospf_vrf/`）
- **`route-target both`** は、取り込むルートターゲットと付けるルートターゲットの両方に入れます
- **BGP の `redistribute ospf <番号>`** は、番号を「OSPF のプロセス番号」の列に入れます
- **ルートマップのコミュニティの条件。** `match community <リスト>` が指すリストが、permit の 1 行だけの標準のリスト（「この値をすべて持つ経路」）のときは、その値を方針の行（route_policies の match_community 列）に入れ、**リストはコミュニティのリストの表から外します**（別紙 A 3.19。設計データは、コミュニティをじかの値で持ちます）。2 行以上のリスト、deny の行、正規表現のリストは、リストのまま残して、方針の行には名前（match_community_list 列）が入ります。`exact` は `exact-match` と書いた形も読みます
- **AS パスのリスト・コミュニティのリストの行の順番。** 機器は行に番号を持たないので、書いてある順に 10、20、30 … と番号を付けます
- ルートマップ・BGP・OSPF のそのほかの決まり（ピアグループ、`mask` のない `network`、`set comm-list … delete` など）は、下の「経路制御・BGP・OSPF の残り」の節にあります

### アクセスリスト・NAT・回線監視・DHCP

見本は `tests/import/acl_nat/`、`tests/render/acl_nat/`、`tests/render/acl_adapt/` です。

- **アクセスリストの番号。** 番号が画面に出るかどうかは版によって違うため、両方を読みます。番号のない行は、行の順に 10、20、30 … と番号を付けます
- **注記（`remark`）の行。** 名前付きのリストでは、3 通りに読みます（規則は `acl.*.remark` と、まとめの `acl.remark.tied`・`acl.remark.own`・`acl.remark.clash`）。
  - 番号のない注記（番号を出さない版の出方）: 行の順に 10 刻みで番号を付け、「動作」が remark の行にします
  - 番号のある注記で、同じ番号の `permit`・`deny` の行がないもの（`15 remark …`）: その番号の、「動作」が remark の行にします
  - 番号のある注記で、**同じ番号の `permit`・`deny` の行があるもの**（`10 remark …` と `10 permit …`。注記に番号を付けられる版〈IOS XE 16.12 以降〉で、注記を、説明する行と同じ番号にした書き方。公開の不具合情報 CSCvv91741 の回避策に、この形の例があります）: その行の「行の注記」に入れます。表のキーは「リストと番号」なので、同じ番号の 2 行を別々の行にはできません
  - 決められない形は「読めなかった」に残します（黙って消しません）: 同じ番号の注記の 2 つ目、番号を書いた行のあるリストの中の番号のない注記（どの位置の注記かを、行の順からは決められません。注記の前の行の番号が 10・20・30… でないときと、**注記の後ろに、数えた番号より小さい番号の行が来るとき**〈`10 permit`・`remark`・`15 permit`。数えた 20 番は、15 番の行の後ろになってしまいます〉の両方です。行〈permit・deny〉は、書いてある番号のまま取り込みます）
- **ポートの名前**は、番号に直して入れます（設計データは番号で持ちます）。番号を資料で確かめられた名前だけです。TCP は、コマンドリファレンスの `deny` の項にある一覧（`bgp` 179、`chargen` 19、`cmd` 514、`daytime` 13、`discard` 9、`domain` 53、`echo` 7、`exec` 512、`finger` 79、`ftp` 21、`ftp-data` 20、`gopher` 70、`hostname` 101、`ident` 113、`irc` 194、`klogin` 543、`kshell` 544、`login` 513、`lpd` 515、`nntp` 119、`pim-auto-rp` 496、`pop2` 109、`pop3` 110、`smtp` 25、`sunrpc` 111、`syslog` 514、`tacacs` 49、`talk` 517、`telnet` 23、`time` 37、`uucp` 540、`whois` 43、`www` 80）。UDP は、IOS のコマンドリファレンスが名前を番号なしで並べているので、ASA の設定ガイドの表にも同じ名前がある語だけです（`biff` 512、`bootpc` 68、`bootps` 67、`discard` 9、`dnsix` 195、`domain` 53、`echo` 7、`isakmp` 500、`mobile-ip` 434、`nameserver` 42、`netbios-dgm` 138、`netbios-ns` 137、`ntp` 123、`pim-auto-rp` 496、`rip` 520、`snmp` 161、`snmptrap` 162、`sunrpc` 111、`syslog` 514、`tacacs` 49、`talk` 517、`tftp` 69、`time` 37、`who` 513、`xdmcp` 177）。**生成は番号です**（機器は、番号を名前に直して表示します）
- **ICMP のメッセージの名前**は、語のまま「ICMP の種類」に入れます（NEC IX も同じ語を使います）。種類とコードを番号で書いた行は、番号のまま入れます
- **ToS の名前**は数に直します（`normal` 0、`min-monetary-cost` 1、`max-reliability` 2、`max-throughput` 4、`min-delay` 8）
- **時間帯の曜日**は、小文字にして入れます（`Monday` → `monday`）。日付は `2026-01-31` の形に直します
- **NAT の規則の名前。** 機器に名前がないため、行の順に `nat1`、`nat2` … と付けます
- **`track … ip sla … state`** は「正常とみなす条件」が within_threshold、`reachability` は空です。**`threshold` が `timeout` と同じ値の行**は、しきい値を列に入れません（短い `timeout` を書くために、このパックが自分で書く形だからです）
- **`track … list boolean and`** は「まとめ方」all_up、`or` は any_up です。`object` の番号が「まとめる監視」に並びます
- **`lease`** は、割り切れるいちばん大きい単位にします（`lease 2` → `2d`、`lease 1 12` → `36h`、`lease 0 1 30` → `90m`）

### IPsec

- **2026-12-05（仕様書 14.44.2 の 6 回目）から、下で「行にしません」「「読めなかった」に戻ります」「残ります」と書いた形は、機器の IPsec をまるごと機器の書き方のまま「機種固有の設定」に入れます**（IPsec の表の行は作りません。上の「読まなかった行を機種固有の設定に」の「6 回目」）。下の決まりは、機器の IPsec が全部表の行になるときのものです

- **IPsec のトンネル IF 型。** トンネルが指すプロファイル、プロファイルが指すトランスフォームセット、相手のアドレスが同じ鍵、番号がいちばん小さい IKE のポリシーをつないで 1 行にします。2 番目以降の IKE のポリシーと、プロファイル・クリプトマップに並べた 2 番目以降（6 つまで）のトランスフォームセットは、「IPsec 追加の提案」（ipsec_proposals）の行になります（下の「候補を並べた設定」）。行の名前はトンネル IF の名前です。自分側（トンネルの送信元）は tunnels の行にあり、ipsec_tunnels の「自分側 IF」には入れません
- **IPsec のクリプトマップ型。** インタフェースが使っているマップの 1 項目を、ipsec_tunnels の 1 行にします。機器には項目ごとの名前がないため、行の名前は `<マップ名>/<番号>` です。`match address` が指す拡張アクセスリストの `permit` の行が、ipsec_selectors の行になります（`ip`、または `udp`・`tcp` で、ポートは片側に 1 つまでの `eq <番号>`。`any` は 0.0.0.0/0）。**ipsec_selectors に写した行は、アクセスリストの表（acl_entries）から外します。行が残らなければ、リスト（acls）も外します**（フィルタ・NAT・`line vty`・SNMP・QoS のクラス（`match access-group`）・ルートマップ（`match ip address`・`match ip next-hop`）・OSPF と BGP の `distribute-list` も使っているリストは、そのまま残します）。**リストに、対象通信の行にできない行（`deny`、範囲や名前で書いたポート、`icmp` など）が 1 行でもあると、そのマップの項目は行にせず、関係する行が「読めなかった」に戻ります**（一部だけを読むと、守る範囲の違う設定になるため。注記 `remark` の行は数えません）。どのインタフェースも使っていないマップは「読めなかった」に戻ります。**同じマップを 2 つ以上のインタフェースに当てた形**（予備の回線で 1 つのマップを使う形）は、最初のインタフェースだけを「自分側 IF」に読み、2 つ目以降のインタフェースの `crypto map <名前>` の行は「読めなかった」に残ります（行の「自分側 IF」は 1 つです）。**同じアクセスリストを 2 つの項目（や、2 つのトンネル IF の `tunnel protection ipsec policy ipv4`）が指す形**は、最初の項目（トンネル IF）だけを行にし、後のものは「読めなかった」に残ります（リストの行は、1 つの行の対象通信にしか写せません）
- **IPsec の IKE 版 2。** IPsec プロファイル（かクリプトマップの項目）が指す IKEv2 プロファイルから、相手の見分け方（相手の ID）・自分の ID・有効時間・相手監視を読みます。鍵は、プロファイルが指すキーリングの中の、相手のアドレス（か名前）が同じ `peer` から読みます（なければ、`address 0.0.0.0` の `peer`）。`pre-shared-key local` は「事前共有鍵」、`remote` は「相手を確かめる鍵」に入ります（1 行だけの鍵は、両方に同じ鍵です）。`peer` に `address` と `hostname` の両方があるときは、相手のアドレスが同じ `address` で引き、`hostname` の行は「読めなかった」に残ります（相手を名前で書いた行は `hostname` で引きます）。`local` と `remote` の片方だけが `hex` の `peer` は、行にしません（「鍵の書き方」は行に 1 つです）。IKE の提案は、`match` の行がない最初のポリシーの、最初のプロポーザルです。**ポリシーが 1 つもなければ、IKE の暗号・ハッシュ・DH グループは空**（機器が持つ候補に任せる。別紙 A 3.20）になります。`match identity remote address` が相手アドレスと同じなら、相手の ID は空（アドレスで確かめる）です。両方向とも `pre-share` のプロファイルだけを読み、証明書・EAP のプロファイルを指す行は「読めなかった」に戻ります
- **ISAKMP プロファイル（IKE 版 1）。** クリプトマップの項目が `set isakmp-profile` でプロファイルを指すとき、鍵はそのプロファイルのキーリングから、相手の ID は `match identity`（最初の 1 行）から、自分の ID は `self-identity` から読みます。`self-identity fqdn` は値を持たない行なので、機器の表の「ホスト名.ドメイン名」を自分の ID に入れます（`ip domain name` がなければ「読めなかった」に戻ります）。プロファイルの `keepalive <秒> retry <秒>` は、機器全体の `crypto isakmp keepalive` より先に使います
- **動的なクリプトマップ。** `ipsec-isakmp dynamic <名前>` の項目は、動的なマップの最初の項目の中身（トランスフォームセット・PFS・有効時間・アクセスリスト）を持つ、相手が `any` の行になります。鍵は `address 0.0.0.0` の鍵です。アクセスリストはなくてもかまいません（相手が言ってきた範囲を受け入れる行）
- **相手を名前で書いた行。** `set peer <名前>` は、相手アドレスの列に名前のまま入れます。鍵は `crypto isakmp key … hostname <名前>`（IKE 版 2 はキーリングの `hostname <名前>`）から読みます
- **相手を複数並べたクリプトマップ。** 2 行目以降の `set peer` は、1 行目の相手につながらないときに順につなぐ相手として、「予備の相手」（peer_backup）に並べます。読むのは、IKE の版 1 で ISAKMP プロファイルを使わない項目の、**鍵が 1 行目の相手と同じ**相手だけです（表は 1 行に鍵を 1 つ持ちます）
- **相手監視（IKE 版 1）。** `crypto isakmp keepalive` の 2 つ目の数は「再送間隔（秒）」です（回数ではありません。回数の列は NEC IX の書き方のためのものです）。`periodic` は「送り方」に入り、語がなければ機器の既定の on_demand を入れます
- **候補を並べた設定（別紙 A 3.20）。** 組み合わせを並べる書き方は、2 番目以降が「IPsec 追加の提案」（ipsec_proposals）の行になります（順番は 20・30… と振ります）: `set transform-set A B C …` の 2 番目以降（段 ipsec。6 つまで）、`crypto isakmp policy` の 2 番目以降（番号の小さい順。段 ike。**IKE の版 1 の全部の行**に同じ行が入ります。ポリシーは機器全体のものだからです）、最初の IKEv2 ポリシーの 2 つ目以降の `proposal`（段 ike。**版 2 の全部の行**に入ります）。1 つの提案に値を並べる書き方（IKEv2 のプロポーザルの `encryption aes-cbc-256 aes-cbc-128` など）は、1 つ目の値が IPsec の行、2 つ目以降がその行の「IKE 暗号（追加）」などの列に入ります。**値を並べたプロポーザルを、ポリシーの 2 つ目以降に置いた形は読みません**（そのプロポーザルの行と、ポリシーの `proposal` の行が「読めなかった」に残ります）。2 番目以降のトランスフォームセットの `mode` は、行の「IPsec のモード」（1 番目のトランスフォームセットの `mode`。行がなければ tunnel）と同じなら読みます（追加の提案の表にモードの列はなく、行のモードが全部の候補のモードです）。違うモードの `mode` の行は「読めなかった」に残ります
- **トランスフォームセットの `mode`。** `mode tunnel`・`mode transport` を「IPsec のモード」に入れます。行がなければ空（tunnel と同じ意味）です
- **トランスフォームセットの GCM と SHA-2。** `esp-gcm` は aes128gcm、`esp-gcm 256` は aes256gcm です（GCM は ESP ハッシュを並べられません。並べた行は「読めなかった」）。`esp-sha256-hmac`・`esp-sha384-hmac`・`esp-sha512-hmac` は ESP ハッシュの sha256・sha384・sha512 です
- **トンネル IF が相手に伝える範囲。** トンネル IF の `tunnel protection ipsec policy ipv4 <リスト>` は、「any any」の代わりに相手へ伝える範囲です。リストの行を、そのトンネルの IPsec の行の対象通信（ipsec_selectors）に入れ、リストはアクセスリストの表から外します（クリプトマップ型と同じ決まり）
- **IKE 版 1 の自分の ID。** ISAKMP プロファイルを使わない行は、機器全体の `crypto isakmp identity hostname` があれば、自分の ID を「ホスト名.ドメイン名」（`fqdn:…`）として読みます（`ip domain name` がなければ「読めなかった」に戻ります）。`address`（機器の既定）は空のままです。プロファイルの `self-identity address` は、その行が送り出す IF（クリプトマップを当てた IF・トンネルの送信元）のアドレスを `address:<アドレス>` として入れます
- **トンネル IF 型の行の ISAKMP プロファイル・IKEv2 プロファイル。** IPsec プロファイルの下の `set isakmp-profile`・`set ikev2-profile` と、`tunnel protection ipsec profile <名前> isakmp-profile｜ikev2-profile <名前>` の後ろの指定の、どちらも読みます（同じ意味として扱います）
- **NAT 越え。** 機器は、途中に NAT を見つけると自分で UDP に包みます（`crypto ipsec nat-transparency` の既定）。そこで、**IPsec の行の「NAT 越え」は、行がなければ既定値の true** です。`no crypto ipsec nat-transparency udp-encaps` があれば、全部の行が false になります
- **仮想テンプレートは、相手 any の 1 行です。** 機器がつないできた相手ごとに作る IF（Virtual-Access）は、表に持ちません。IKE 版 1 は、`virtual-template <数>` を持つ ISAKMP プロファイルと、そのキーリング（か機器全体）の「どの相手でも」の鍵（`address 0.0.0.0 0.0.0.0`）をつなぎます。版 2 は、`virtual-template <数>` を持つ IKEv2 プロファイルです。アドレスごとの鍵しかないひな形は、行にしません（「読めなかった」に残ります）
- **外側の VRF は、鍵と相手の見分け方がそろっているときだけ読みます。** トンネルの `tunnel vrf` と、キーリングの `vrf`（版 1）・IKEv2 プロファイルの `match fvrf`（版 2。`any` はどの VRF でも）が同じでなければ、行にしません（機器でもつながらない組み合わせです）。機器全体の `crypto isakmp key` は VRF なしの相手の鍵なので、外側の VRF がある行の鍵にはしません
- **IKEv2 ポリシーは、行の外側の VRF に当たるものを使います**: `match fvrf <その VRF>` のポリシー、なければ `match fvrf any` のポリシー。VRF なしの行は、`match fvrf` のない最初のポリシー、なければ `any` のポリシー
- **`ivrf` が外側と同じ・`vrf` が外側と同じなら、「内側の VRF」は空**（空 = 外側と同じ）です
- **`crypto isakmp key 6 <値>` の `6 <値>` は、鍵そのものではありません**（機器の中の親の鍵で暗号化した値）。セルにそのまま持ち、Cisco へはそのまま書き戻します。チェック V-283 が、どのセルがその形かを知らせます。対向の鍵の比較（X-305）は、この形のセルを比べません
- **L2TP を守る IPsec（L2TP/IPsec）。** 機器には、L2TP の設定から IPsec を指す行がありません。LNS（`accept-dialin` の `vpdn-group`）がある機器では、**「方式 policy・相手アドレス any・IPsec のモード transport」の IPsec の行のうち、名前の順で最初の行**を、LNS の行の「IPsec の設定名」に入れます（別紙 A 3.21。NEC IX の `ipsec policy transport <名前>` に当たるつながりを、表の上で持つためです）

### PPPoE

- **PPPoE。** プールの番号が同じ物理インタフェースと Dialer を 1 行にします。行の名前は Dialer の名前です（Cisco の PPPoE に名前はありません）。CHAP と PAP の両方の行があるときは、接続 ID とパスワードが同じときだけ読みます（違えば、関係する行が「読めなかった」に戻ります）
- **`dialer-group` と `dialer-list` は番号でつながります。** 番号は表に持たず、生成では PPPoE の行の順に 1、2、3 … と振ります。`dialer-group` があるのに同じ番号の `dialer-list` が読めないときは、その PPPoE の行を作りません（関係する行が「読めなかった」に戻ります）
- **`ppp authentication` の `callin` の有無。** `callin` 付きは「認証方式」だけ、なしは「相手も認証する」も有効にします。同じ Dialer に両方の行があるときは、行を作りません

### QoS

- **QoS の二段のポリシー。** 親のポリシーが `class class-default` だけで、その下が `shape average` と子の `service-policy` だけのときは、親を「IF 全体を絞る速さ」として適用の行（qos_bindings）に畳みます。適用の行のポリシー名は子の名前になり、親のポリシーの行は表から外します（親の行は「取り込み済み」のままです）。それ以外の二段の形（親にほかのクラスや動作があるもの、入力の向き）は、`service-policy` の行が「読めなかった」に戻ります
- **QoS の MQC より前の形。** 機器に名前がないものは、パックが名前を付けます。`rate-limit` はポリシー `rl-<IF の短い名前>-in|out`（`/` と `.` は `-` にします。例 `rl-Gi0-1-in`）（ACL 付きの行はクラス `rl-acl<番号>`、ない行は `default`）、`priority-list <n>` はクラスとポリシー `pq<n>`（条件の行ごとにキュー）、`queue-list <n>` はポリシー `cq<n>` とキューごとのクラス `cq<n>-<キュー>`、`tcp <ポート>`・`udp <ポート>` はリスト `pq<n>-tcp<ポート>` などです（送信元か宛先のどちらかがそのポートの通信に合う 2 行）。`default` の行は、そのクラスの最後の条件（すべての通信。順番は、ほかの条件の続きの 10 刻み）にします。`priority-list` に `default` の行がないときは、機器の既定（normal）の条件を足します
- **カスタムキューの帯域。** キューの `byte-count`（なければ 1500）を、使っているキューの合計で割った割合（% の整数。切り捨て、1 より小さければ 1）を帯域の % にします。機器はバイト数で順に送るので、**動きは近いものの同じではありません**。どのキューにも当たらない通信の行き先は、`default` の行がなければ書かれていません（機器の既定はキュー 1 ですが、足していません）
- **`traffic-shape rate` の単位**は bps とビットとして読みます（コマンドリファレンスの該当の章が取れず、設定ガイドの手順から読みました。下の「確かめていないこと」）
- **`random-detect` の語。** precedence で間引く形は、コマンドリファレンスが `prec-based`、IOS XE 17.x の設定ガイド（Queue Limits and WRED）が `precedence-based` です。どちらも「混む前に間引く」の precedence として読みます
- **`police` に動作がないとき。** `police <bps>`・`police cir percent <%>` に `exceed-action` がなければ、「超えたとき」は機器の既定の drop です（`defaults.yaml`）
- **QoS の DSCP・precedence の名前**（`ef`・`af41`・`critical` など）は数に直して入れます（別紙 A 5.2）。`class-default` は `default` という名前で入れます。`shape`・`police` の `k`・`m`・`g` の付いた値は bps に直します

### L2TP

- **L2 延伸（L2TPv3）は、つながった先まで読めたときだけ表に入ります。** `xconnect` → `pseudowire-class` → `l2tp-class` を名前でたどります。`encapsulation l2tpv3`・`ip local interface`・`protocol` の行がそろっていないクラス、`authentication` と `password` の片方しかないクラス、`manual` なのに `protocol none` でないクラスは行を作らず、関係する行がすべて「読めなかった」に戻ります。1 つの `pseudowire-class` を複数の IF が使うと、同じ設定の行が IF の数だけできます（設定名が同じ行になります）
- **`l2tp-class` の名前と `ip local pool` の名前は、表に持ちません。** 生成では、クラスに `pseudowire-class` と同じ名前、プールに `l2tp-<L2TP の名前>` を付けます
- **VPDN のグループは、LNS（`accept-dialin`）か LAC（`request-dialin`）のどちらかです。** 両方を持つグループ、`protocol l2tp` のないグループ、`vpdn enable` のない機器のグループは行を作りません。`accept-dialin`・`request-dialin` の下の行は、機器の出力どおり、グループの行より 1 段深い字下げで読みます（資料の設定例には字下げが 1 段のものがあり、その形は「読めなかった」になります）
- **LNS がある機器の、`password` で書いた権限なしのユーザは、L2TP の利用者として読みます**（ユーザの表ではなく「L2TP 接続ユーザ」に入ります。別紙 A 3.21）。CHAP にはパスワードそのものが要り、`secret`（ハッシュ）では確かめられないためです。トンネルの認証のために相手の名前で作ったユーザも、ここに入ります。LNS が 2 つ以上ある機器では、名前の順で最初の LNS に入れます。`secret` で書いたユーザと、権限（`privilege`）を持つユーザは、ユーザの表です
- **「トンネルの認証」は、`no l2tp tunnel authentication` がなければ有効です**（機器の既定）。有効で `l2tp tunnel password` がないグループは、「自分の名前（なければホスト名）のユーザのパスワードを使う」の意味で、パスワードの列は空になります
- **PPPoE を受けるポートは、機器に LAC がちょうど 1 つあるときだけ読みます**（Cisco は、PPPoE のグループと VPDN のグループを結び付けません）。グループの名前は表に持たず、生成では L2TP の名前にします

## 変更の投入の書き方（`change`。「ひな形から作る」の今との差）

`pack.yaml` の `change`（別紙 B 2.5）。設定モードへは `configure terminal`、抜けるのは `end`、ブロックを 1 段抜けるのは `exit`、行を消すのは `no` の形、`no` で始まる行は `no` を外して戻す（Configuration Fundamentals「Using the Cisco IOS Command-Line Interface」）。`address-family` は、ガイドの見本のコンフィグの形どおり `exit-address-family` で抜ける。`username` は `no username <名前>`、`banner` は `no banner <種類>`、`description` は `no description` で消す。

- **確かめていないこと**: `address-family` を `exit` でも抜けられるか。行の全部に `no` を付けた形が通らない命令が残っているか（実機で弾かれた行は、検証機のログのチェックで分かる）。保存のコマンドは付けない

## 端末ログの読み方

端末ソフトのログ（ログインから `show running-config` まで入ったもの）は、設定の部分だけを切り出して読みます。決まりは別紙 B 2.4、書いてある場所は `pack.yaml` の `session` です。

- **プロンプト。** 行の頭の「ホスト名」「かっこに入ったモード（あれば）」「`>` か `#`」です
- **設定を表示するコマンド。** `show running-config` と `show startup-config`、その短い形（`sh run`、`sho run`、`show run`、`show start` など。`show` は `sh` まで、後ろは `run`・`start` まで縮めた形）、頭に `do` を付けた形です。後ろに語が続く形（`show running-config all`、`| include …`、`interface …` など）は、全体が出ないので設定として読みません
- **ページ送りの跡。** ` --More-- ` です。跡だけの行は「無視（ページ送りの跡）」にし、跡の後ろに設定が続く行は、跡を取り除いて読みます（そのときは注意を出します）
- 同じログにコマンドが何回もあるときは、**`show running-config`（動いている設定）のうち最後のもの**を読みます。後ろに `show startup-config`（保存された設定）があっても、動いている設定を読みます（`pack.yaml` の `show_config` の `saved: true` が、保存された設定のコマンドの印です）。`show startup-config` しかないログは、それを読み、注意を出します（保存された設定は、動いている設定と違うことがあります）。どのコマンドの出力を読んだかは、注意に行番号と打った文字で出ます
- バナーの文面の中に、プロンプトと同じ形で始まる行（`rt-a01# …`）があっても、そこでは切りません（バナーが `end` より前に閉じているときです）。バナーの外の、プロンプトと同じ形で始まる行は、プロンプトとして設定の終わりにします。**途中で止めた表示**（`--More--` で止めた、など。`end` がありません）は、次のプロンプトの行で切り、「終わりの印の行がありません」の注意が出ます（後ろに `show running-config interface …` のような別の表示が `end` で終わっていても、そこまでを設定として読みません）

## 検証機のログの読み方

コンフィグを流したときの端末ログから、機器に弾かれたコマンドを探します（仕様書 11.6）。機器の返事の形は `errors.yaml` にあります。

- 資料で確かめた「弾かれた」形は 3 つ（`% Invalid input detected at '^' marker.`・`% Incomplete command.`・`% Ambiguous command:`）、「受け付けた後の通知」は `% Warning:` と鍵の生成の 2 つです。ほかの `%` の返事（アドレスの重なりなど）は「パックが知らないメッセージ」として、人が確かめる指摘（L-701）になります。機器のログの行（`%LINK-3-UPDOWN: …`）は返事として数えません
- プロンプトにかっこがある行（設定のモード）で打たれたコマンドを、生成したコンフィグの行と突き合わせます

## 値を入れない規則

別紙 B 3.2 で認められている 2 つの場合だけです。

| 規則 | 行 | 理由 |
|---|---|---|
| `bgp.af` | `router bgp` の下の `address-family ipv4` | 子の行を持つ入れ物の行 |
| `if.ipv4.none` | `no ip address` | 「ipv4 の列が空」と同じ意味の行 |
| `qos.policy` | `policy-map <名前>` | 子の行を持つ入れ物の行 |
| `qos.policy.police.conform` | `police` の下の `conform-action transmit` | 機器の既定の動作で、「列が空」と同じ意味の行 |
| `isakmp.keyring` | `crypto keyring <名前>` | 子の行を持つ入れ物の行 |
| `ikev2.keyring` | `crypto ikev2 keyring <名前>` | 子の行を持つ入れ物の行 |
| `time_range` | `time-range <名前>` | 子の行を持つ入れ物の行 |
| `mst` | `spanning-tree mst configuration` | 子の行を持つ入れ物の行 |
| `ospf.log_adjacency` | `router ospf` の下の `log-adjacency-changes`（`detail` なし） | 機器の既定の動作（隣接が上がった・落ちたときに記録する）で、「隣接の変化の記録」の列が空と同じ意味の行。`detail` と `no …` は列に入ります |
| `bgp.neighbor.activate` | BGP の `neighbor <IPv4 アドレス> activate` | 機器の既定の動作（IPv4 のアドレスファミリは、ネイバーごとに初めから有効）で、「列が空」と同じ意味の行 |
| `if.vrrp3.ipv6` | インタフェースの下の `vrrp <番号> address-family ipv6` | 子の行を持つ入れ物の行（VRRP の版 3 の IPv6 のグループ） |
| `eigrp.named`・`eigrp.named.if.default`・`eigrp.named.topology` | `router eigrp <名前>`、`af-interface default`、`topology base` | 子の行を持つ入れ物の行（EIGRP の名前付きの書き方） |
| `dx2.policy`・`dx2.policy.event`・`dx2.policy.class` | `policy-map type control subscriber <名前>`、その下の `event …`・`<番号> class …` | 子の行を持つ入れ物の行（M32） |
| `dx2.vlancfg` | `vlan configuration <VLAN>` | 子の行を持つ入れ物の行（M32） |
| `sw3.arp.acl`・`sw3.macacl` | `arp access-list <名前>`・`mac access-list extended <名前>` | 子の行を持つ入れ物の行（M32） |
| `sw3.dhcpclass.relay` | `ip dhcp class` の下の `relay agent information` | 子の行を持つ入れ物の行（M32） |

| `svc.copp` | `control-plane` | 子の行を持つ入れ物の行（下の `service-policy` が値を入れます。M31） |
| `zfw.policy` | `policy-map type inspect <名前>` | 子の行を持つ入れ物の行（下の `class type inspect <クラス>`・`class class-default` が行を作ります。M32） |
| `zfw.policy.app` | `policy-map type inspect <アプリケーション> <名前>` | 子の行を持つ入れ物の行（下の `class type inspect <アプリケーション> <クラス>`・`class class-default` が行を作ります。M32） |
| `zfw.regex` | `parameter-map type regex <名前>` | 子の行を持つ入れ物の行（下の `pattern <正規表現>` が行を作ります。M32） |

| `global.cef`・`global.cef6`・`global.classless` | `ip cef`・`ipv6 cef`・`ip classless` | 機器の既定の動作（有効）で、列が無くても同じ意味の行（`no` の形は「読めなかった」） |
| `rt3.subnet_zero` | `ip subnet-zero` | 機器の既定の動作（IOS 12.0 から有効。IP Addressing Services Command Reference の Command Default）で、列が無くても同じ意味の行（`no` の形は「読めなかった」）。M32 |
| `bgp.vpn` | `address-family vpnv4`・`vpnv6`（`router bgp` の下） | 下の行を持つ入れ物の行。値は下の `neighbor … activate` などが BGP VPN ネイバーの表に入れる。M32 |
| `keychain` | `key chain <名前>` | 子の行（`key <番号>`）を持つ入れ物の行 |
| `bgp.pg.activate` | BGP の `neighbor <ピアグループ> activate` | `bgp.neighbor.activate` と同じ（IPv4 は初めから有効） |
| `mg2.archive.log`・`mg2.kron.policy`・`mg2.eem.applet`・`mg2.ssh.pubkey`・`mg2.ssh.pubkey.user`・`mg2.line` | `archive` の下の `log config`、`kron policy-list <名前>`、`event manager applet <名前>`、`ip ssh pubkey-chain` とその下の `username <名前>`、`line aux 0` | 子の行を持つ入れ物の行（下の行が値を入れます。M32） |

IPv6 の規則（`acl6`・`dhcp6.pool`・`bgp.af6`・`ospf3.new.af`）は、下の「IPv6」の節の「読み方の決まり」にあります。

## 読んで、表には入れない語

| 行 | 捨てる語 |
|---|---|
| OSPF の `redistribute … subnets` | `subnets`（入れる列がありません） |
| `l2tp-class <名前>`、`protocol l2tpv3 <クラス>`、`l2tp hello <クラス>` | クラスの名前（生成では `pseudowire-class` と同じ名前にします） |
| `ip local pool <名前> …`、`peer default ip address pool <名前>` | プールの名前（生成では `l2tp-<L2TP の名前>` にします） |
| `password 0 <値>`（`l2tp-class` の下）、`l2tp tunnel password 0 <値>`、`username … password 0 <値>` | 種別の `0`（平文の印。L2TP のパスワードは種別なしで、利用者は `password 0` で書きます） |
| クリプトマップの `set peer <名前> dynamic` | `dynamic`（つなぐたびに名前を引き直す指定。入れる列がありません。生成では、名前の相手にいつも付けます） |
| `crypto isakmp key 0 <鍵> …`、キーリングの `pre-shared-key … key 0 <鍵>`・`pre-shared-key 0 <鍵>` | `0`（平文の印。生成では付けません） |
| `crypto ikev2 keyring` の下の `peer <名前>`、`crypto ikev2 policy <名前>`・`proposal <名前>`・`profile <名前>`、`crypto keyring <名前>`、`crypto isakmp profile <名前>`、`crypto dynamic-map <名前> <番号>` | 名前と番号（表に列がなく、生成ではパックが決めます） |
| アドレスの後ろの `255.255.255.255`（`crypto isakmp key … address`、キーリングの `address`、`match identity … address`） | 1 台を指すマスク（生成では、`match identity` にだけ付けます） |
| `tunnel protection ipsec profile <名前> isakmp-profile｜ikev2-profile <名前>` | 後ろの指定の位置（生成では、IPsec プロファイルの下の `set isakmp-profile`・`set ikev2-profile` として書きます） |
| `crypto isakmp identity hostname｜address` | 行そのもの（自分の ID の列に入れ、生成では、その行の ISAKMP プロファイルの `self-identity fqdn` として書きます。`address` は機器の既定なので、書きません） |
| `tunnel protection ipsec policy ipv4 <リスト>`、`match address <リスト>` | リストの名前（表に列がなく、生成では `ACL-<トンネル IF>`・`ACL-<マップ名>-<番号>` にします） |
| `crypto ikev2 proposal` の 2 つ目以降の名前、`crypto isakmp policy <番号>` の番号 | 名前と番号（順番だけを持ちます。生成では `IKEV2-PROP-2`…、10・20・30… と振ります） |

IPv6 の行で捨てる語は、下の「IPv6」の節の「読み方の決まり」にあります。

## 「無視」にする行

- `ignore.yaml`: `Building configuration...`、`Current configuration : … bytes`（表示上の行）、`version <数>`、`boot-start-marker`・`boot-end-marker`（機器が自動で付ける行。Configuration Fundamentals の `boot system` の項）、`end`（終わりの印）
- `exit-address-family`（終わりの印。VRF と BGP のブロックの中）
- `exit-vrrp`（終わりの印。VRRP の版 3 のグループの中。生成では必ず付けます）
- `vrf definition` の下の `address-family ipv4`（VRF で IPv4 を使う印。入れる列がありません。生成では必ず付けます。その下の `route-target` は読みます。`address-family ipv6` は読みません）
- 物理インタフェースの下の `pppoe enable`・`pppoe enable group global`（PPPoE を使う印。入れる列がありません。生成では必ず付けます）
- `!` で始まる行は区切りとして数えます
- IPv6 の行（`router ospfv3` の下の `exit-address-family`）は、下の「IPv6」の節の「読み方の決まり」にあります
- 機器が自分で作る証明書の置き場所（`crypto pki trustpoint TP-self-signed-<数>`）・証明書の中身（`crypto pki certificate chain`）・`ntp clock-period` は、下の「管理の残り」の節にあります（M32）

## 読まなかった行を機種固有の設定に（仕様書 14.44.2。2026-12-04）

下の各節の「読まない行」に挙げていた行のうち、表の列に当たらないものを、表「機種固有の設定」（platform_lines）に**機器の書き方のまま**入れ、Cisco へはそのまま書き戻すようにしました（別メーカーへは、今までの機種固有の設定と同じく書かずに知らせます: G-614）。語の意味は解釈しません。形は、2026-12-04 に cisco.com の公開コマンドリファレンスを開き直して、構文の行（キーワードと値の形）に合わせました（**実機の出力では確かめていません**）。規則は語のまとまり（`storm-control .+` など）ではなく構文の形で受けるので、書き間違いの行は「読めなかった」に残ります。

確かめた資料（分野ごと。どれも cisco.com の公開ページ）: Cisco IOS Interface and Hardware Component Command Reference（`carrier-delay`・`media-type`・`mdix auto`・`tunnel path-mtu-discovery`・`tunnel bandwidth`・`tunnel mode`・`logging event`・`card type`・`controller`・`network-clock`・`hw-module subslot`）、IPv6 Command Reference（`tunnel mode ipv6ip 6to4|isatap|6rd`・`tunnel 6rd`・`ipv6 nd …`・`ipv6 dhcp …`・`redistribute (IPv6)`・`port`・DHCPv6 のプールの `prefix-delegation`・`address prefix`）、IP Application Services（`ip directed-broadcast`・`ip icmp rate-limit unreachable`・`track … ip route … metric threshold`・`track … interface … ip routing`）、Security Command Reference A to C／D to L／M to R／S to Z（`crypto ipsec df-bit|fragmentation|nat-transparency|security-association lifetime`・`crypto isakmp fragmentation`・`ip verify unicast`・`ip virtual-reassembly`・`ip tacacs source-interface`・`ip inspect`・`parameter-map type inspect|inspect-global|inspect-zone`・`tcp idle-time`・`udp half-open`・`max-incomplete`・`match protocol … signature`・`ppp chap wait`）、Dial Technologies Command Reference（`dialer persistent|idle-timeout|in-band`・`dialer-list`・`ppp ipcp`・`ppp multilink`・`ppp mtu adaptive`・`ppp timeout retry`・`isdn switch-type`）、Configuration Fundamentals（`banner incoming|slip-ppp`・`boot system flash`・`diagnostic monitor interval`）、Embedded Syslog Manager（`logging rate-limit`・`logging discriminator`・`logging buffered discriminator`）、Basic System Management（`ntp server … ip|ipv6 <名前>`）、IP Addressing Services（`ip host`・`ip nat …`・`ip dhcp snooping`・`ip arp inspection`・`arp access-list`・`ip dhcp relay information trusted`・`update arp`・`import all`・`relay-information hex … bitmask`）、BGP／OSPF／EIGRP／RIP／Protocol-Independent／MPLS Command Reference（ルートマップの `set dampening|origin|level|automatic-tag|ip next-hop … peer-address`・`match route-type`・`network … backdoor`・`neighbor … maximum-prefix`・`bgp dmzlink-bw`・`max-metric router-lsa`・`timers pacing`・`area … range … cost`・`traffic-share min`・`eigrp default-route-tag`・RIP の `neighbor`・`offset-list`・`ip rip triggered`・`vpn id`・`route-target`・`maximum routes`）、QoS（`match packet length|discard-class|ip rtp|protocol http`・`random-detect dscp`・`police cir percent … pir percent`・`qos pre-classify`）、FHRP（`standby redirect|follow|use-bia`、VRRP の版 3 の行）、SNMP Support（`snmp trap link-status permit duplicates`）、CDP（`cdp advertise-v2|source-interface`）、LAN Switching（VLAN の `media`・`said`、`udld port`）、Catalyst 3850／2960-X／9300 の Command Reference（`storm-control`・`switchport port-security`・`pagp`・`lldp`・`ip verify source`・`power inline`・`vtp`・`spanning-tree …`・`errdisable detect cause`・`ip source binding`・`mac address-table …`・`monitor session`・`port-channel load-balance extended`・`ip pim query-interval … msec`・`ip pim accept-register`）、Bridging Command Reference（`bridge <番号> hello-time|forward-time|max-age`・`bridge-group …`）、Terminal Services（`transport-map type persistent`）、IP SLAs（`ip sla responder|reaction-configuration|enable reaction-alerts`）、IP Multicast: PIM Configuration Guide（`ip multicast boundary`・`ip pim rp-announce-filter|allow-rp`。コマンドリファレンスの項は見つからず、設定ガイドの構文の行）。

資料に見つからなかったので、読まないままにした形: `login on-failure|on-success log every`、`snmp-server engineID remote`、`crypto ipsec security-association lifetime days`（`days` は crypto map の下の `set security-association lifetime` だけ）、`banner prompt-timeout`、`platform trace`、`ispf`、`bgp bestpath as-path multipath-relax`、ゾーンの組の下の `platform inspect …`、DHCPv6 のプールの `link-address`、`ppp ipcp route default`、IF の下の `ip igmp snooping …`、`dot1q tunneling ethertype`（資料は `no` の形だけ）。見本は `tests/import/unread_top/`・`unread_routing/`・`unread_policy/`・`unread_more/`、`tests/render/` の同じ名前と `unread_failed/` です。

### 入れ方

- その行の規則は、同じかたまりの規則の**いちばん後ろ**にあります（`import/99_unread.yaml` と、各かたまりの規則の末尾の `u.` で始まる規則）。前の規則が読む行はそちらで読み、残った形だけがここに入ります
- 「かたまり」は、行が入るかたまりの最初の行です。**表から書くかたまり**（`router bgp <AS>`・`route-map <名前> permit <番号>` など）の中の行は、そのかたまりを書くテンプレートが、かたまりの終わりに書きます（`templates/plt_in.j2`。IF の下のかたまり〈VRRP の版 3 のグループ〉は `plt_in_if.j2`）。かたまりの最初の行は、テンプレートが書く形にそろえます（例: `class-map <名前>` は `class-map match-all <名前>`、RIPng は `ipv6 router rip ripng`、BGP の IPv4 は `router bgp <AS> / address-family ipv4`）
- そのかたまりが表に無いとき（行を消した・名前を変えた）は、理由を付けて止まります（G-601）
- 秘密の値を持つ行（`enable password`・`enable secret level`・`snmp-server user … remote … auth … priv …`・`crypto isakmp key … no-xauth`・IF の `ipv6 ospf encryption`・`ip nhrp authentication`）は、行の中の値を `<secret-1>`・`<secret-2>` … に置き換え、値は列「行の中の秘密」（秘密の列。パラメータブックと報告では伏せます）に持ちます。生成で元に戻して書きます（別紙 A 3.35）。かたまりの下の行をまとめて受ける所（`redundancy` などの下）は、今までどおり秘密の語を持つ行を読みません
- アクセスリストの行は、番号ごと持ちます。番号の無い行（`show running-config` が番号を出さない版）は、前の行の番号の後ろの番号（10 の次は 11、12 …）にして、書き戻しでもその位置に入るようにします（番号の無い行は、1 つのリストに 9 行まで）。IPv6 は `sequence <番号>` を付けます

### 読むようにした行

| かたまり | 行 | 入る所 |
|---|---|---|
| 機器の基本 | `banner incoming`・`slip-ppp`・`prompt-timeout`・`config-save`（文面ごと 1 行）、`logging rate-limit`（`console`・`except` 付き）・`no logging rate-limit`、`boot system flash <ファイル>`、`ip tacacs source-interface … vrf …`、名前の `logging host`・`logging host … discriminator`・`logging [buffered] discriminator …`、`login on-failure\|on-success log every <n>`、`snmp-server engineID remote …`、`ip host` のポートの形、`ip icmp rate-limit unreachable …`、`ntp server ip\|ipv6 <名前>` | いちばん上 |
| 回線のハードウェア | `card type …`、`controller <種類> <番号>`（下の行ごと。`controller Cellular` は今までどおり LTE の表）、`network-clock …`、`isdn switch-type …`、`hw-module …`、`diagnostic monitor …`、`platform trace …`、`transport-map type persistent ssh\|telnet <名前>`（下の行ごと） | いちばん上。カード・コントローラ・クロック・ISDN は IF より前に書きます（`templates/platform_pre.j2`） |
| IF の下 | `carrier-delay up\|down …`、`ip directed-broadcast <ACL>`、`ip verify unicast …`、`ip virtual-reassembly …`、`media-type …`、`tunnel path-mtu-discovery …`、`tunnel bandwidth …`、`snmp trap link-status permit duplicates`、`logging event …`、`dampening`、`qos pre-classify`、`dialer persistent`・`dialer idle-timeout <秒> either\|inbound`・`dialer in-band …`、`ppp ipcp …`・`ppp multilink …`・`ppp mtu adaptive`・`ppp chap wait`・`ppp timeout …`、`crypto ipsec df-bit`、スイッチポートの残り（`switchport trunk allowed vlan remove\|except`、`storm-control …`、`switchport port-security …`、`pagp …`、`lldp …`、`cdp …`、`ip verify source …`、`switchport host`、`bridge-group …`、`dot1q tunneling ethertype`、`spanning-tree …`、`udld …`、`mdix …`、`power inline …`、`ip igmp …`、プライベート VLAN の残り）、`ipv6 nd …`・`ipv6 dhcp client pd hint`・`ipv6 dhcp server automatic` などの残り、`ip pim …`・`ip multicast …`、`ip inspect … redundancy …`、`ip dhcp relay information …`、`ip rip triggered`、`standby <グループ> redirect\|follow`・`standby use-bia` | その IF |
| 全体の残り | `ip bgp-community new-format`、`dialer-list … protocol …`、`bba-group pppoe global`（下の行ごと）、`crypto isakmp fragmentation`、`crypto ipsec fragmentation …`、`crypto ipsec nat-transparency spi-matching`、`crypto ipsec security-association lifetime days\|kilobytes disable`、表に入らないトランスフォームセット（`esp-gmac`・`esp-seal`・`comp-lzs`・AH だけ。下の行ごと）、`ip nat …` の残り（`no-payload`・`vrf`・`reversible`・`type`・`outside source list`・`inside destination`・`translation max-entries` など）、VTP・スパニングツリー・`errdisable`・LLDP・CDP・`ip source binding`・`mac address-table …`・`bridge <番号> …`・DHCP スヌーピング・ARP 検査・`arp access-list`（下の行ごと）・`monitor session`・`port-channel load-balance` の残り、`ipv6 route` の残り、`ip pim …`・`ip multicast …` の残り、`ip extcommunity-list` の残り（名前で中に入って書く形は下の行ごと）、`ip sla responder`・`reaction-configuration`・`enable reaction-alerts`、`ip inspect …` の残り、`track … ip route … metric threshold`・`track … interface … ip routing`（下の行ごと）、表にしない種類のパラメータマップ（`inspect-zone`・`urlfpolicy` など）と URL フィルタのクラス・ポリシー（下の行ごと） | いちばん上 |
| VRF | `vrf definition` の下と `address-family ipv4\|ipv6` の下の `route-target`（向きの無い形も）・`maximum routes … reinstall`・`vpn id`・`mdt` など | そのかたまり（`vrf.j2`） |
| OSPF・OSPFv3 | `router ospf` の下の `area`・`distribute-list`・`max-metric`・`timers`・`ispf`・`graceful-restart` などの残り、`ipv6 router ospf`（`router ospfv3`）の下の `area … range … cost`・`redistribute … include-connected` などの残り | そのプロセス（`ospf.j2`・`ipv6.j2`） |
| RIP・RIPng | `router rip` の下の `neighbor`・`offset-list`・`maximum-paths` などの残り、`address-family ipv4 vrf …`（下の行ごと）、RIPng の `port`・`default-information only` など | そのプロセス（`rip.j2`） |
| EIGRP | クラシック・VRF・IPv6・名前付き（address family と `topology base`）の下の `traffic-share`・`offset-list`・`neighbor`・`metric`・`eigrp …`・`default-information`・`maximum-prefix`・`add-paths`・`bfd`・`dampening-…` などの残り、`af-interface default` の下の `passive-interface` 以外 | そのかたまり（`eigrp_topo.j2`・`eigrp_af.j2`・`eigrp.j2`） |
| BGP | `router bgp`・`address-family ipv4`・`address-family ipv4 vrf`・`address-family ipv6` の下の `neighbor …`・`bgp …`・`network … backdoor`・`aggregate-address …`・`default-information`・`timers` などの残り | そのかたまり（`bgp.j2`・`bgp_ipv6.j2`） |
| ルートマップ | `match …`・`set …` の残り（符号の付いた `set metric`、`set dampening`・`set level`・`set automatic-tag`・`set origin egp`・`set ip next-hop peer-address` など）、`description` | その番号の中（`route_policy.j2`） |
| アクセスリスト | 名前・番号・IPv6 のリストの行のうち、`eq` に 2 つのポート、TCP のフラグの組み合わせ・`match-all`、`option`・`ttl`・`reflect`・`evaluate`・`dynamic`、番号を確かめていないポートの名前（`non500-isakmp`・`tacacs-ds`・`drip`）、IPv6 の ICMPv6 のコード・`routing`・`flow-label`・`time-range`・名前の DSCP など | そのリスト（`policy.j2`・`ipv6.j2`。上の「入れ方」の番号） |
| QoS | `class-map` の下の `match …` の残り（`match protocol … <語>`・`match packet length`・`match discard-class`・`match ip rtp` など）、ポリシーのクラスの下の `random-detect dscp …`・`police … pir percent` などの残り | そのクラス（`qos.j2`。行のある `class class-default` は残します） |
| ファイアウォール | `parameter-map type inspect <名前>`・`inspect-global` の下の残り、`class-map type inspect` の下の `match protocol … signature` など、ゾーンの組の下の `platform inspect …` | そのかたまり（`zone_fw.j2`） |
| トンネルの種類 | `tunnel mode ipv6ip 6to4\|isatap\|6rd`・`tunnel mode gre ipv6`・`tunnel mode gre multipoint` | トンネルの表の「種類」（ipv6_6to4・ipv6_isatap・ipv6_6rd・gre_ipv6・gre_multipoint。別紙 A 3.40）。`tunnel 6rd …` と `ip nhrp …` は IF の機種固有の設定（6rd の行はモードの後ろに書きます） |
| 3 回目 | `tunnel mode ipv6ip auto-tunnel`（トンネルの種類 ipv6_auto）、`router ospfv3` の下の `address-family ipv4`（かたまりごと、別の `router ospfv3 <番号>` の下の機種固有の設定。生成は `ipv6 router ospf` の後ろ）、古い LTE の `chat-script`・`line <番号>/<番号>/<番号>`（下の `script dialer`・`modem` など）・IF の `encapsulation slip`・`async mode`、`pseudowire-class` の下の `ip tos`・`ip ttl`・`ip protocol`、`vpdn-group` の下の `session-limit`・`force-local-chap`・`lcp renegotiation`・`source-ip`・`l2tp tunnel …` | 構文は Dial Technologies・Terminal Services・OSPF・Wide-Area Networking・VPDN の Command Reference（README のこれまでの記録の資料） |
| 4 回目: 組にならなかった行 | 回線監視にならない `ip sla`（追う `track` が無い・`ip sla schedule` がずっと今からでない・`track … ip sla <番号>` に `state`／`reachability` が無い）を、`ip sla schedule`（`life`・`start-time pending\|now\|after\|random\|<時刻>`・`ageout`・`recurring`）と `track` の行ごと。PPPoE の行にならない Dialer の行（`encapsulation ppp`・`dialer pool`・`dialer-group`・`ppp authentication … callin`・`ppp chap hostname`・`ppp chap password`・`ppp pap sent-username … password`・`dialer idle-timeout`。パスワードは行の中の秘密）、プールを持つ Dialer の無い `pppoe-client dial-pool-number`、使われない `dialer-list`。メンバーの無い BGP のピアグループの行、AS 番号か `activate` の無い IPv6 の BGP ネイバーの行（パスワードは行の中の秘密）。RIP・EIGRP が動いていない IF の `ip rip …`・`ip hello-interval eigrp …` などと `ipv6 eigrp <AS>`、名前付き EIGRP の `af-interface <IF>` とその下の行、EIGRP の動いていない IF の `neighbor`、使われない `ip route static bfd`、表に入らない形のリストを指す `set comm-list … delete`。OSPFv3 の `area … encryption ipsec …`・`area … authentication ipsec …`（鍵は行の中の秘密）、クリプトマップの `set security-association idle-time <秒> [default]`・`set security-association replay disable\|window-size [N]`（表が行にしたクリプトマップの中。`ipsec.j2` がその中に書きます）、IF の `ipv6 rip <名前> default-information only [metric <n>]` | その行があった所（いちばん上・その IF・そのかたまり）。`ip sla`・`track`・`dialer-list`・`dialer pool`・`pppoe-client dial-pool-number` は、生成で表から書く番号と重なると止まります（G-601。`tracking.j2`・`interfaces.j2`・`ppp_global.j2`）。プールの `pppoe-client` を書き戻すときは `pppoe enable group global` を前に書きます。構文は IP SLAs Command Reference（`ip sla schedule`・`track ip sla`。`state`／`reachability` は省ける形）、IP Application Services Command Reference（`track ip sla`）、Dial Technologies Command Reference、BGP Command Reference、IPv6 Command Reference（`area encryption`・`area authentication`） |
| 5 回目 | 制御のポリシー（`service-policy type control subscriber`）の無いポートの `access-session port-control\|host-mode\|control-direction\|closed`（そのポート。表に入れると古い形 `authentication` で書き戻すことになるため）、LAC の下の PPPoE のグループの `ac name`・`sessions max\|per-mac\|per-vlan limit`（LAC が自分の名前で書く `bba-group pppoe <LAC の名前>` の中。`l2tp.j2`） | 構文はこれまでの記録の資料（Security Command Reference、Broadband Access Aggregation and DSL Command Reference） |
| 6 回目: IPsec・L2TP の組 | **IPsec は機器単位で全部か無し**: どこか 1 つでも表の行にならない（作業用の表の行・値をどの手順も使わない）か、下の形の行があると、IPsec の表の行を作らず、IPsec の行（`crypto isakmp …`・`crypto keyring`・`crypto ikev2 …`・`crypto ipsec …`・`crypto map …`・`crypto dynamic-map` と下の行、IF の `crypto map`・`tunnel protection …`・`tunnel vrf`）をすべて機器の書き方のまま順番どおりに入れます（鍵は行の中の秘密。アクセスリストはリストのまま）。下の形: ISAKMP ポリシーの `authentication rsa-sig\|rsa-encr\|ecdsa-sig`、範囲の `crypto isakmp key … address <アドレス> <マスク>`、`crypto isakmp identity dn`、キーリングの `local-address`・範囲の鍵、ISAKMP プロファイルの `description`・`ca trust-point`・2 つ目の `match identity`・`match identity group\|host domain\|user domain`・`match certificate`・`initiate mode aggressive`・`local-address`、IKEv2 キーリングの相手の `description`・`identity`、IKEv2 プロファイルの `description`・`identity local dn`・2 つ目の `match identity remote`・`match certificate`・`authentication … rsa-sig\|ecdsa-sig\|eap`・`pki trustpoint`・`virtual-template … mode auto`、IPsec プロファイルの `responder-only`・`set reverse-route`・`set security-association …`、クリプトマップの 2 つ目以降の `set peer … default`・`description`・`reverse-route`・`set reverse-route`、`crypto map … ipsec-manual`（`set session-key` の鍵は秘密）・`ipsec-isakmp profile`・`local-address`、2 つ目の IF の `crypto map`、`tunnel protection ipsec profile … shared`。IPsec でないトンネルの `tunnel vrf` は、その IF だけの行。`l2tp-class` の `digest [secret [0\|7] <値>] [hash md5\|sha]`・`[no] digest check`・`hidden`・`password 7 <値>`・`retransmit initial retries\|retries <回数>`・`retransmit timeout max\|min <秒>`・`timeout setup <秒>`・`cookie-size 4\|8` は、クラスを名指す `pseudowire-class` ごとに、パックが書く `l2tp-class <設定名>` の中 | いちばん上の `crypto …` の行は `ipsec.j2` が IF より前に書きます（4 回目までに読んだ `crypto isakmp fragmentation` なども）。IF の `tunnel protection`・`tunnel vrf` はトンネルの行の後ろ。構文は Security Command Reference（A to C: `authentication (IKE policy)`・`authentication (IKEv2 profile)`・`crypto keyring`・`crypto isakmp profile`・`crypto map (global IPsec)`・`crypto map local-address`、D to L: `description (IKEv2 keyring)`、I: `identity local`・`identity (IKEv2 keyring)`・`initiate mode`、K to L: `local-address`、M to R: `match identity`・`match (IKEv2 profile)`・`pki trustpoint`・`responder-only`・`reverse-route`、S to Z: `self-identity`・`set peer (IPsec)`・`set session-key`・`set reverse-route`・`set security-association replay window-size`・`tunnel protection`・`virtual-template (IKEv2 profile)`）、Wide-Area Networking Command Reference（`digest`・`hidden`・`password (L2TP)`）と設定ガイド「Layer 2 Tunneling Protocol Version 3」（IOS XE 16.6。`retransmit`・`timeout setup`・`digest check`、静的なセッションの例の `l2tp-class` の `cookie-size 8`。大きさは 4 か 8 バイト）。証明書を使う形（`ca trust-point`・`pki trustpoint`）のため、トラストポイント（`crypto pki trustpoint`。表 pki_trustpoints）は IPsec より前に書きます（`templates/pki.j2`。`source interface` だけは IF の後ろで同じかたまりに入り直して書きます） |
| 7 回目（2026-12-11） | IF の下の `encapsulation hdlc`・`isdn termination multidrop`・`isdn switch-type <種類>`・`mac-address <xxxx.xxxx.xxxx>`・`ip pim redundancy <名前> hsrp\|vrrp dr-priority <数>`、`line con 0`・`line aux 0`・`line vty …` の下の `exec prompt timestamp`・`no modem enable`（`modem enable`）、番号だけの `line <番号> [<番号>]`（下の行ごと。`no activation-character`・`activation-character <文字>` など） | IF の行はその IF の下（`if_platform.j2`）。線の行はかたまり `line con 0`・`line aux 0`・`line vty`（vty は範囲が分かれていても設定は 1 つなので範囲を書かない）の最後（`lines.j2`。vty は範囲ごとに）。番号だけの `line` はいちばん上のかたまり。構文は Interface and Hardware Component（`encapsulation`）、IBM Networking（`mac-address`）、`line` の項、IP Multicast: PIM Configuration Guide の「HSRP Aware PIM」「VRRP Aware PIM」とサポート文書「Troubleshoot HSRP Aware PIM」の行、Cisco 819 ISR Software Configuration Guide の既定の表示（`no modem enable`）、cisco.com の設定例の BRI の表示（`isdn termination multidrop`）。`exec prompt timestamp` はコマンドリファレンスに項が無く、Cisco コミュニティの文書の設定例の形で読みます（書き方のまま Cisco へ戻すだけ） |
| VLAN・DHCP | `vlan` の下の `media`・`said`・`ring`・`mtu` など、`ipv6 dhcp pool` の下の `prefix-delegation <プレフィックス> <DUID>`・`address prefix … lifetime`・`link-address` など（IF がプールを指すとき書きます）、`ip dhcp pool` の下の `update arp`・`import all`・`option …` の残り、`ip dhcp class` の `relay-information hex … bitmask …` | そのかたまり（`switch.j2`・`ipv6_global.j2`・`dhcp.j2`・`dhcp_class.j2`） |
| VRRP の版 3 | `vrrp <グループ> address-family ipv4\|ipv6` の下の `description`・`address … secondary`・`match-address`・`shutdown`・`track … shutdown`・`vrrs leader`、秒で割り切れない `timers advertise` | その IF のそのグループ（`interfaces.j2`。`timers advertise` の行があれば、表の広告間隔の行は書きません） |

### かたまりの中の行の形（4 回目に狭めたもの）

ルートマップ・BGP・VRF・OSPF・OSPFv3・EIGRP（`af-interface default` を含む）・RIP・RIPng・QoS のクラスとポリシー・DHCP と DHCPv6 のプール・VLAN・ファイアウォールのパラメータマップとクラスの、かたまりの中の残りの行は、語で始まる行をまとめて受けるのをやめ、コマンドリファレンスの構文の行（キーワードと値の形）だけを受けます。確かめた資料（cisco.com の ios-xml の Command Reference。章のファイル名）: IP Routing: BGP（bgp-a1・bgp-c1・bgp-m1・bgp-n1）、OSPF（m_ospf-a1・m_ospf-i1・m_ospf-s1）、EIGRP（ire-a1・ire-i1・ire-s1）、RIP（irr-cr-rip）、Protocol-Independent（iri-cr-a1・iri-cr-s1）、IPv6（ipv6-a1・ipv6-d2・ipv6-i4・ipv6-i5・ipv6-m1・ipv6-s6）、MPLS（mp-e1・mp-m1・mp-m2・mp-m3・mp-m4・mp-t1）、QoS: Solutions（qos-a1・qos-d1・qos-m1・qos-n1・qos-q1・qos-s1）、IP Addressing Services（ipaddr-a1・ipaddr-c1・ipaddr-l1・ipaddr-r1）、Security A to Z（sec-cr-a2・a3・d2・i1・k1・s1・t1・t2、pac_key_through_port_misuse・mab_through_mime_type・mitigation_through_outgoing）、LAN Switching（lsw-u1）、IP SLAs（sla_i1・sla_s2）、IP Application Services（iap-t1）。RIP の `address-family ipv4 vrf` は見出しが無く、RIP の Command Reference の `timers basic` の例にある形です。

資料に見つからず、読まない（「読めなかった」に戻した）形: ルートマップの `description`・`set global`（資料は `set ip global next-hop`）・`set ip df`・`set as-path prepend last-as`・`set metric +<n>`（資料は符号の無い値か負の整数）、BGP の IPv6 の `aggregate-address <プレフィックス>/<長さ>`、OSPF（版 2）の `graceful-restart`・`event-log`・単独の `prefix-priority`・`ispf`、EIGRP の `stub-site`、VRF の `mdt default`（IP Multicast の資料が読めませんでした）・`vnet tag`、DHCP のプールの `utilization mark`（資料の見出しは `override utilization`）・`subnet prefix-length`・IPv4 のプールの `vrf`・DHCPv6 の `vendor-specific`、パラメータマップの `vrf`・`multi-tenancy`・`open-ports`・`per-filter`・単独の `aggressive-aging`（資料は `max-incomplete … aggressive-aging` と `per-box aggressive-aging` だけ）、VLAN の `ste`・`lldp`・`et-vlan`・`gr-vlan`、RIP の値 1 つだけの `distance <n>`（資料は `distance <n> <アドレス> <ワイルドカード> [ACL]`）。

### 読まないまま残したもの

次は、今までどおり「読めなかった」に出ます（黙って落としません）。この節より下の各節の「読まない行」の表は、2026-12-04 より前に書いたものです。上の表で読むようにした行は、そちらでは読まないと書いてあっても読みます。

| 行 | 理由 |
|---|---|
| 公開資料で形を確かめられなかった行（`platform console`・`pnp profile`・`no ip gratuitous-arps`・`upgrade fpd auto`・`facility-alarm`、`ip access-list log-update threshold`、動作と番号の無い `route-map <名前>`、`ppp authentication ms-chap-v2` にほかの方式を並べた形、`ppp lcp echo`、`mls qos trust device` の `cisco-phone` 以外、`track <番号> ip sla <番号>`（省いたときの見方）、IPv6 の IPsec、MAP-E、`ospfv3 … area … ipv6` の語順、`icmp-echo <IPv6> source-ip`、AH の SHA-2 など） | 下の各節と「公開資料で確かめられず、読まないもの」のとおりです |
| 機器の設定に出ない行（`switch <番号> priority\|renumber`、`udld reset`、`privilege … reset`、`ip access-list resequence`、`time-range` の 2 行目の `absolute`、`ip ssh pubkey-chain` の `key-string` の中身） | EXEC のコマンドか、機器が 1 つしか持たない・別の形で保存する行です |
| 1 つのアクセスリストで 10 行目以降の、番号の無い表に入らない行。IPv6 のリストで、大きい番号の行の後ろの番号の無い行 | 書き戻したときの位置を決められません |
| 2 つ目以降の RIPng のプロセス、VRF の違う `ip name-server`、0 番から始まらない `line vty` で下の行が違うもの | 表が 1 つしか持てない形です（下の各節のとおり） |
| L2TP の `l2tp-class` の下の `receive-window` | 設定ガイド（Layer 2 Tunneling Protocol Version 3、IOS XE 16.6）は受け取りの窓を文で述べるだけで、行の形がありません。コマンドリファレンスの頁も開けませんでした |
| IPsec のかたまりの中で、6 回目の形にも無い行 | 資料で形を確かめていない行です。その行だけが「読めなかった」に出ます（ほかの IPsec の行の扱いは変わりません） |
| LTE の `profile id … authentication chap\|pap … username … password …` | 利用者名とパスワードの書き方を公開資料で確かめられません（下の「携帯の回線（LTE）」の節） |

## 読まない行（「読めなかった」として画面に出ます）

**2026-12-04（仕様書 14.44.2）から、この節と下の各節の「読まない行」に挙げた行の多くを、上の「読まなかった行を機種固有の設定に」の節のとおり、表「機種固有の設定」に機器の書き方のまま読みます。今も読まないのは、その節の「読まないまま残したもの」です。** 以下は、それまでの記録です。

当たる規則がない行は、黙って落とさず、「読めなかった」の一覧に出ます。分野ごとの、読まない書き方とその理由です。VLAN とスイッチ、IPv6、ルートマップ・BGP・OSPF のそのほかの行は、それぞれの節の「読まない行」にあります。

### 機器の基本

- `enable password`（読むのは `enable secret` だけです）
- `banner incoming` など、motd・login・exec 以外のバナー
- `line con 0` の下の、下の「管理の残り」の節にも無い行（M32 から `privilege level`・`stopbits` などを読みます）
- 管理の設定のうち、`logging rate-limit all …`・`console …`、`boot system flash <ファイル>` の 2 語の形、`ip tacacs source-interface … vrf …`、AAA の方式の `krb5` など表に無い語（`login block-for`・SNMPv3 のグループとビューなどは M32 から読みます。下の「管理の残り」の節）
- 0 番から始まらない `line vty` の範囲のうち、下の行が 0 番からの範囲と違うもの（その範囲の行ぜんぶ。上の「読み方の決まり」）
- 先に読んだ行と VRF が違う `ip name-server`（DNS サーバは、全部が同じ VRF か、全部が VRF なしです）
- 名前で書いた `logging host`（アドレスの形だけを読みます。名前で書いた `ntp server` は M32 から読みます）

### インタフェース・トンネル・PPPoE

- `pppoe-client dial-pool-number` の後ろの語を、コマンドリファレンスの順（`dial-on-demand` → `restart <秒>` → `service-name <名前>` → `mac-override`）と違う順に並べた形
- `dialer-list <番号> protocol ip deny`・`access-group` の形と `ip` 以外のプロトコル、`dialer idle-timeout <秒> either|inbound`
- `bba-group pppoe global`（PPPoE を使うポートの `pppoe enable group global` と見分けられません）と、`bba-group` の下の `virtual-template` 以外の行
- GRE など IPsec でないトンネルの `tunnel vrf`（下の「IPsec」）

### 経路・VRF・OSPF・BGP

- 向きの語（`export`・`import`・`both`）を省いた `route-target`、`vrf definition` の下の `address-family ipv6`
- OSPF の `area <エリア> default-cost`（IPv4 の OSPF には、規則がありません）
- BGP の `redistribute ospf <番号> match …` など、番号の後ろに語が続く形
- VRRP の版 3 のグループの下の `address <アドレス> secondary`（IPv4 の 2 つ目の仮想 IP）・`address <アドレス>`（ipv4 で primary のない形）、`description`、`match-address`、`shutdown`、`track <番号> shutdown`、`vrrs leader`、`fhrp delay`。入れる列がありません。IPv4 のグループの `timers advertise` で 1000 で割り切れない値（表の広告間隔は秒です）も読みません

### 経路制御の方針

- ルートマップの下の、列のない行: `set dampening`・`set level`・`set automatic-tag`・`set origin egp`、`set ip next-hop` の `peer-address`・`verify-availability`・`recursive`、`match as-path` に番号を 2 つ以上並べた形
- 動作と番号を省いた `route-map <名前>` の行（機器は `permit 10` を補って表示するはずですが、資料の文では確かめていません）
- `ip bgp-community new-format`
- 符号の付いた `set metric`、`match ip route-source`・`match local-preference`・`match extcommunity`、拡張コミュニティのリスト（`ip extcommunity-list`）などは、下の「経路制御・BGP・OSPF の残り」の節の「読まない行」にあります

### アクセスリスト・NAT・回線監視・DHCP

| 行 | 理由 |
|---|---|
| ポートの名前のうち、番号を確かめられなかったもの（UDP の `non500-isakmp`・`tacacs-ds`、TCP の `drip`・`tacacs-ds` など） | IOS のコマンドリファレンスは名前だけを並べていて、番号がありません。ほかの製品の資料で見た番号は、確かめたことにしていません |
| `eq`・`neq` にポートを 2 つ以上並べた形（`eq ftp ftp-data`） | 設計データのポートの列は、値が 1 つか範囲です |
| TCP のフラグの `match-all`・`match-any` の形（`match-all +ack -syn`）、フラグを 2 つ以上並べた形 | 複数のフラグを組み合わせた条件は、列で表せません（NEC IX も 1 行に 1 つです） |
| アクセスリストの `option`・`ttl`・`reflect`・`evaluate`・`dynamic`、オブジェクトグループの行の ICMP の種類・`fragments`・DSCP など（M31 で読むのは、アドレス・ポート・`established`・`log`・`log-input`・`time-range`） | 入れる列がありません |
| `time-range` の下の `absolute` の 2 行目以降 | 機器が 1 つしか持てません |
| `track <番号> ip sla <番号>`（`state` も `reachability` もない形） | 省いたときにどちらになるかを、コマンドリファレンスで確かめられていません。IP Application Services Command Reference の章「threshold metric through track timer」の `track ip sla` の項は、構文の行で 2 つの語を省けることを示し、既定を「IP SLAs の追跡は無効」と書いているだけで、省いたときにどちらを見るかは書いていません |
| `ip sla schedule` の、`life forever start-time now` 以外の形（開始を遅らせる・寿命がある・`recurring`） | ずっと動かす監視ではないので、回線監視の行にしません |
| `track … ip route … metric threshold`、`track … list threshold …`、`object <番号> not`、`track … interface … ip routing` | 入れる列がありません |
| NAT の `no-payload`・`vrf`・`redundancy`・`add-route`・`reversible`、`ip nat pool` の `type`、`ip nat outside source list\|route-map …`（動的）、`ip nat inside destination …`、`ip nat translation max-entries …`（資料の形は `all-host`・`list` などの語が要り、語のない形を確かめられませんでした） | 入れる列がありません（`no-alias`・`route-map`・`ip nat outside source static` は M31 から読みます） |
| IPv6 のアクセスリストの ICMPv6 のコード（`<種類> <コード>` の形）、`time-range`・`routing`・`mobility` など | ICMPv6 のコードは、IPv6 の行での書き方を資料で確かめていません（値があれば G-602 です）。ポートの名前（IPv4 と同じ語）・TCP のフラグ（1 行に 1 つ）・`log-input` は読みます |

### IPsec

- 相手を複数並べたクリプトマップのうち、**2 行目以降の `set peer … default`**、**ISAKMP プロファイル・IKE 版 2 の項目の 2 行目以降の `set peer`**、**鍵が 1 行目の相手と違う相手**: 相手ごとの鍵・ID を持つ列がありません（1 行は、鍵 1 つ・ID 1 組です。プロファイルを使う項目は、相手ごとに `match identity` と鍵が要り、1 行に写せません）。その `set peer` の行と、その相手の鍵の行が「読めなかった」に残ります。IKE 版 1 で ID のない項目の、同じ鍵の相手は「予備の相手」として読みます（1 行目の `default` は「つなぎ直しは最初の相手から」）
- **仮想テンプレートのうち**、IKEv2 プロファイルの `virtual-template <数> mode auto`（トンネルの種類を機器が選ぶ形）、相手ごとに鍵の違うキーリング（アドレスごとの鍵）で 1 つのひな形を使う形、`match identity group`（Easy VPN）: 行は「相手 any・鍵 1 つ」で、相手ごとの値を持てません。ISAKMP プロファイルの `vrf` をひな形と組にした形は、`vrf` の行だけが「読めなかった」に残ります（トンネル IF 型の内側は、ひな形の `vrf forwarding` で持ちます）
- **VRF のうち**、IKEv2 ポリシーの `match address local`（そのポリシーが当たる IKE 版 2 の行は、行にしません。「読めなかった」に戻ります）、IKEv2 プロファイルの `ivrf global` を VRF の中の IF のクリプトマップで使う形（「内側は VRF なし」を表す語がありません。行にしません）、GRE など IPsec でないトンネルの `tunnel vrf`（トンネルの表に外側の VRF の列がありません。IPsec の行の列です）
- **証明書・EAP**（`authentication … rsa-sig`・`eap`、`pki trustpoint`、`crypto isakmp policy` の `authentication` が `pre-share` でないもの、`crypto isakmp identity dn`）: 表にしません。認証に使う証明書は、機器の中で鍵を作り、認証局に登録して入れるもので（`crypto pki …` の手順と、機器の外の認証局）、コンフィグの行を表に写しても、別の機器では動きません。EAP は、利用者の確かめを外のサーバ（AAA）に任せる設定で、同じく機器の外に及びます。このパックが扱う認証は、事前共有鍵だけです
- **IPv6 の相手・ID・対象通信**（`tunnel mode ipsec ipv6`、`crypto isakmp key … address ipv6 …`、キーリングの `pre-shared-key ipv6 …`、`match identity address ipv6 …`、`tunnel protection ipsec policy ipv6`、`crypto map ipv6 …`）: 読まず、書きません。表は相手・対象通信を IPv4 で持ちます。そのうえ、公開資料の書き方がそろいません: `crypto isakmp key` は、構文の行が `{address <アドレス> | ipv6 <アドレス>/<長さ>}`、例が `address ipv6 <アドレス>/<長さ>` です。キーリングの IPv6 の例は `key` のないまま印刷されています。IKEv2 のキーリング・プロファイルの「ipv6-address prefix」は、区切りが空白か `/` かを決められる例がありません。確かめられた形（IKE 版 1 の機器全体の鍵とトンネル IF）だけでは、NEC IX との往復を作れませんでした
- **マルチポイント GRE と NHRP（DMVPN）**（`tunnel mode gre multipoint`、`ip nhrp …`、`tunnel protection ipsec profile <名前> shared`）: 表にしません。NEC IX にも似た機能（ダイナミック VPN: `tunnel mode mgre ipsec-ikev2`、`nhrp nhs`、`nhrp local`）がありますが、メーカーの機能説明書に「IX と WA のみ接続可能です。それ以外の装置とは接続できません」とあり、Cisco の DMVPN とはつながりません。設定の考え方も違います（NEC IX は IKEv2 だけ・ハブに NHRP の設定が要らない・LAN 側の IF を `nhrp local` で指す。Cisco は NHRP の網番号・認証・対応づけを両側に書く）。片方を読んでもう片方へ書く決まりを作れないので、どちらのパックも読みません（表にするなら: トンネルの種類に `mgre` を足し、NHRP の表を「トンネル IF・役割（hub／spoke）・ハブのトンネル内アドレス・ハブの外側アドレス・保持時間・網番号・認証の文字列・ショートカットを使う」で持つ案。同じメーカーどうしの移し替えにしか使えません）
- **グループ鍵の VPN（GETVPN）**（`crypto gdoi group …`、`crypto map <名前> <番号> gdoi`）: 鍵サーバが配る鍵で守る別の仕組みで、相手 1 つ = 1 行の表に写せません
- **AH の SHA-2 の語**: メーカーの公開資料に見つかりません。コマンドリファレンス（A to C、2021-01-11）の「Allowed Transform Combinations」の表の AH は `ah-md5-hmac`・`ah-sha-hmac` だけです。AH ハッシュ sha256 以上の行は生成で止まります
- **IKE 版 1 の「NAT 越えを必ず使う」**: 当たる行が公開資料にありません（`crypto ipsec nat-transparency` は `spi-matching`・`udp-encaps` の 2 つだけ）。値があれば G-602 です。版 2 は IKEv2 プロファイルの `nat force-encap` で読み書きします
- 値を並べた IKEv2 プロポーザルを、ポリシーの 2 つ目以降に置いた形（「組み合わせの並び」の中に「値の並び」が入り、行に書けません）、7 つ以上のトランスフォームセットを並べた行（機器が受け付けるのは 6 つまで）
- `crypto map … ipsec-isakmp profile <名前>`（マップのひな形）、`ipsec-manual`、IKEv2 のキーリングの `identity`・`description`、プロファイルの `description`、`identity local dn`、`match identity remote … domain`、`match identity group`、`crypto ipsec nat-transparency spi-matching`、`crypto isakmp key … no-xauth`、`crypto isakmp fragmentation`・`crypto ipsec fragmentation`、IF の下の `crypto ipsec df-bit`、クリプトマップの下の `set security-association idle-time`・`set security-association replay …`
- トランスフォームセットの `esp-gmac`・`esp-seal`・`comp-lzs`、ESP を持たない（AH だけの）トランスフォームセット、`set security-association lifetime days`・`kilobytes disable`

### QoS

- `match protocol <名前>` の後ろに語が続く形、`random-detect dscp <値> <しきい値> …` などのしきい値の行、ミリ秒でバーストを書く `shape … percent`・`police cir percent` の形、`pir percent`、`set-dscp-transmit`・`set-prec-transmit` 以外の印を付ける動作、`match ip rtp`・`match packet length`・`match discard-class`
- インタフェースの下の `qos pre-classify`（トンネルで、アドレスやポートで見分けるときに要る行です。入れる列がなく、生成もしません。要るときは追加コンフィグに書いてください）
- 二段のポリシーのうち、「読み方の決まり」の「QoS の二段のポリシー」の形でないもの（`service-policy` の行が「読めなかった」に戻ります）

### L2TP

見本は `tests/import/l2tp/input.txt` です（別紙 A 3.21）。

- `l2tp-class` の下の `digest`・`hidden`・`cookie size`・`retransmit`・`timeout setup`・`password 7 <値>`（暗号化した形）
- `pseudowire-class` の下の `ip tos`・`ip ttl`・`ip protocol`、`encapsulation mpls`
- `xconnect` の行の `sequencing`、MPLS の形、`backup peer`
- `vpdn-group` の下の `session-limit`、`force-local-chap`、`lcp renegotiation`、`source-ip`、`l2tp tunnel hello` などの `l2tp tunnel …`（読むのは `l2tp tunnel password [0] <値>` と `no l2tp tunnel authentication` だけです。`l2tp tunnel password 7 <値>` は、読み書きを確かめていない形です）、`l2tp security crypto-profile`、`initiate-to` の `limit`・`priority` と 2 つ目以降、`dnis`、`request-dialout`・`accept-dialout`、`protocol` の `l2tp` 以外
- `vpdn-template`、`vpdn search-order` などの `vpdn …`
- Virtual-Template の下の `encapsulation ppp`、`no peer default ip address`、`ppp authentication` のほかの形（`callin`・リスト名・`eap`・`ms-chap`）、`ppp ipcp dns` の `accept` などの付いた形
- `ip local pool` の 2 行目以降と `group` などの付いた形
- LAC を通さずに自分で PPPoE を終える形（利用者とアドレスの払い出しを持つ `bba-group`）

## コンフィグの生成

「対応一覧」の表を生成します。生成した文面は、同じパックで取り込み直して設計データと比べます（往復の確認）。VLAN とスイッチ、IPv6、ルートマップ・BGP・OSPF のそのほかの行の書き方は、それぞれの節にあります。

節の順: `system`（ホスト名・特権パスワード・時刻帯・DNS・ユーザ・時刻の付け方）→ `vrf` → `ipv6_global`（`ipv6 unicast-routing` と DHCPv6 のプール）→ `ipsec`（IKE・トランスフォームセット・プロファイル・クリプトマップ。それを指すインタフェースより前）→ `qos` → `l2tp` → `switch`（VLAN・スパニングツリー・ブリッジ）→ `interfaces`（PPPoE もここ）→ `tracking`（回線監視）→ `routing` → `ospf` → `bgp` → `ipv6`（IPv6 の経路・OSPFv3・プレフィックスリスト・フィルタ）→ `policy`（時間帯・アクセスリスト・プレフィックスリスト）→ `route_policy`（AS パスのリスト・コミュニティのリスト・ルートマップ）→ `nat` → `dhcp` → `services`（syslog・SNMP・NTP・機器内のログ）→ `extra`（追加コンフィグの既定の位置）→ `lines`（バナー・`line con 0`・`line vty`）→ `footer`（`end`）。

表の行は、キーの自然な順（`GigabitEthernet0/2` は `GigabitEthernet0/10` より前。`Loopback0` は `GigabitEthernet…` より後）で書きます。

### 機器の基本

| 項目 | 書き方 |
|---|---|
| ハッシュ化された秘密（特権パスワード・ユーザ） | ハッシュの始まりで種別の番号を決めます。`$1$` → `5`、`$8$` → `8`、`$9$`・`$14$` → `9`。それ以外の始まりはエラーにします（別メーカーのハッシュは引き継げません） |
| 平文の秘密 | `secret 0 <値>` と書きます。形が空のセルは平文として扱います。「元に戻せる形で持つ」が有効なユーザは `password 0 <値>`（形が encrypted なら `password 7 <値>`）と書きます（PPP の CHAP の相手のユーザ。`secret` では通りません） |
| ユーザの権限 | `admin` は `privilege 15`、数はそのまま。`operator` に当たる数は決めていないので、新しいメーカーに同じ語がないエラー（G-603）になります。数で書いてください |
| 時刻帯 | 「名前 +時[:分]」の形（`JST +9` → `clock timezone JST 9 0`）。名前のない形はエラーにします |
| バナー | 「バナー（接続したとき）」は `banner motd`、「バナー」は `banner login`、「バナー（ログインの後）」は `banner exec` で書きます。区切りの文字は `#` `@` `%` `~` `\|` のうち文面にない最初のものを使います |
| リモート接続 | 「線の範囲」の範囲ごとに、同じ設定を書きます（`0-4, 5-15` なら `line vty 0 4` と `line vty 5 15`）。空なら `line vty 0 4`（どの機器にもある 5 本）です。0 番から始まって 4 番を超える 1 つの範囲（`0-15`。人が書いた値や、全部の線を 1 つの範囲で出す別メーカーの値）は、`0-4` と `5-15` に分けて書きます（機器の出し方に合わせます。知らせは出しません）。**5 番以降の線は、書いた番号まで機器に作られます**。機種が持てる本数を超えた行は機器が弾くので（検証機のログのチェックで分かります）、新しい機器の線を減らすときは「線の範囲」を直してください。番号の範囲として読めない値は、理由を付けて止めます（G-601）。認証 `aaa` は、「AAA のリスト」があれば `login authentication <リスト>`、空なら何も書きません（AAA の default のリストを使います）。「AAA を使う」が有効でなければエラーです。認証 `password` にはログインのパスワードが要ります |
| AAA（別紙 A 3.29） | 節 `mgmt` に、サーバ（名前のあるもの → 名前の無いもの）、サーバグループ、方式の順に書きます（グループがサーバを名前で指すため）。名前がアドレスのサーバは 1 行の `tacacs-server host`・`radius-server host`、「グループの中だけのサーバ」はグループの `server-private` で書きます。鍵は `key 0 <平文>`・`key 7 <値>`。別メーカーの暗号化した形は止めます。表に無い方式の語・サーバの無いグループも止めます |
| 管理の残り | 節 `mgmt` に、`service` の行・`boot system`・DNS・Web の管理・ログ・SNMP の通知・NTP・時刻・`archive` を書きます。NTP の鍵は節 `services` に（`ntp authenticate`・鍵・`trusted-key`・サーバの `key`） |
| syslog | ファシリティ・重要度・送信元 IF は機器に 1 つなので、全部の行で同じ値でなければエラーにします |
| SNMP | 通知の送信元 IF も機器に 1 つです（そろっていなければエラー）。通知先の版 3 は書けません（エラー）。通知先のコミュニティは必須です |
| NTP | 送信元 IF が全部の行で同じなら `ntp source`、違えばサーバごとの `source` で書きます |
| 時刻の付け方・パスワードの暗号化・機器内のログ | 節 `system` に `service timestamps`・`service password-encryption`、節 `services` に `logging buffered` を書きます |
| バナーとコンソール | 節 `lines` に、バナー（motd → login → exec の順）と `line con 0` を書きます。`line con 0` に書くのは `exec-timeout` だけです |

取り込みとの関係: `ntp server`・`logging host` は、取り込みがアドレスの形だけを読みます。名前で書いたサーバは、往復の確認で指摘になります。

- **自動で置き換えて知らせるもの**（`adapt.yaml`。G-614 の警告）: ログの時刻の付け方 `time` → `datetime`。機器内ログの `cyclic`（いつもそうなので書きません）。「NTP サーバとして動く」「転送のキャッシュ」「転送のキャッシュ（IPv6）」（Cisco に行がありません）
- **書けないもの**（理由を付けて止まります。G-601）: 別メーカーの機器が暗号化した形の秘密（平文を入れ直します）。ハッシュなのに「元に戻せる形で持つ」が有効なユーザ。機器内ログの `one_time`
- **書けない列**（値があれば G-602）: ログの対象ごとの重要度（log_subsystems）

### インタフェース・トンネル・PPPoE

| 項目 | 書き方 |
|---|---|
| インタフェース | 有効な IF には `no shutdown`、無効な IF には `shutdown` を必ず書きます。アドレスのない IF に `no ip address` は書きません。VRF は `vrf forwarding` の形で、アドレスより前に書きます |
| トンネル | トンネル IF の下に `tunnel source`・`tunnel destination`・`tunnel key`（種類が gre のときだけ）・`keepalive <間隔> <回数>`（2 つは組）。種類が gre なら `tunnel mode` の行は書きません（機器の既定）。ipip は `tunnel mode ipip`、ipsec は `tunnel mode ipsec ipv4` と `tunnel protection ipsec profile <名前>`（IPsec の表に、そのトンネル IF の行が要ります。送信元と宛先は ipsec でも必須です）。l2tpv3 は新しいメーカーに同じ語がないエラー（G-603） |
| PPPoE | 論理 IF は `Dialer1`〜`Dialer255`。その番号をプールの番号に使います（表に番号の列がありません）。物理 IF の下に `pppoe enable group global` と `pppoe-client dial-pool-number <番号> [service-name <名前>]`、Dialer の下に `encapsulation ppp`・`dialer pool <番号>`・認証の行を書きます。物理 IF と論理 IF は、どちらもインタフェースの表に行が要ります。同じ物理 IF・同じ論理 IF を 2 つの行で使うと止まります |
| PPPoE の認証 | 認証方式があれば `ppp authentication <方式> callin`（chap_pap は `chap pap`）。「相手も認証する」が有効なら、`callin` を付けません。chap は `ppp chap hostname`・`ppp chap password`、pap は `ppp pap sent-username … password …`、chap_pap と空は両方を書きます。パスワードは平文で、種別の番号を付けません |
| PPPoE のアドレス・MTU | 論理 IF のインタフェースの行に書きます（アドレス `negotiated` → `ip address negotiated`、MTU → `mtu`、IP MTU → `ip mtu`、MSS → `ip tcp adjust-mss`） |
| PPPoE のつなぎ方 | 物理 IF の `pppoe-client dial-pool-number <番号>` の後ろに `dial-on-demand`・`restart <秒>`・`service-name`（空白があれば引用符で囲みます）・`mac-override` の順で書きます。「つなぐきっかけの通信」があれば Dialer の下に `dialer-group <n>`、IF の後ろに `dialer-list <n> protocol ip permit`（値が `ip`）か `… list <番号>`（値が ACL の番号。名前は止まります）を書きます。番号 n は、PPPoE の行の順に 1、2、3 … と振ります |
| PPPoE で書けない列 | 「デフォルト経路を作る」「監視間隔」（値があれば G-602）。デフォルト経路は、出力 IF を Dialer にしたスタティックルートの行で書いてください。「無通信で切る時間」は、Dialer の下に `dialer idle-timeout <秒>` と書きます（下の「インタフェースの細かい設定」） |

- **自動で置き換えて知らせるもの**（`adapt.yaml`。G-614 の警告）: TCP MSS 調整の `auto` → 「IP MTU − 40」（なければ「MTU − 40」）。「ポートの説明」→ IF の「説明」が空ならそこへ、あれば書きません
- **書けないもの**（理由を付けて止まります。G-601）: 種類が `etherip` のトンネル（`tunnel mode` に EtherIP がありません）。MTU のない IF の MSS の `auto`

### 経路・VRF・OSPF・BGP・冗長化

| 項目 | 書き方 |
|---|---|
| スタティックルート | 説明は `name` に書きます。空白を含む説明はエラーにします（名前は 1 語） |
| VRF | `vrf definition <名前>` の形で書き、`address-family ipv4` 〜 `exit-address-family` を必ず付けます（この形の VRF は、これがないと IPv4 を運びません）。`ip vrf <名前>` で取り込んだ VRF も、この形で書きます |
| OSPF のインタフェース | インタフェースの下に `ip ospf <プロセス番号> area <エリア>` で書きます（`network … area …` の行は書きません。`network` で取り込んだ設定も、この形になります）。1 つのインタフェースは 1 つのプロセスだけ。インタフェースの VRF とプロセスの VRF が違えばエラー |
| OSPF の受動 | 「既定を受動にする」が有効なら `passive-interface default`。インタフェースの行の「受動」は、有効 → `passive-interface <IF>`、無効 → `no passive-interface <IF>`、空 → 書きません |
| OSPF の再配布 | `subnets` を必ず付けます（付けないとクラスフルの経路しか入りません。表に列がありません）。元が bgp のときは、BGP の表の AS 番号を付けます |
| OSPF の認証 | md5 → `ip ospf authentication message-digest` と `ip ospf message-digest-key <鍵番号> md5 <鍵>`、simple → `ip ospf authentication` と `ip ospf authentication-key <鍵>`、none → `ip ospf authentication null`。鍵は平文で書きます |
| OSPF で書けない列 | エリアの「既定経路のコスト」（取り込みの規則がありません。値があれば G-602） |
| BGP | AS 番号は機器に 1 つです（行によって違えばエラー）。VRF が空の行のネイバー・広告経路・再配布は `router bgp` の直下に、VRF の行のものは `address-family ipv4 vrf <VRF>` 〜 `exit-address-family` に書きます。ネイバーの「相手 AS 番号」が空なら止まります（G-606。見本は `tests/render/bgp_failed/`） |
| BGP の再配布 | 元が ospf のときは、同じ VRF の OSPF のプロセス番号を付けます（プロセスがちょうど 1 つのときだけ。それ以外はエラー） |
| BGP で書けない列 | VRF の行のルータ ID（取り込みの規則がありません。値があれば G-602）。Keepalive・Hold・「ネイバーの変化を記録」などの機器全体の設定は、VRF が空の行にだけ書けます（下の「経路制御・BGP・OSPF の残り」の節） |
| HSRP | `standby <グループ> ip`・`priority`・`preempt [delay minimum <秒>]`・`timers <Hello> <Hold>`（2 つは組）・`authentication text <鍵>`・`track <番号> [decrement <数>]`。版 2 は `standby version 2`（インタフェースに 1 つ。グループで違えばエラー）。認証 md5 は書けません（エラー） |
| VRRP | インタフェースの下の古い形（`vrrp <グループ> ip`・`priority`・`preempt [delay minimum <秒>]`・`timers advertise <秒>`・`track`）で書きます。版・Hold・認証は書けません（値があれば G-602） |
| 切り戻しの無効 | 「切り戻し」が無効の行は `no standby <グループ> preempt` / `no vrrp <グループ> preempt` と書きます（取り込みもこの行を読みます） |
| VRRP の版 3 | 機器の「VRRP の版（IPv4）」が 3 なら、IF の前に `fhrp version vrrp v3` を書き、方式 vrrp の行を `vrrp <グループ> address-family ipv4` 〜 `exit-vrrp` の形で書きます（`address <仮想 IP> primary`、`priority`、切り戻し待ちがあれば `preempt delay minimum <秒>`、無効なら `no preempt`、`timers advertise <秒 × 1000>`、`track`、「版 2 の相手とも話す」が有効なら `vrrpv2`）。切り戻しが有効で待ちのない行は、何も書きません（機器の既定が有効。`preempt` だけの形は資料で確かめていません）。版 3 に認証はないので、認証のある行は止まります（G-601）。冗長化（IPv6 の VRRP）の行は `vrrp <グループ> address-family ipv6` 〜 `exit-vrrp` の形で、`address <仮想リンクローカルアドレス> primary` と、仮想グローバルアドレスごとに `address <アドレス>/<長さ>`（長さは、その IF の固定の IPv6 アドレスのうち、仮想アドレスを含むものの長さ。なければ止まります）、広告間隔はミリ秒のまま（100〜40000。外れたら止まります） |
| VRRP の版の置き換え（G-614） | 冗長化（IPv6 の VRRP）に行があるのに「VRRP の版（IPv4）」が 3 でない機器は、3 にして書きます。その機器の方式 vrrp の行には「版 2 の相手とも話す」を有効にして書きます（NEC IX などから来た IPv4 のグループは版 2 で、相手もそうなので、版 2 の相手とつながるままにします） |

- **スタティックルート**: `[<距離>] [name <名前>] [permanent\|track <番号>] [tag <数>]` の順です。「IF が落ちても残す」と「回線監視」の両方がある行は止まります
- **VRF**: `route-target export <値>`・`route-target import <値>` を、`vrf definition` のすぐ下に書きます（`both` で読んだ値も、2 行に分かれます）
- **BGP の再配布**: 元が ospf の行は、「OSPF のプロセス番号」があればその番号、なければ同じ VRF にちょうど 1 つあるプロセスの番号を付けます
- **書けない列**（値があれば G-602）: スタティックルートの「メトリック」「つながっている間だけ有効」（NEC IX だけの設定です）

### 経路制御の方針（別紙 A 3.19）

節 `route_policy` は、アクセスリスト・プレフィックスリスト（`policy`）の後ろです。AS パスのリスト → コミュニティのリスト → ルートマップ → `ip local policy route-map` の順に書きます。

- **書く行**: 取り込みが読める行だけです（対応一覧の「経路制御の方針」「AS パスのリスト」「コミュニティのリスト」「経路・VRF・再配布の細かい指定」）。`route-map` は、動作と番号を必ず書きます
- **コミュニティの条件**: 方針の行にじかに書いた値（match_community 列）は、Cisco に書く形がないので、`CL-<方針名>-<順番>` という標準のリストを作って書きます（取り込みは、これを値に戻します）。同じ名前のリストを自分で作ると止まります。permit の 1 行だけの標準のリストを指している行も、同じ形に直して書きます（意味は同じです。知らせません）。完全一致は `exact` と書きます（コマンドリファレンスの構文の語です）
- **リストの名前**: AS パスのリストは 1〜500 の番号だけです（名前は止まります）。コミュニティのリストは、名前が数なら番号の形（standard は 1〜99、expanded は 100〜500）、それ以外は `standard <名前>`・`expanded <名前>` の形で書きます
- **リストの行の順番**: 10、20、30 … と並んでいないリストは止まります（機器が行に番号を持たないので、読み直すと 10 刻みになります。順番を振り直してください。見る順は変わりません）
- **知らせるだけのもの**（`adapt.yaml`。G-614 の警告）: 送信の経路制御がコミュニティを付けるのに、そのネイバーの「コミュニティを送る」が有効でないとき（Cisco は `neighbor … send-community` がないと、コミュニティを相手に送りません）。値は変えません
- **書けないもの**（理由を付けて止まります）: 「条件: ネクストホップ（プレフィックスリスト）」（コマンドリファレンスにあるのは、ACL で見る形だけです）、符号の付いたメトリック（`+10`・`-10`）、`none` とほかのコミュニティを並べた行、`self` とアドレスを並べたネクストホップ、17 個以上のコミュニティを並べた条件・標準のリストの行（機器が持てるのは 16 個までです）

### アクセスリスト・NAT・回線監視・DHCP

| 項目 | 書き方 |
|---|---|
| アクセスリスト | 名前付きの形（`ip access-list standard｜extended <名前>`）で書きます。名前が番号のリストも同じ形です（`ip access-list standard 10`）。アドレスは `any`・`host <アドレス>`・アドレスとワイルドカード。ポートは番号だけ（`80` → `eq 80`、`1000-2000` → `range 1000 2000`、`>1023` → `gt 1023`、`<1024` → `lt 1024`、`!80` → `neq 80`）。プロトコル `ah` は `ahp` と書きます。`established` は tcp の行だけ、標準のリストに書ける付加条件は `log` だけです（ほかはエラー） |
| アクセスリストの行の番号 | 行が 10、20、30… と並んでいるリストは、番号を書きません（番号を保存しない版の機器の出方と同じ）。それ以外の番号のリストは、全部の行に番号を書きます（注記の行にも） |
| アクセスリストの「行の注記」 | その行のすぐ前に、同じ番号の注記の行で書きます（`10 remark <注記>`、`10 permit …`）。「行の注記」のある行を持つリストは、行が 10、20、30… と並んでいても、全部の行に番号を書きます（番号がないと、取り込み直したときに注記が別の行になるためです）。番号付きの注記は IOS XE 16.12 以降の書き方です（下の「確かめていないこと」） |
| アクセスリストの説明 | 機器にリストの説明の行がないので、「説明」の列は書けません（値があれば G-602）。注記は「動作」が remark の行で書きます |
| プレフィックスリスト | `ip prefix-list <名前> seq <番号> …` と、番号を必ず書きます |
| 回線監視（ping） | `ip sla <番号>`・`ip sla schedule <番号> life forever start-time now`・`track <番号> ip sla <番号> reachability` の 3 つを書きます（「正常とみなす条件」が within_threshold なら `state`）。送信元は `source-interface <IF>` か `source-ip <アドレス>` のどちらか 1 つです。SLA の番号は、回線監視の番号と同じにします。番号は 1〜1000 の数だけ（名前はエラー）。監視先は IPv4 アドレスだけ |
| 回線監視の待ち時間 | 5000 ミリ秒より短い待ち時間は、同じ値の `threshold` を先に書きます（機器は、しきい値（既定 5000）より短い待ち時間を受け付けません）。待ち時間が間隔より長い行はエラーにします |
| 回線監視（IF） | `track <番号> interface <IF> line-protocol` |
| 回線監視（経路・まとめる監視） | 監視の方法 `route` は `track <番号> ip route <宛先>/<長さ> reachability`、`list` は `track <番号> list boolean and｜or` と、その下の `object <番号>` で書きます。まとめる行（list）は、まとめられる行の後に書きます |
| 回線監視で書けない列 | 「VRF」は、当たる行を確かめていないので読みません（値があれば G-602）。反映待ちは `delay up <秒> down <秒>` で書きます。「断と判断する回数」「復旧と判断する回数」は当たる行がないので、反映待ちに置き換えて書きます（表の下の「回線監視の回数」） |
| NAT | 種類ごとに、取り込みが読める形だけを書きます。`pat_interface` → `ip nat inside source list <ACL> interface <外側 IF> overload`、`pat_pool`・`dynamic_pool` → `ip nat pool <名前> <先頭> <末尾> prefix-length <長さ>` と `ip nat inside source list <ACL> pool <名前> [overload]`（プールの名前は、行の名前）、`static`、`static_port`（外側アドレスが `interface` のときは `interface <外側 IF>` の形） |
| NAT の向き | NAT の行があるのに、NAT の向きが inside と outside のインタフェースがそろっていなければ、エラーにします。`pat_interface` の外側 IF は、向きが outside の IF でなければエラーです。どの IF にも向きがないデータ（NEC IX から来たもの）は、パックが向きを補います（表の下の「どの IF にも『NAT の向き』がないデータ」） |
| NAT の対象の通信 | `pat_interface`・`pat_pool`・`dynamic_pool` は ACL の名前が必須です（空 = すべて、は Cisco では書けません） |
| NAT の外側 IF | `pat_interface` と、外側アドレスが `interface` の `static_port` だけが読みます。ほかの種類の行に外側 IF を書くと G-602 になります（Cisco の行に、外側 IF を書く場所がありません。セルを空にしてください） |
| DHCP | `ip dhcp pool <名前>` の下に `network <アドレス> <マスク>`・`default-router`（8 つまで）・`dns-server`・`domain-name`・`lease <日> [<時> [<分>]]`（か `lease infinite`）。配らないアドレスは `ip dhcp excluded-address <先頭> [<末尾>]`（プールのネットワークの外なら止まります） |
| DHCP の貸し出し時間 | `2d` → `lease 2`、`36h` → `lease 1 12`、`90m` → `lease 0 1 30`、`infinite` → `lease infinite`。割り切れるいちばん大きい単位で書いていない値（`24h` など）は、書き直してもらいます（取り込み直すと `1d` になり、往復が合わないため）。秒の端数は止まります（Cisco は分まで） |
| DHCP で書けない列 | 「配る範囲の先頭・末尾」（Cisco は、ネットワークから配らないアドレスを引いた残りを配ります。範囲の行がありません。値があれば G-602。配らないアドレスに書き直してください） |

置き換え（`adapt.yaml`）は G-614 で知らせます。見本は `tests/render/acl_nat/`、`tests/render/acl_adapt/` です。

- アクセスリストの行の末尾は、ICMP の種類・コード → TCP のフラグ → `dscp`／`precedence` → `tos` → `time-range` → `fragments` → `log`／`log-input` の順に書きます（`log` の後ろには何も書けないためです）。`time-range` のブロックは、アクセスリストの前に書きます
- **1 つの向きに ACL が複数ある IF**（NEC IX の `ip filter` を並べた形。「入力 ACL（2 つ目以降）」など）: Cisco は 1 つの向きに 1 つなので、並んだリストの行を順につないだリスト（`<IF の短い名前>-in`・`-out`。例 `Gi0-0-in`）を作って当てます。NEC IX は、どのリストにも合わない通信を捨てるので、意味は同じです。つなげるのは 5 つまでです。元のリストも、そのまま書きます。IPv6 フィルタも同じです
- **プールの長さが空の NAT**（NEC IX のプールは長さを持ちません）: プールが外側 IF のネットワークに入っていれば、その長さで書きます。入っていなければ、空のまま G-606 で止まります
- **「断の間の監視間隔」**（NEC IX の `probe-timer restorer`）: Cisco にないので、書きません（断の間も同じ間隔で監視します）
- **どの IF にも「NAT の向き」がないデータ**（NEC IX は IF に向きを書きません）: NAT の行が「外側 IF」に指している IF を outside、ほかの IPv4 アドレスを持つ IF（ループバックを除く。トンネルも入ります）を inside にして書きます。NEC IX の NAT は外側 IF を通る通信すべてに当たるので、これがいちばん近い形です。NAT を通さない IF があるときは、内側にする IF の「NAT の向き」に inside を自分で書きます（1 つでも向きが書いてあれば、パックは補いません）
- **回線監視の回数。「断と判断する回数」「復旧と判断する回数」**（NEC IX の `probe-counter`）: Cisco の監視は 1 回の失敗で断になり、回数の設定はありません。「断の反映の待ち」が空なら、「間隔 ×（回数 − 1）」秒を入れて `delay down <秒>` と書きます（その間ずっと届かないときに断にする、という近い動きです。同じではありません）。「復旧」も同じで `delay up <秒>` です。待ちがもう書いてあれば、回数だけを外します。回数が 1 のときは、機器の動きと同じなので、知らせずに外します
- 知らせずに行うもの: 「行の番号の刻み」（NEC IX の `sequence-mode`）は、Cisco がいつも番号を持つので、何も書きません。NAT の「外側 IF」は、その IF の「NAT の向き」が outside なら、行に要らないので読みません
- **書けないもの**（G-602。値があるのに使われなかった、と出ます）: 回線監視の「監視の出口の IF」「監視の出口のネクストホップ」「断のとき止める IF」（Cisco の `ip sla`・`track` に当たる書き方がありません。出口を決めたいときは、監視先へのホスト経路を別に書きます）、遠隔ログインの「接続元の制限（SSH だけ）」「（Telnet だけ）」（`line vty` は方式で分けられません）
- 理由を付けて止まるもの（G-601）: TCP のフラグが 1 行に 2 つ以上、貸し出し時間の秒の端数（Cisco は分まで）、list の「まとめる監視」が番号でない、など

### IPsec

| 項目 | 書き方 |
|---|---|
| IPsec（IKE 版 1） | 事前共有鍵だけ。`crypto isakmp policy 10`（`encryption`・`hash`・`authentication pre-share`・`group`・`lifetime`）を 1 つ書きます。**版 1 の行の IKE の暗号・ハッシュ・DH グループ・有効時間、相手監視（間隔・再送間隔・送り方）、NAT 越えの維持間隔は、全部の行で同じでなければ止まります**（機器全体のもので、取り込みも 1 組だけを読みます）。鍵は相手ごとに 1 つ（同じ相手で鍵が違えば止まります）: `crypto isakmp key <鍵> address <相手>`、相手が `any` なら `address 0.0.0.0 0.0.0.0`、名前なら `hostname <名前>`。相手監視は `crypto isakmp keepalive <秒> [<再送間隔>] [periodic]`、NAT 越えの維持間隔は `crypto isakmp nat keepalive <秒>`。鍵の書き方 hex は止まります（版 1 の鍵は文字だけ） |
| IPsec（IKE 版 1 の ID） | 自分の ID か相手の ID がある行は、その行だけ `crypto keyring KR-<マップ名>-<番号>`（トンネル IF 型は `KR-<トンネル IF>`。プロファイルの名前も同じ決まり）（`pre-shared-key address｜hostname … key <鍵>`）と `crypto isakmp profile ISAKMP-<マップ名>-<番号>`（`keyring`・`self-identity`・`match identity`）を書き、クリプトマップ（トンネル IF 型は IPsec プロファイル）に `set isakmp-profile` を書きます。自分の ID は `email:` → `self-identity user-fqdn <値>`、`fqdn:` → `self-identity fqdn`（値が機器の「ホスト名.ドメイン名」と同じときだけ。違えば止まります）、`address:` → `self-identity address`（値が自分側 IF・トンネルの送信元のアドレスと同じときだけ）。相手の ID は `address:` → `match identity address <値> 255.255.255.255`、`fqdn:` → `match identity host <値>`、`email:` → `match identity user <値>`。**`keyid:` は止まります**（ISAKMP プロファイルに、書く形がありません）。機器全体の `crypto isakmp identity` は書きません（取り込みでは読み、行ごとのプロファイルにして書きます） |
| IPsec（IKE 版 2） | 版 2 の行があれば、`crypto ikev2 proposal IKEV2-PROP`（`encryption`・`integrity`・`group`・`prf`。「（追加）」の列の値を、同じ行に空白で並べます）と、「IPsec 追加の提案」の段 ike の行ごとの `crypto ikev2 proposal IKEV2-PROP-2`…、それらを順に並べた `crypto ikev2 policy IKEV2-POL` を 1 組（**版 2 の行の IKE の暗号・ハッシュ・DH グループ・PRF と、その「（追加）」の列・段 ike の追加の提案は、全部の行で同じでなければ止まります**。3 つとも空なら、プロポーザルとポリシーを書かず、機器の既定の提案に任せます。一部だけ空は止まります）、`crypto ikev2 keyring IKEV2-KEYS`（行ごとに `peer` を 1 つ: `address <相手>`・`hostname <名前>`・`address 0.0.0.0 0.0.0.0`。鍵は `pre-shared-key <鍵>`、相手を確かめる鍵が別なら `pre-shared-key local <鍵>` と `remote <鍵>`、書き方 hex なら鍵の前に `hex`）、行ごとの `crypto ikev2 profile IKEV2-<トンネル IF か マップ名-番号>`（`match identity remote …`・`identity local …`・`authentication remote pre-share`・`authentication local pre-share`・`keyring local IKEV2-KEYS`・`lifetime`・`dpd <間隔> <再送間隔> on-demand｜periodic`・`nat keepalive <秒>`）を書き、IPsec プロファイルかクリプトマップに `set ikev2-profile` を書きます。**相手監視は、間隔・再送間隔・送り方の 3 つがそろわなければ止まります**（G-606）。同じ相手（アドレス）の行が 2 つあると止まります。相手が `any` の行が 2 つ以上あるときは、どれも相手の ID が要り、鍵は同じでなければ止まります。相手が名前の行は、相手の ID が要ります |
| IPsec（トンネル IF 型） | `crypto ipsec transform-set TS-<トンネル IF>`、`crypto ipsec profile PROF-<トンネル IF>`（`set transform-set`・`set pfs group<数>`・`set security-association lifetime seconds`）、トンネル IF の下に `tunnel protection ipsec profile PROF-<トンネル IF>`。**対象通信の行があるトンネル IF 型の行**（相手に伝える範囲。NEC IX の `ipsec local-id`・`remote-id`、IKEv2 の `local-ts`・`remote-ts` から来ます）は、`ip access-list extended ACL-<トンネル IF>` を作り、トンネル IF の下に `tunnel protection ipsec policy ipv4 ACL-<トンネル IF>` を書きます（IOS XE 16.12 以降のコマンドです）。トンネルの表に種類 ipsec の行が要り、その宛先が相手アドレスと同じでなければ止まります。**トンネルの「宛先」が空なら IPsec の相手アドレスを宛先に書き（知らせません）、「送信元」が空なら、デフォルト経路の出口のインタフェースを送信元に書いて知らせます**（G-614。NEC IX の IKE 版 1 のトンネルは、どちらも持たないため） |
| IPsec（クリプトマップ型） | 行の名前が `<マップ名>/<番号>` なら、その項目として書きます。**ほかの名前の行（別メーカーから来た行）は、`CMAP-<自分側 IF の名前>` というマップに、その IF のそういう行の順に 10・20… の番号で入れます**（往復の確認は、名前でなく中身で行を合わせます）。対象通信の行から `ip access-list extended ACL-<マップ名>-<番号>` を作り（`<順番> permit ip｜udp｜tcp <自分側> [eq <ポート>] <相手側> [eq <ポート>]`。0.0.0.0/0 は `any`）、`crypto map <マップ名> <番号> ipsec-isakmp` に `set peer <アドレス>`（名前なら `set peer <名前> dynamic`）・`set transform-set TS-<マップ名>-<番号>`・`set pfs`・`set security-association lifetime seconds`・`… kilobytes`・`match address` を書きます。自分側 IF の下に `crypto map <マップ名>`。1 つのインタフェースに 1 つのマップ、1 つのマップは 1 つのインタフェースです。対象通信のプロトコルは ip・udp・tcp |
| IPsec の予備の相手 | 「予備の相手」の値を、`set peer <相手アドレス>` の後ろに `set peer <アドレス>`（名前なら `set peer <名前> dynamic`）と並べ、その相手の鍵（行の事前共有鍵）を `crypto isakmp key <鍵> address｜hostname <相手>` で書きます。IKE の版 1・方式 policy・ID のない行だけ（ほかは止まります） |
| IPsec（相手が any） | 方式 policy の行は次のとおり（方式 tunnel_if の行は、仮想テンプレートで書きます。表の下の「相手 any のトンネル IF 型」）。`crypto dynamic-map DYN-<マップ名>-<番号> 10` に中身を書き、`crypto map <マップ名> <番号> ipsec-isakmp dynamic DYN-<マップ名>-<番号>` で指します。対象通信の行はなくてもかまいません（なければ `match address` を書きません）。**「自分側 IF」が空の行（NEC IX の L2TP の受け口を守る行）は、デフォルト経路の出口のインタフェースに当てて知らせます**（G-614。決まらなければ止まります） |
| IPsec の追加の提案 | ipsec_proposals の行を、順番の小さい順に書きます（番号そのものは書きません）。段 ike は、版 1 の行なら `crypto isakmp policy 20`・`30`…（値のある項目だけ。`authentication pre-share` はいつも書きます）、版 2 の行なら `crypto ikev2 proposal IKEV2-PROP-2`…（暗号・ハッシュ・DH グループの 3 つがそろわなければ止まります）。**その版の全部の行に、同じ並びの行がなければ止まります。** 段 ipsec は、`crypto ipsec transform-set TS-…-2`・`-3`… を作り、`set transform-set TS-… TS-…-2 …` と並べます（版 1・版 2 の両方。全部で 6 つまで。超えると止まります）。段 ipsec の有効時間・有効量、版 2 の段 ike の有効時間は書けません（値があれば G-602） |
| IPsec の「（追加）」の列（版 2） | IKE の 4 つの列は、IKEv2 のプロポーザルの行に並べて書きます。**「ESP 暗号（追加）」「ESP ハッシュ（追加）」は、組み合わせごとのトランスフォームセットにして書き（「IPsec 追加の提案」の行に置き換えます。意味は同じです）、「PFS（追加）」は書きません。どちらも G-614 で知らせます**（Cisco のトランスフォームセットは 1 つが 1 つの組み合わせで、PFS は項目に 1 つです）。版 1 の行にあると止まります |
| IPsec のトランスフォームセット | `crypto ipsec transform-set TS-… [ah-md5-hmac｜ah-sha-hmac] <ESP 暗号> [<ESP ハッシュ>]`。「IPsec のモード」に値があれば、その下に `mode tunnel｜transport`（空なら書きません。機器の既定は tunnel）。「IPsec 追加の提案」の段 ipsec の行から作るトランスフォームセット（`TS-…-2`…）にも、同じ `mode` を書きます（`mode` はトランスフォームセットごとの設定で、書かなければ tunnel になるため）。ESP 暗号の aes128gcm・aes256gcm は `esp-gcm`・`esp-gcm 256`、ESP ハッシュの sha256・sha384・sha512 は `esp-sha256-hmac`・`esp-sha384-hmac`・`esp-sha512-hmac`。**GCM の行に ESP ハッシュがあると、ハッシュを書かずに知らせます**（G-614。GCM は認証を兼ね、ほかの ESP の語と並べられません）。AH ハッシュ sha256 以上は止まります（語を確かめていません） |
| IPsec の NAT 越え | 行がないことが有効です（機器の既定）。**全部の行が無効なら `no crypto ipsec nat-transparency udp-encaps` を 1 行書きます。行によって違えば止まります**（機器に 1 つです）。「NAT 越えの維持間隔」は、版 1 は `crypto isakmp nat keepalive`、版 2 は IKEv2 プロファイルの `nat keepalive` で書きます。版 2 の「NAT 越えを必ず使う」は、IKEv2 プロファイルの `nat force-encap` です |
| L2TP を守る IPsec | 「方式 policy・相手 any・モード transport」の行を、トランスポートモードのトランスフォームセット・動的なクリプトマップ・`crypto map … ipsec-isakmp dynamic`・`address 0.0.0.0 0.0.0.0` の鍵として書きます（上の決まりのとおり）。L2TP の行の「IPsec の設定名」は、取り込みが決める行（名前の順で最初のそういう行）と違えば、その行に置き換えて知らせ、そういう行がなければ書かずに知らせます（G-614）。指す先がそういう行でないと止まります |
| IPsec の名前 | トランスフォームセット・プロファイル・対象通信のアクセスリストの名前は、表に列がないのでパックが決めます。取り込んだ元のコンフィグの名前（`IPSEC-PROF-…` など）は引き継ぎません |
| IPsec で書けない列 | IKE のモード・相手監視の再送回数・自分側アドレス、トンネル IF 型の行の自分側 IF、版 1 の行の PRF・相手を確かめる鍵・「NAT 越えを必ず使う」（値があれば G-602）。「この IKE の相手だけに使う」は、書かずに知らせます（G-614。Cisco に当たる行がありません）。IKE 版 1 のハッシュ sha512 は、語を資料で確かめていないのでエラー（G-603）になります |
| 「いつもつないでおく」 | Cisco に書く行がありません。トンネル IF 型の「有効」と、クリプトマップ型の「無効」は、機器の動きそのものなので、何も書かず、何も知らせません。トンネル IF 型の「無効」は、書かずに G-614 で知らせます。クリプトマップ型の「有効」は G-602 です |

- 相手 any のトンネル IF 型: `crypto keyring KR-Virtual-Template<数>`（`pre-shared-key address 0.0.0.0 0.0.0.0 key <鍵>`）、`crypto isakmp profile ISAKMP-Virtual-Template<数>`（`keyring`・`match identity address 0.0.0.0`（相手の ID があればその行）・`virtual-template <数>`）、`interface Virtual-Template<数> type tunnel`（`ip unnumbered`・`tunnel mode ipsec ipv4`・`tunnel protection ipsec profile`。「送信元」があれば `tunnel source`）。版 2 は IKEv2 プロファイルに `virtual-template <数>`。**「トンネル IF」が `Virtual-Template<数>` でない相手 any の行は止まります**（NEC IX から書き換えるときは、新旧対照表（ポート）で `Tunnel0.0` → `Virtual-Template1` のように対にします）
- 相手が名前のトンネル IF 型: `tunnel destination <名前>`。トンネルの「宛先（名前）」が空なら、IPsec の相手の名前を書きます（知らせません）。版 2 は相手の ID が要ります
- 外側の VRF: トンネル IF に `tunnel vrf`。版 1 は `crypto keyring … vrf <VRF>` と ISAKMP プロファイル（`match identity address <相手> 255.255.255.255 <VRF>`）を行ごとに書きます（ID のない行でも）。版 2 は、IKEv2 プロファイルに `match fvrf <VRF>`、機器に 1 つの IKEv2 ポリシーに `match fvrf any`（版 2 の行に外側の VRF が 1 つでもあるとき）。**外側の VRF がある版 2 の行で IKE の暗号・ハッシュ・DH グループが空なら止まります**（ポリシーにはプロポーザルが要り、ポリシーがなければ VRF なしの相手にしか当たらないため）。方式 policy の行の「外側の VRF」が自分側 IF の VRF と違えば止まります
- 内側の VRF（方式 policy）: ISAKMP プロファイルの `vrf <VRF>`、IKEv2 プロファイルの `ivrf <VRF>`
- 「ESP ハッシュ」の `none` は、ESP の認証の語のないトランスフォームセットとして書きます（空と同じ。知らせません）
- 「IPsec の全体設定」は、`ipsec.j2` の終わりに 1 行ずつ書きます。行がないことと同じ値（再送攻撃の検出 = 有効 など）は止まります
- 別メーカーの形の鍵（`secret <値>`）は止まります（G-601。平文を入れ直します）。種類が etherip のトンネルと、それを守る IPsec の行は止まります（EtherIP がありません）

### QoS

- **書く行**: MQC の形だけです（古い `traffic-shape`・`rate-limit`・`priority-list`・`queue-list` は読むだけで、書きません）。`class-map match-any|match-all` と `match access-group [name]`・`match dscp`・`match precedence`・`match any`、`policy-map` と `class`、`priority`・`priority percent`・`priority level`・`bandwidth`・`bandwidth percent`・`bandwidth remaining percent`・`shape average`・`police cir … conform-action transmit exceed-action …`・`set dscp`・`set precedence`・`queue-limit <数> packets`・`fair-queue`、インタフェースの下の `service-policy input|output`
- **条件と動作のほかの形**（対応一覧の「QoS の条件」「QoS の動作」）も書きます。`match class-map` で指されるクラスを、指すクラスより前に書きます。`shape` は「遅らせ方」が空なら `average` です。`police` は `police cir <bps> [bc …] [pir …] [be …] conform-action transmit exceed-action … [violate-action …]` の 1 行で書きます。`queue-limit` は単位が空なら `packets` を付けます
- **DSCP・precedence** は数で書きます
- **IF 全体を絞る速さ**: `shape-<IF の短い名前>` という親のポリシー（`class class-default` に `shape average` と、子の `service-policy`）を作り、インタフェースにはその親を当てます（取り込みは、これを適用の行に戻します）
- **順番**: クラスは「順番」の小さい順、`class-default` はいつも最後に書きます。条件の順番は 10 刻みでなければ止まります
- **自動で置き換えて知らせるもの**（`adapt.yaml`。G-614 の警告で知らせます）: 条件ごとのキュー（high〜low。NEC IX と、古い `priority-list` を読んだもの）は MQC にないので、キューごとのクラス（`<クラス名>-high` など）に分けて書きます。high は `priority level 1`、medium は `priority level 2`、normal は残りの帯域の 75%、low は 25% です。**動きは近いものの同じではありません。** 割合を変えたいときは、分けた形のクラスの行をパラメータブックに自分で書きます。キューがどれも同じクラスは、キューを書かずに 1 つのクラスとして書きます。分けたクラスには、条件の列（ACL・DSCP・precedence・受信 IF・CoS・QoS グループ・プロトコル・ほかのクラス・「条件を逆にする」）をそのまま引き継ぎます（Cisco に書けない条件は、分けた後のクラスで止まります）。そのクラスに自分の動作（帯域・優先・上限・印・WRED・1 つだけのキューの長さなど）があるポリシーと、high・medium・normal・low 以外のキュー（sub_a〜sub_d）を持つクラスは分けず、キューの値を G-602 で知らせます
- **「無効」と書いたセル**: 「優先して送る」「公平に送る」「条件を逆にする」「機器自身が出す通信」の「無効」は、行がないのと同じなので、空として書きます（知らせません）
- **`class-default` だけのポリシー**: 動作が 1 つでもあれば書きます（`random-detect`・`shape … percent`・`police cir percent`・`set cos`・`set qos-group` だけの行も）。動作が何もない `default` の行は書きません
- **書けないもの**: 機器自身の通信のクラス（local）の行、4 つ並べたキューの長さ、IPv6 の ACL・機器自身が出す通信・RTP のポート・NGN の QoS の条件、QoS のクラス `dynamic` は止まります（G-601）
- **書けない列**（値があれば G-602）: 「付ける DSCP（IPv6）」「付ける precedence（IPv6）」「NGN 用の既定のポリシー」

### L2TP

| 項目 | 書き方 |
|---|---|
| L2 延伸（L2TPv3） | 設定名ごとに `pseudowire-class <設定名>`（`encapsulation l2tpv3`、`protocol l2tpv3 [<設定名>]` か `protocol none`、`ip local interface`、`ip pmtu`、`ip dfbit set`、`sequencing`）を 1 つ書きます。パスワード・名前・Hello のどれかがあれば、同じ名前の `l2tp-class`（`authentication`・`password`・`hostname`・`hello`）を先に書きます。延伸する IF の下に、dynamic は `xconnect <相手> <回線番号> pw-class <設定名>`、manual は `xconnect <相手> <回線番号> encapsulation l2tpv3 manual pw-class <設定名>` と、その下の `l2tp id`・`l2tp cookie local`・`l2tp cookie remote`・`l2tp hello`。設定名が空なら `l2tpv3-<回線番号>` を付けて知らせます（G-614）。同じ設定名で設定が違う行、「経路 MTU の検出」「DF ビットを立てる」の「無効」は止まります |
| L2TP（LNS） | `vpdn enable`、`vpdn-group <名前>` の下に `accept-dialin`・`protocol l2tp`・`virtual-template <番号>`、`terminate-from hostname`、`local name`、認証が無効なら `no l2tp tunnel authentication`、パスワードがあれば `l2tp tunnel password`。払い出すアドレスは `ip local pool l2tp-<名前> <先頭> <末尾>`。受け口の IF（`Virtual-Template<番号>` を 1 つ。ほかの名前・2 つ以上は止まります）の下に `peer default ip address pool`、`ppp authentication`、`ppp ipcp dns`。IF のアドレス（`unnumbered:<IF>` など）は、インタフェースの行に書きます |
| L2TP（LAC） | `vpdn-group <名前>` の下に `request-dialin`・`protocol l2tp`・`domain <名前>`（運ぶドメインの数だけ）、`initiate-to ip <相手アドレス>`（名前では書けません。止まります）、`local name`、認証とパスワードは LNS と同じ |
| L2TP の利用者 | `username <接続 ID> password 0 <パスワード>`。同じ名前がユーザの表にもあると止まります |
| PPPoE を受ける LAC | `bba-group pppoe <L2TP の名前>` と `virtual-template <番号>`、PPPoE を受ける IF の下に `pppoe enable group <L2TP の名前>`、Virtual-Template の下に `ppp authentication <利用者の認証>` を書きます。「受け口の IF」が Virtual-Template でないとき（空のときも）は、`Virtual-Template<n>` の行を作って使い、知らせます（G-614） |
| L2TP で書けない列 | PPPoE を受けない LAC の「受け口の IF」と、LAC の行の「IPsec の設定名」は、書かずに知らせます（G-614）。LNS の行の「IPsec の設定名」は、上の「IPsec」の「L2TP を守る IPsec」のとおりです。「無通信で切る時間」、利用者の「固定で払い出すアドレス」、LNS の「相手アドレス」「運ぶドメイン」、LAC の「相手の名前」は、値があれば G-602。暗号化した形のパスワード（L2TP・L2TPv3 のパスワード、利用者のパスワード）は、読み書きを確かめていないので止まります（G-601） |

## VLAN とスイッチ

ルータのタグ VLAN（サブ IF）、ルータ内蔵のスイッチポート、LAG、Catalyst 系のスイッチ本体（IOS / IOS-XE）、古い書き方のブリッジ（BVI）を、このパック 1 つで読み書きします。スイッチ用の別のパックにしなかった理由: 判定（`pack.yaml` の `detect`）に使う行（`Current configuration`・`version`・`interface GigabitEthernet…`・`line vty`）がルータとスイッチで同じで、2 つに分けると点数が並んで人が選ぶことになるため。また、内蔵スイッチ付きのルータは両方の行を 1 つのコンフィグに持つため。

### 読める行と生成する行

| 分野 | 行 | 入る表と列 |
|---|---|---|
| タグ VLAN（サブ IF） | `encapsulation dot1Q <番号> [native]`（`dot1q` とも）、二重タグの `encapsulation dot1Q <外> second-dot1q <内の並び>\|any` | interfaces の「VLAN 番号（サブ IF）」「タグなしの VLAN」「内側の VLAN（二重タグ）」 |
| VLAN の定義 | `vlan <番号>` と、その下の `name <名前>`、`state active\|suspend`、`shutdown`、`remote-span`、`private-vlan primary\|isolated\|community`、`private-vlan association <並び>`。`vlan 30,40`・`vlan 2-4`（番号を並べた行。番号ごとの行になります） | vlans |
| VLAN の IF | `interface Vlan<番号>`。番号を「VLAN 番号（VLAN の IF）」に入れます（別メーカーへ書き換えるときに、ポートの VLAN と IF を結ぶため） | interfaces |
| スイッチポート | `switchport`（それだけの行）、`no switchport`（モード routed）、`switchport mode access\|trunk\|dynamic auto\|dynamic desirable`、`switchport access vlan <番号>`、`switchport trunk native vlan <番号>`、`switchport trunk allowed vlan <並び>\|all\|none`、`… allowed vlan add <並び>`（前の行の続きとして足します）、`switchport trunk encapsulation dot1q\|isl\|negotiate`、`switchport nonegotiate`、`switchport voice vlan <番号>`、`switchport voice vlan dot1p\|none\|untagged`、`switchport protected`、`switchport mode private-vlan host\|promiscuous`、`switchport private-vlan host-association <プライマリ> <セカンダリ>`、`switchport private-vlan mapping <プライマリ> <並び>` | switchports |
| スパニングツリー（ポート） | `spanning-tree portfast`（`edge` の語が有ってもなくても読みます）、`… portfast [edge] trunk`、`… portfast disable`、`spanning-tree bpduguard enable\|disable`、`spanning-tree guard root\|loop\|none`、`spanning-tree bpdufilter enable\|disable`、`spanning-tree cost <数>`、`spanning-tree port-priority <数>`、`spanning-tree link-type point-to-point\|shared` | switchports |
| ストーム制御 | `storm-control broadcast\|multicast\|unicast level <%>`、`… level <上> <下>`、`… level bps\|pps <上> [<下>]`（整数と、その後ろの k・m・g。`pps 2k` は `2000pps`、`bps 100m` は `100000kbps` として持ちます。小数の付いた数は読みません）、`storm-control action shutdown\|trap` | switchports |
| ポートセキュリティ | `switchport port-security`、`… maximum <数>`、`… violation protect\|restrict\|shutdown`、`… mac-address sticky`、`switchport port-security mac-address <MAC> [vlan <番号>\|access\|voice]`、`… mac-address sticky <MAC> [vlan …]`（覚えたアドレス）、`switchport port-security aging time <分>`・`aging type absolute\|inactivity`・`aging static` | switchports |
| LAG | `channel-group <番号> [mode active\|passive\|on\|auto\|desirable]`。LAG の IF（`interface Port-channel<番号>`）は、ふつうの IF として interfaces と switchports に入ります。`channel-group <番号> mode auto\|desirable non-silent`、`channel-protocol lacp\|pagp`、`lacp port-priority <数>`、`lacp rate normal\|fast`、`port-channel load-balance <方式>`、`lacp system-priority <数>` | lags、l2_settings |
| スパニングツリー（全体） | `spanning-tree mode pvst\|rapid-pvst\|mst`、`spanning-tree portfast [edge] default`、`spanning-tree portfast [edge] bpduguard default`、`spanning-tree extend system-id`、`spanning-tree vlan <並び> priority\|hello-time\|forward-time\|max-age <数>`、`spanning-tree loopguard default`、`spanning-tree portfast [edge] bpdufilter default`、`spanning-tree pathcost method long\|short`、`spanning-tree backbonefast`、`spanning-tree uplinkfast`、`spanning-tree vlan <並び> root primary\|secondary [diameter <数>]`、`no spanning-tree vlan <並び>` | l2_settings、stp_vlans |
| MST | `spanning-tree mst configuration` と、その下の `name`・`revision`・`instance <番号> vlan <並び>`（`vlans` とも）、`spanning-tree mst <並び> priority <数>`、`spanning-tree mst <並び> root primary\|secondary`（並べた行は、インスタンスごとの行になります）、`spanning-tree mst hello-time\|forward-time\|max-age <秒>`（機器に 1 本の木のタイマー） | l2_settings、stp_instances |
| スイッチ全体 | `ip routing` / `no ip routing`、`ip default-gateway <アドレス>`、`mac address-table aging-time <秒>`（`mac-address-table` とも）、`vlan internal allocation policy ascending\|descending`、`system mtu <数>` | l2_settings |
| VTP | `vtp mode server\|client\|transparent\|off`、`vtp domain <名前>`、`vtp version 1\|2\|3`、`vtp password <文字>`、`vtp pruning` | l2_settings |
| 速度 | `speed 2500\|5000\|10000`、`speed auto <速度の並び>`、`speed nonegotiate` | interfaces |
| ポートの見張り | `errdisable recovery cause <原因>`、`errdisable recovery interval <秒>`、`udld enable\|aggressive`、`udld message time <秒>`、IF の下の `udld port [aggressive\|disable]` | l2_settings、switchports |
| CDP・LLDP | `[no] cdp run`、`cdp timer`、`cdp holdtime`、`[no] lldp run`、`lldp timer`・`holdtime`・`reinit`、IF の下の `[no] cdp enable`、`[no] lldp transmit\|receive`（ルータの IF でも読みます） | l2_settings、interfaces |
| DHCP スヌーピング・ARP 検査 | `ip dhcp snooping`、`ip dhcp snooping vlan <並び>`、`[no] ip dhcp snooping information option`、`ip arp inspection vlan <並び>`、IF の下の `ip dhcp snooping trust`・`ip dhcp snooping limit rate <数>`・`ip arp inspection trust` | l2_settings、switchports |
| ポートミラー | `monitor session <番号> source interface <IF> [both\|rx\|tx]`（1 行に IF 1 つ）、`monitor session <番号> destination interface <IF>` | mirror_sessions |
| スタック | `switch <番号> provision <種別>` | stack_members |
| ブリッジ | `bridge irb`、`bridge <番号> route ip`（`interface BVI<番号>` があるとき、その BVI の「ブリッジグループ」になります）、IF の下の `bridge-group <番号>`、`bridge <番号> protocol ieee\|dec\|vlan-bridge\|ibm`、`bridge <番号> priority <数>` | l2_settings、interfaces、bridge_groups |

### 生成で決めたこと

| 項目 | 書き方 |
|---|---|
| 節の位置 | `switch`（スタック・スイッチ全体・スパニングツリー・VLAN の定義・ブリッジ）を、インタフェースの前に書きます。ポートの行は、そのインタフェースの下（`description`・`encapsulation` の次、アドレスの前）です。L3 のポートは `no switchport` をアドレスより前に書きます |
| PortFast | `edge` の語を付けずに書きます（`spanning-tree portfast`・`… portfast trunk`・`… portfast default`・`… portfast bpduguard default`）。Catalyst 系の IOS XE 17.12 の設定ガイドと、ルータのスイッチモジュールの設定ガイドがこの形です。`edge` 付きで保存する機種があること（下の「確かめていないこと」）は、取り込みで両方を読むことで吸収します |
| 許可 VLAN | 1 行にまとめて `switchport trunk allowed vlan 10,20,30-40` と書きます（`add` の続きの行には分けません）。`all`・`none` は、それだけを書きます（番号と一緒ならエラー） |
| それだけの `switchport` | スイッチポートの行に何も値がないときだけ書きます |
| VLAN の IF | IF 名は `Vlan<番号>` です。「VLAN 番号（VLAN の IF）」が IF 名の番号と違う行、`Vlan` で始まらない IF にこの番号がある行は、エラーにして直し方を知らせます（別メーカーから書き換えたときに、新旧対照表（ポート）の名前の付け間違いに気づくため） |
| ブリッジ | 「ブリッジと L3 の併用」が有効なら `bridge irb`、BVI ごとに `bridge <番号> route ip` を書きます。BVI の「ブリッジグループ」は、BVI の番号と同じでなければエラーです（Cisco では、グループ n の L3 の口は BVIn）。グループの番号は 1〜255 です |
| 「無効」が書けない列 | 行がないのと同じ意味になる「無効」は、エラーにします（セルを空にしてください）: 「アクセスポートをすぐ転送にする」「エッジポートの BPDU ガード」「拡張システム ID」「モードの自動交渉を止める」「ポートセキュリティ」「覚えた MAC を設定に残す」「ブリッジと L3 の併用」、ループガードの既定・BackboneFast・UplinkFast・VTP プルーニング・DHCP スヌーピング・保護ポート・信頼ポート・VLAN の shutdown など。有効・無効のどちらも書けるのは、CDP・LLDP・BPDU フィルタ（ポート）・DHCP スヌーピングの option 82 です |
| LAG | `channel-group <番号> mode <束ね方>`。束ね方が空なら `channel-group <番号>` だけを書きます。「LAG の番号」が空の行は止まります（G-606。`channel-group` のないポートの `channel-protocol`・`lacp port-priority`・`lacp rate` を読むと、番号のない行ができます。番号を入れるか、行を消してください） |
| プライベート VLAN のポート | モードが pvlan_host のポートのセカンダリは 1 つです（`switchport private-vlan host-association <プライマリ> <セカンダリ>`）。並び・範囲を書いた行は止まります（G-601）。pvlan_promiscuous のポートは、並びをそのまま書きます |
| 番号を並べた VLAN | 1 つずつの `vlan <番号>` で書きます（並べた形には戻しません。機器はどちらも受け付けます） |
| MST のインスタンス | `instance <番号> vlan <並び>` と書きます（設定ガイドの形。コマンドリファレンスは `vlans`）。取り込みは両方を読みます |
| BPDU フィルタの既定 | `spanning-tree portfast bpdufilter default` と、`edge` の語を付けずに書きます（PortFast と同じ決まり） |
| ストーム制御の値 | 割合はそのまま、速さ（`500pps`・`64kbps`・`1500bps`）は `level pps <数>`・`level bps <数>` と、k・m・g を使わない数で書きます。下限は同じ行の後ろに付けます（上の値と単位が違えばエラー） |
| MAC アドレステーブル | `mac address-table aging-time` と書きます（古いソフトウェアは `mac-address-table`。取り込みは両方を読みます） |
| ポートミラー | IF 名は正式な名前で書きます（機器は省略形で見せますが、取り込みは両方を読みます）。両方向の行は、向きの語を付けずに書きます |
| MST の優先度 | インスタンス 1 つに 1 行で書きます（`spanning-tree mst 0 priority 4096`。並べた形には戻しません） |
| 機器に 1 本の木の設定 | 別メーカーの「ルートブリッジの指定（機器全体）」「優先度（機器全体）」は、方式が mst のとき、インスタンス 0（共通の木）の `spanning-tree mst 0 root …`・`priority …` に置き換えて知らせます。タイマー（Hello・転送遅延・最大エージ）は、方式が mst のときだけ `spanning-tree mst hello-time` などで書きます（VLAN ごとの木では、VLAN ごとの行に書きます） |
| LACP の送信間隔 | 「LACP の短いタイムアウト」が有効なら `lacp rate fast`、無効なら `lacp rate normal` |
| 優先度の刻み | ポート優先度が 16 の倍数でない、MST の優先度が 4096 の倍数でないときは、エラーにします（機器が受け付けません。VLAN ごとの優先度は V-259 が見ます） |
| 別メーカーの VLAN | VLAN を使っているのに「VLAN」の表が空の機器（スパニングツリーの方式も VTP のモードも空の機器だけ）には、`vlan <番号>` を足して知らせます（G-614。VLAN 1 は足しません） |
| NEC IX だけの列 | MDI の向き、ループ検出、ブリッジグループのエージング・テーブルの大きさ、ポートの既定の優先度などは、当たる行を確かめていないので書きません（G-602 で知らせます） |

### 別メーカーのスイッチ（NEC QX）のデータを書くとき

NEC QX のパック（`nec_qx`）から来るデータ（別紙 A 3.4・3.22・3.24）を、Cisco で書くときの置き換えです（`adapt.yaml`。G-614 で知らせます。試験は `tests/render/other_switch`・`other_switch_failed`）。

| 元のデータ | Cisco での書き方 |
|---|---|
| 「スパニングツリーを使う」が有効 | 書きません（このパックに、スパニングツリーを有効にする行はありません）。無効は置き換えず、G-602（使われなかった値）で知らせます |
| 方式 rstp・stp（機器に 1 本の木） | mst（`spanning-tree mode mst`） |
| 「優先度（機器全体）」「ルートブリッジの指定（機器全体）」 | 方式が mst のとき（上の置き換えで mst になったときも）、MST のインスタンス 0（共通の木）の `spanning-tree mst 0 priority`・`root` として書きます（上の「機器に 1 本の木の設定」） |
| VLAN の「説明」、ユーザの「使える接続方式」 | 書きません |
| ユーザの権限 `level-<数>` | 特権レベルの数 |
| 0 から始まる ACL の順番 | 同じ並びのまま 10・20・30 … に振り直します（Cisco の順番は 1 以上。振り直した ACL は、番号を付けずに書かれます。行のほかの列（ICMP のコード・ToS・時間帯・行の注記）は、そのまま引き継ぎます） |
| 名前が番号で、Cisco の ACL の番号の範囲の外（NEC QX の 2000〜2999 の標準、3000〜3999 の拡張など） | 名前 `ACL-<番号>` に付け替えて書きます（リスト・その行・リストを指す IF／遠隔ログイン／SNMP／QoS の列）。経路制御の方針がそのリストを指しているとき、`ACL-<番号>` がすでにあるときは、エラーです |
| スイッチポートのモード hybrid | タグなしで通す VLAN が「ネイティブ VLAN」の 1 つだけなら、trunk として書きます。ほかはエラー |
| 機器が保存した形の値（SNMP コミュニティ・VRRP の鍵の `cipher …`）、「パスワードの形」が encrypted の特権パスワード、OSPF の認証 hmac_md5 | エラー（G-601） |
| ACL の「行の注記」 | その行と同じ番号の注記の行にして書きます（`<番号> remark <注記>`。上の「コンフィグの生成」） |
| SNMP ユーザ（版 3）、NTP の認証、ループ検出など、別紙 A 3.24 の列のうち Cisco に当たる行を確かめていないもの | 書きません（G-602） |

### 読まない行

| 行 | 理由 |
|---|---|
| `switchport trunk allowed vlan remove …`・`… except …` | 資料では、機器が元の並びから計算する入力の形です（`remove` は前の並びから引く、`except` は並びを裏返す）。計算した後の並びが running-config にどう出るかを資料で確かめられず、`remove` は元の並びがないと値になりません |
| `vlan` の下の `mtu`・`name` 以外の古い媒体の語（`media`・`said`・`ring` ほか） | 入れる列がありません（`mtu` は、構文と範囲を資料で確かめられませんでした） |
| IF の下の `spanning-tree vlan <並び> cost\|port-priority …`・`spanning-tree mst <並び> cost\|port-priority …`（VLAN・インスタンスごとのポートの値） | 入れる表がありません。ポート全体の `spanning-tree cost`・`port-priority` は読みます |
| `spanning-tree mst max-hops`、`spanning-tree uplinkfast max-update-rate …`、`spanning-tree vlan … root … hello-time`、`spanning-tree transmit hold-count` | 入れる列がありません |
| `storm-control unknown-unicast …`、`switchport port-security violation shutdown vlan`、`switchport port-security maximum <数> vlan …` | 入れる列がありません |
| `port-channel load-balance extended …`、`lacp max-bundle`、`port-channel min-links`、`pagp port-priority` | 入れる列がありません |
| `vtp password <文字> hidden\|secret`、`vtp mode … mst\|unknown\|vlan`、`vtp file`、`vtp interface` | 入れる列がありません。資料では、VTP のパスワード・プルーニング・版は設定ファイルに保存されません（`hidden` のときだけ、鍵が 16 進数で出ます） |
| `switch <番号> priority <数>`・`switch <番号> renumber <数>` | 設定の行ではありません（資料では EXEC のコマンドで、running-config に出るという記述がありません） |
| `monitor session <番号> source vlan …`・`… source remote vlan`・`… destination remote vlan`・`… filter …`、出力先の後ろの `encapsulation`・`ingress`、IF を `,`・`-` で並べた行 | 入れる列がありません（1 行に IF 1 つの形だけを読みます）。**M32 で多くを読むようにしました（下の「M32」の節）** |
| `switchport mode private-vlan trunk …`、`switchport private-vlan … trunk …`、VLAN の IF の下の `private-vlan mapping` | 入れる列がありません。**M32 で多くを読むようにしました（下の「M32」の節）** |
| `errdisable detect cause …`、`udld reset`、`lldp tlv-select`・`lldp med-tlv-select`、`cdp advertise-v2`・`cdp log mismatch duplex`・`cdp source-interface` | 入れる列がありません |
| `ip dhcp snooping database …`・`ip dhcp snooping verify mac-address`・`ip arp inspection validate\|limit\|filter`、`ip source binding`、`ip verify source` | 入れる列がありません。**M32 で多くを読むようにしました（下の「M32」の節）** |
| `mac address-table aging-time <秒> vlan <番号>`・`mac address-table static …`・`mac address-table notification …`、古い小型ルータの `mac-address-table secure …` | 入れる列がありません |
| `power inline`、`switchport host`、`ip igmp snooping …` | 入れる列がありません（`mdix auto`・`flowcontrol`・`load-interval`・`keepalive` は、下の「インタフェースの細かい設定」で読みます）。**M32 で多くを読むようにしました（下の「M32」の節）** |

| `errdisable detect cause …`（`no` の付かない形。機器の既定です）、`udld reset`、`lldp tlv-select`・`lldp med-tlv-select`、`cdp advertise-v2`・`cdp log mismatch duplex`・`cdp source-interface` | 入れる列がありません |
| `ip dhcp snooping verify mac-address`・`ip arp inspection filter`・`arp access-list`・`ip arp inspection log-buffer`、`ip source binding`、`ip verify source port-security`（古い形。今の形 `ip verify source mac-check` は読みます） | 入れる列がありません。**M32 で多くを読むようにしました（下の「M32」の節）** |
| `mac address-table aging-time <秒> vlan <番号>`・`mac address-table learning vlan …`、古い小型ルータの `mac-address-table secure …` | 入れる列がありません |
| `mdix auto`、`flowcontrol`、`power inline consumption …`・`power inline police action …`、`load-interval`、`keepalive`、`switchport host`、`ip igmp snooping …` | 入れる列がありません。**M32 で多くを読むようにしました（下の「M32」の節）** |
| `bridge <番号> hello-time\|forward-time\|max-age`、ブリッジグループのエージング、IF の下の `bridge-group <番号> spanning-disabled\|path-cost\|priority` | 入れる列がありません。エージングは、資料の見出しが `bridge-group <番号> aging-time`（グローバル）となっていて、`bridge <番号> aging-time` の形を確かめられませんでした |
| `encapsulation dot1Q <番号> second-dot1q … from-bd`、基本 IF の `dot1q tunneling ethertype` | 入れる列がありません |

### 確かめていないこと

- running-config の中の `dot1Q`・`Vlan`・`Port-channel`・`BVI` の大文字小文字。資料の構文の行は小文字（`interface vlan`・`interface port-channel`・`interface bvi`）です。小型ルータの設定ガイドの running-config の例は `interface Vlan1` でした。取り込みは IF 名の大文字小文字を区別せず、生成は `Vlan10`・`Port-channel1`・`BVI1` の形です。`encapsulation dot1Q` が running-config に出る形は、どの資料にもありません（二重タグの例はどれも小文字の `dot1q`。取り込みは両方を読みます）
- PortFast・BPDU フィルタの `edge` の語が、どの機種・どの版で running-config に出るか。17.12 のコマンドリファレンスは `spanning-tree portfast edge bpdufilter default`、同じ版の設定ガイドは `edge` なしです
- 長い許可 VLAN の並びが、running-config で `switchport trunk allowed vlan add …` の行に分かれること。メーカーの公開の Q&A で見ただけで、コマンドリファレンスの文では確かめていません。1 行に書いた長い並びを機器が受け付けるかも確かめていません
- 番号を並べた VLAN の定義が running-config に出る形。Catalyst 系の資料には、並びを入力できること（`vlan vlan-id` の説明）しかありません。小型ルータの設定ガイドの running-config の例に `vlan 2-4` があったので、その形で読みます。並べた行の下に `name` などの行が続く形は読みません
- スパニングツリーの優先度。コマンドリファレンスの範囲は 0〜65535、設定ガイドは「0〜61440 の 4096 刻み。ほかの値は受け付けない」です。設定ガイドに合わせて V-259 がエラーにします。`root primary`・`secondary` が、running-config に `root …` のまま出るか、機器が決めた `priority` の行になるかは、資料にありません（2 つの資料で、機器が入れる値も違います）。パックは `root …` の行をそのまま読み書きします
- MST の `instance <番号> vlan` と `vlans` のどちらが running-config に出るか（2 つの資料で違います）
- VLAN の定義が running-config に出る条件。資料では、VTP が transparent のとき（と、拡張範囲の VLAN）に出ます。server・client のときは出ないので、取り込んだ vlans の表は空になります（そのため V-251 は、vlans に行がある機器だけを見ます）。VTP が off のときに出るかは、資料にありません
- スイッチポートの既定のモード。機種と版で違います（Catalyst 系は dynamic auto、ルータのスイッチモジュールは dynamic desirable。内蔵スイッチ付きの小型ルータは、古い版では access、新しい版では dynamic auto と設定ガイドにあります）。そのため `defaults.yaml` に既定を書いていません
- 内蔵スイッチ付きの小型ルータの設定ガイドには、トランクの行（`switchport trunk native vlan`・`allowed vlan`・`encapsulation`）と `spanning-tree portfast` の例がありません。この 2 つは、共通のコマンドリファレンスと、ルータに差すスイッチモジュールの設定ガイドで確かめた形のままです。設定ガイドにある上限（VLAN の数が機種で 2〜8、ポートセキュリティの MAC の数）は、パックは確かめません。古い機種の、設定ファイルの外（VLAN データベース）で VLAN を作る書き方は扱いません
- VTP が server・client のスイッチのデータ（vlans の表が空）を、同じ Cisco のコンフィグを生成するとき、パックは VLAN の定義を足しません（スパニングツリーの方式が書かれているため）。新しい機器に VLAN が要るなら、シート「VLAN」に行を足してください。内蔵スイッチ付きのルータでは、スパニングツリーの方式も VTP のモードも書かれていないことが多く、パックが定義を足します（機器が VLAN を設定の外に持つ場合、比較では「ブックにだけある行」として出ます）
- 古い書き方のブリッジで、`bridge <番号> protocol …` の行がないブリッジグループが働くか
- IOS XE の小型ルータのスイッチポートに `monitor session <番号> source <IF>`（`interface` の語なし）と書く例が設定ガイドにあります。この形は読みません
- Catalyst 系で、何も書かないときにスパニングツリーが有効であること（Cisco IOS LAN Switching Command Reference の `spanning-tree vlan` の既定の欄には、時間と優先度だけがあり、有効・無効の記述がありません）。方式 mst を、リージョンの設定なしで書いたときの動き（1 本の木として働くこと）も、資料の文では確かめていません

### 機種の定義（`models.yaml`。別紙 B 6 章）

「新旧対照表（機器）」の「新機種」に下の ID を書くと、新旧対照表（ポート）の新 IF 名の案を、機種のポートの並びから作ります（内蔵スイッチのポートはスイッチのポートへ、L3 のポートは WAN のポートへ。VLAN の IF は `Vlan<番号>`、サブ IF は `<親>.<VLAN 番号>`、PPPoE の論理 IF は `Dialer<番号>`）。ID は製品の名前ではなく、ポートの並びを言う名前です（数字はポートの数）。

| ID | ポート | 根拠 |
|---|---|---|
| `isr-4fe-1fe` | スイッチ `FastEthernet0`〜`3`、WAN `FastEthernet4` | 小型ルータの設定ガイド（4 ポートの FE のスイッチと FE の WAN） |
| `isr-8fe-1fe-1ge` | スイッチ `FastEthernet0`〜`7`、WAN `GigabitEthernet0`・`FastEthernet8` | 同じ設定ガイド（8 ポートの FE のスイッチ、FE と GE の WAN）。スイッチのポートの名前 `FastEthernet0`〜`7` は、「8 ポート」と「WAN は FE8」からの読み取りです |
| `isr-xe-8ge-2ge` | スイッチ `GigabitEthernet0/1/0`〜`7`、WAN `GigabitEthernet0/0/0`・`0/0/1` | IOS XE の小型ルータの設定ガイドの既定の running-config。`0/0/x` が WAN であることは、設定ガイドの本文にはありません |

GE のスイッチ 8 ポートに `GigabitEthernet8` の WAN を持つ形は、読んだ設定ガイドになかったので定義していません（案件フォルダのパックに `models.yaml` を置けば足せます）。

## IPv6（別紙 A 3.23）

構文は、上の「参照した資料」の Cisco IOS IPv6 Command Reference と BGP Command Reference で確かめました。**実機の出力では確かめていません。**

### 読める行と入る表

| 分野 | 読める行 | 入る表 |
|---|---|---|
| 機器全体 | `ipv6 unicast-routing` | devices の「IPv6 の転送」 |
| インタフェース | `ipv6 enable`、`ipv6 address <アドレス> link-local`、`ipv6 address <プレフィックス> eui-64`、`ipv6 address <アドレス>/<長さ> anycast`、`ipv6 address autoconfig [default]`、`ipv6 address dhcp [rapid-commit]`、`ipv6 address <プレフィックスの名前> <下の部分>/<長さ>`、`ipv6 dhcp client pd <名前> [rapid-commit]`、`ipv6 mtu`、`ipv6 traffic-filter <リスト> in\|out`、`ipv6 dhcp server <プール>` | ipv6_interfaces（固定の `ipv6 address <アドレス>/<長さ>` は interfaces） |
| RA の送信 | `ipv6 nd ra suppress [all]`、`no ipv6 nd ra suppress`、`ipv6 nd ra interval <最大> [<最小>]`、`ipv6 nd ra lifetime`、`ipv6 nd managed-config-flag`、`ipv6 nd other-config-flag`、`ipv6 nd ra dns server <アドレス> [<秒>]`、`ipv6 nd prefix <プレフィックス> [<有効> <推奨> [no-autoconfig\|no-onlink]]` | ipv6_interfaces、ipv6_ra_prefixes |
| DHCPv6 サーバ | `ipv6 dhcp pool <名前>` の下の `dns-server <アドレス>`、`import dns-server`、`domain-name` | ipv6_interfaces（プールを付けた IF の行） |
| DHCPv6 サーバ（プレフィックスとアドレスの配布） | `ipv6 local pool <名前> <プレフィックス> <配る長さ>` と、`ipv6 dhcp pool` の下の `prefix-delegation pool <名前> [lifetime <有効> <推奨>]`、`address prefix <プレフィックス>`、`sntp address <アドレス>` | ipv6_interfaces（dhcp_pd_pool・dhcp_pd_length・dhcp_pd_valid・dhcp_pd_preferred・dhcp_address_prefix・dhcp_ntp） |
| スタティック経路 | `ipv6 route [vrf <VRF>] <宛先>/<長さ> [<IF>] [<次ホップ>] [<distance>] [name <名前>]` | ipv6_routes |
| フィルタ | `ipv6 access-list <名前>` の下の `[sequence <番号>] permit\|deny ipv6\|tcp\|udp\|icmp\|esp\|ahp\|<番号> any\|host <アドレス>\|<プレフィックス> [eq\|gt\|lt\|neq <ポート>\|range <ポート> <ポート>] …  [dscp <数>] [established] [fragments] [log] [sequence <番号>]`、`remark` | ipv6_acl_entries |
| プレフィックスリスト | `ipv6 prefix-list <名前> [seq <番号>] permit\|deny <プレフィックス> [ge <数>] [le <数>]` | ipv6_prefix_lists |
| OSPFv3 | `ipv6 router ospf <番号>` の下の `router-id`、`area <エリア> stub\|nssa [no-summary]`、`area <エリア> default-cost`、`area <エリア> range <プレフィックス> [advertise\|not-advertise]`、`passive-interface default\|<IF>`、`default-information originate [always] [metric <数>]`、`redistribute connected\|static\|bgp <AS>`。IF の `ipv6 ospf <番号> area <エリア>`、`ipv6 ospf cost` / `priority` / `hello-interval` / `dead-interval` / `network`。新しい形の `router ospfv3 <番号>`（その下の `address-family ipv6 [unicast]`）と IF の `ospfv3 <番号> ipv6 area <エリア>`（取り込みのみ） | ospfv3_processes、ospfv3_interfaces、ospfv3_areas |
| OSPFv3 の認証 | IF の `ipv6 ospf authentication ipsec spi <SPI> md5\|sha1 [0\|7] <鍵>`、`ipv6 ospf authentication null`、`ipv6 router ospf` の下の `area <エリア> authentication ipsec spi <SPI> md5\|sha1 [0\|7] <鍵>`（IP Routing: OSPF Configuration Guide「IPv6 Routing: OSPFv3 Authentication Support with IPsec」） | ospfv3_interfaces・ospfv3_areas（認証のアルゴリズム・SPI・鍵。`null` は none） |
| BGP（IPv6） | `router bgp` の下の `neighbor <IPv6 アドレス> remote-as` / `description` / `password` / `ebgp-multihop` / `update-source` / `shutdown`。`address-family ipv6 [unicast]` の下の `neighbor <IPv6 アドレス> activate` / `next-hop-self` / `soft-reconfiguration inbound` / `prefix-list <名前> in\|out` / `route-map <名前> in\|out`、`network <プレフィックス>`、`redistribute connected\|static\|ospf <番号>` | bgp_ipv6_neighbors、bgp_processes の「IPv6 の広告経路」「IPv6 の再配布」 |
| トンネル | `tunnel mode ipv6`（IPv6 の網で IPv4 を運ぶ）、`tunnel mode ipv6ip`（その逆）、`tunnel destination <IPv6 アドレス>`、`tunnel destination <ホスト名>` | tunnels |

### 読み方の決まり

- **値を入れない規則**: `ipv6 access-list <名前>`・`ipv6 dhcp pool <名前>`・`address-family ipv6`（`router bgp` と `router ospfv3` の下）は、下の行を持つ入れ物の行です
- **「無視」にする行**: `router ospfv3` の下の `exit-address-family`
- **BGP の IPv6 のネイバー**は、`router bgp` の下に `neighbor <IPv6 アドレス> remote-as` があり、`address-family ipv6` の下に `neighbor <IPv6 アドレス> activate` があるものだけを、bgp_ipv6_neighbors の行にします。`activate` を入れる列はなく、テンプレートはどの行にも `activate` を付けるので、`activate` のないネイバーを行にすると、読み直した設定では IPv6 の経路を交換するネイバーに変わってしまいます（BGP Command Reference の `neighbor activate`:「IPv4 以外のアドレスファミリは、初めは無効」）。`activate` か `remote-as` のないネイバーの行は、どれも「読めなかった」のままです（見本は `tests/import/bgp6_inactive/`）
- **`rapid-commit`** は、`ipv6 address dhcp` と `ipv6 dhcp client pd <名前>` のそれぞれに付く語ですが、表の列（「DHCPv6 の Rapid Commit」）は IF に 1 つで、テンプレートは両方の行に付けます。1 つの IF で 2 つの行の `rapid-commit` の有無が違うときは、後ろにある行を「読めなかった」にします（理由が出ます。見本は `tests/import/rapid_commit/`）
- **読んで、表には入れない語**: BGP の `redistribute ospf <番号>` の番号（生成では、機器に 1 つだけある OSPFv3 のプロセスの番号を書きます）、OSPFv3 の `redistribute bgp <AS>` の AS 番号（BGP の表の AS 番号を書きます）
- フィルタの行の番号は、行の頭（`sequence 10 permit …`）・行の末尾（`… sequence 10`）・番号なしのどれでも読みます。番号のない行には 10 刻みで振ります。プレフィックスリストの `seq` がない行には 5 刻みで振ります（機器の振り方と同じ）
- **フィルタの注記（`remark`）の行。** 「動作」が remark の行にします（番号のない注記は、行と同じように 10 刻みで数えた番号）。表のキーは「フィルタと番号」なので、**注記と同じ番号の行（permit・deny）があるとき**（番号のない注記の数えた番号が、後ろの `… sequence <番号>` と重なる形など）、**注記の後ろに、数えた番号より小さい番号の行が来るとき**（`… sequence 10`・`remark`・`… sequence 15`）は、注記を「読めなかった」に残します。注記を、同じ番号の行の「注記」の列に入れることはしません（その行は permit・deny の行で、注記の行ではありません）。規則は `acl6.remark` と、まとめの `acl6.remark.own`・`acl6.remark.clash` です
- **番号のないフィルタの行で、順番が入れ替わるもの。** 番号のない行に付く番号（行の順に 10 刻み）が、前の行に書いてある番号より大きくならないとき（`… sequence 30` の次の、番号のない行は 20 番になります）は、その行を「読めなかった」に残します（取り込むと、リストの順番が入れ替わります）
- フィルタの `ipv6`（すべてのプロトコル）は、表では `ip` です。ICMPv6 の種類は、番号か、語の対応表（`icmp6_type`）にある語だけを読みます
- DHCPv6 のプールは、名前で IF に結び付けて、IF の行に入れます。1 つのプールを 2 つ以上の IF に付けた設定は、その IF のどの行にも、プールが配るもの（DNS サーバ・ドメイン名・NTP サーバ・端末へ配るアドレス・下流へ配るプレフィックス）が同じように入ります（見本は `tests/import/dhcp6_shared/`）
- `ipv6 local pool` の名前は表に持ちません（生成では `PD-<DHCPv6 サーバの名前>` と付けます）
- OSPFv3 の認証の鍵の `7 <値>`（機器が暗号化して保存した形）は、その形のまま入れます。`0 <鍵>` は鍵そのものです

### 読まない行（「読めなかった」として画面に出ます）

| 行 | 理由 |
|---|---|
| `ipv6 cef`、`ipv6 nd router-preference`、`ipv6 nd ns-interval` など、上の表にない `ipv6 …` の行 | 入れる列がありません |
| `ipv6 dhcp client pd hint …`、`ipv6 dhcp server automatic`、`ipv6 dhcp server <プール>` にオプションを付けた形、`ipv6 dhcp relay destination` | 入れる列がありません |
| 1 つの IF で、`ipv6 address dhcp` と `ipv6 dhcp client pd <名前>` の `rapid-commit` の有無が違うときの、後ろにある行 | 表の列は IF に 1 つで、違う形を持てません（上の「読み方の決まり」） |
| `address-family ipv6` の下に `activate` がない IPv6 のネイバーの行（`remote-as`・`description` など）、`remote-as` がない IPv6 のネイバーの行 | 行にすると、IPv6 の経路を交換するネイバーとして書かれてしまいます（上の「読み方の決まり」） |
| `ipv6 dhcp pool` の下の `prefix-delegation <プレフィックス> <DUID>`（相手ごとに決めたプレフィックス）、`address prefix … lifetime …`、`link-address` など | 入れる列がありません（相手の見分け方がメーカーで違うため、相手ごとの配布は表にしていません） |
| `ipv6 nd prefix` の `default`・`no-advertise`・`off-link`・`no-rtr-address`・日付の形、`ipv6 nd ra interval msec …` | 入れる列がありません |
| `ipv6 route` に `tag`・`nexthop-vrf`・`unicast`・`multicast`・2 つ目の distance を付けた形 | 入れる列がありません |
| フィルタの行のうち、DSCP を名前で書いた形 | IPv6 のコマンドリファレンス（`permit (IPv6)`・`deny (IPv6)`）は、`dscp value` を「0 から 63」の数としてだけ示していて、名前の一覧がありません。IPv4 の一覧を当てはめることはしていません |
| フィルタの行のうち、`flow-label`・`routing`・`mobility`・`reflect`・`evaluate`・`time-range`・`auth`、ICMPv6 のコード、TCP のフラグを 2 つ以上並べた形（ポートの名前・TCP のフラグ 1 つ・`log-input` は読みます） | 入れる列がありません（`reflect`・`evaluate` は、通信の向きを覚えて戻りを通す仕組みで、NEC IX のダイナミックフィルタと形がそろいません。フラグの組み合わせは、NEC IX も 1 行に 1 つです） |
| OSPFv3 の `redistribute` の `match …`・`include-connected`・`metric transparent` の付いた形、`redistribute rip <名前>`、`area … range … cost`、`router ospfv3` の下の `address-family ipv4` | 入れる列がありません（メトリック・メトリックの種類・タグ・ルートマップを付けた形は、「OSPFv3 再配布の指定」の表に入ります） |
| OSPFv3 の `area … virtual-link` | IPv6 のコマンドリファレンスに、`ipv6 router ospf` の下のバーチャルリンクの項がありません（OSPF のコマンドリファレンスの `area virtual-link` は、エリアの番号に「IPv6 のプレフィックスも可」と書いていますが、OSPFv3 での構文の行と例がありません）。確かめられないので読みません（IPv4 の OSPF のバーチャルリンクは読みます） |
| `ipv6 ospf encryption …`、`area … encryption …`（OSPFv3 の暗号化） | 入れる列がありません（認証は読みます。暗号化は、アルゴリズムと鍵の組が多く、NEC IX の OSPFv3 にもないので表にしていません。追加コンフィグに書きます） |
| BGP の `address-family ipv6` の下の `aggregate-address`、`neighbor … maximum-prefix`・`filter-list`・`weight`・`default-originate` など（`send-community [both\|extended]` は読みます）、`address-family ipv6 vrf …`・`vpnv6`・`multicast` | 入れる列がありません（`redistribute` にメトリック・ルートマップを付けた形は、「BGP IPv6 再配布の指定」の表に入ります。VRF の中の IPv6 の BGP は表にしていません。IPv6 のネイバーのこれらの行は、コマンドリファレンスの構文の行が IPv4 のアドレスとピアグループの名前だけを示しています） |
| `tunnel mode gre ipv6`・`ipsec ipv6`、`tunnel mode ipv6ip` の `6rd`・`6to4`・`isatap`・`auto-tunnel`、`tunnel 6rd …` | 入れる列がありません |
| MAP-E（`nat64 map-e domain …` と、その下の `basic-mapping-rule` など）、`nat64 …` | 下の「公開資料で確かめられず、読まないもの」の MAP-E の行のとおりです |
| `icmp-echo <IPv6 アドレス> source-ip <アドレス>` | IPv6 の監視の `source-ip` に IPv6 アドレスを書けるかを、コマンドリファレンス（`icmp-echo` の項は、宛先が IPv4・IPv6 のどちらでもよいとだけ書いています）で確かめられませんでした。`source-interface` の形は読みます |
| `logging host ipv6 <アドレス>` に `transport`・`discriminator` などを付けた形、`ntp server ipv6 <名前>`・`ntp server ip <名前>` | 入れる列がありません（名前の宛先は、IPv4 と同じく読みません） |
| IF の `ospfv3 <番号> area <エリア> ipv6` の語順 | コマンドリファレンスの構文の行（`ospfv3 <番号> ipv6 area <エリア>`）と例の語順が食い違っています。構文の行の形だけを読みます |

### 生成

- 機器全体の `ipv6 unicast-routing` と DHCPv6 のプールは IF の前（`ipv6_global.j2`）、IF の中の行は `ipv6_if.j2`、経路・OSPFv3・プレフィックスリスト・フィルタは BGP の後ろ（`ipv6.j2`）、BGP の IPv6 は `router bgp` の中（`bgp_ipv6.j2`）に書きます
- **OSPFv3 は `ipv6 router ospf` と IF の `ipv6 ospf <番号> area <エリア>` の形で書きます**（`router ospfv3` の形で取り込んだ設定も、この形になります）
- **OSPFv3 の受動**は、IPv4 の OSPF と同じです: 「既定を受動にする」が有効なら `passive-interface default`。IF の行の「受動」は、有効 → `passive-interface <IF>`、無効 → `no passive-interface <IF>`、空 → 書きません（既定と同じことを言う行も、行のとおりに書きます。見本は `tests/render/ospf3_passive/`）
- **RA を送る**: send は `no ipv6 nd ra suppress`、reply_only は `ipv6 nd ra suppress`、off は `ipv6 nd ra suppress all` と書きます（空なら何も書きません）
- フィルタの行の番号は、10・20・30… なら書きません。それ以外は行の末尾に `sequence <番号>` と書きます。注記（remark）の行には番号を書けないので、注記の行の順番が上から 10 刻みで数えた番号と違うときは、理由を付けて止めます
- **置き換えて知らせるもの（G-614）**: 「IPv6 の転送」が空で、IPv6 の経路・OSPFv3・BGP・RA の送信があるとき、`ipv6 unicast-routing` を書きます。「RA で配る DNS の生存時間」が空のとき、1800 秒で書きます
- OSPFv3 の認証は、IF の `ipv6 ospf authentication ipsec spi …`（none は `ipv6 ospf authentication null`）と、`ipv6 router ospf` の下の `area <エリア> authentication ipsec spi …` に書きます
- **DHCPv6 のプールは、名前ごとに 1 回だけ書きます**（その名前を書いた最初の IF の行から。見本は `tests/render/dhcp6_shared/`）。同じ「DHCPv6 サーバ（名前）」を書いた IF の行は、配るものがどれも同じでなければ止まります（G-601。Cisco のプールは名前ごとに 1 つで、名前を書いた IF のどれにも同じものを配ります。見本は `tests/render/dhcp6_shared_failed/`）
- BGP の IPv6 のネイバーは、「相手 AS 番号」が空なら止まります（G-606）
- **書けないもの（理由を付けて止めます。G-601）**: ND プロキシ、「DHCPv6 で情報だけもらう」、もらったプレフィックスに EUI-64 で付ける形、スタティック経路の「ネクストホップの決め方」（ra・dhcp）、RA のプレフィックスの 2 つのフラグを両方無効にする形、トンネルの種類 map_e・auto_ds_lite・auto_ipip、OSPFv3 の再配布の元 rip、VRF の中の IPv6 の BGP、VRF を付けた IPv6 のログ転送先
- **書かない列（値があれば G-602）**: 「DHCPv6 でもらう情報」（Cisco には当たる行がありません）、トンネルの「MAP-E の事業者」「MAP-E のホスト名」「LAN 側 IF（自動設定）」

### IPv6 の宛先（DNS・NTP・syslog・SNMP・回線監視）

| 分野 | 読める行 | 入る表 |
|---|---|---|
| DNS サーバ | `ip name-server [vrf <VRF>] <アドレス> …` の IPv6 アドレス（IP Addressing Services Command Reference。IPv4 と同じ行に並べられます） | devices（DNS サーバ） |
| NTP | `ntp server [vrf <VRF>] <IPv6 アドレス> [prefer] [source <IF>]`（Basic System Management Command Reference） | ntp_servers |
| syslog | `logging host ipv6 <アドレス>`（Embedded Syslog Manager Command Reference。IPv6 の形に VRF はありません） | syslog_servers |
| SNMP | `snmp-server host <IPv6 アドレス> [version 1\|2c] <コミュニティ>`（SNMP Support Command Reference） | snmp_hosts |
| 回線監視 | `ip sla <番号>` の下の `icmp-echo <IPv6 アドレス> [source-interface <IF>]`（IP SLAs Command Reference）、`track <番号> ipv6 route <プレフィックス> reachability`（IP Application Services Command Reference の `track ip route`） | tracks |

- IPv6 アドレスは、機器が大文字で表示しても、小文字に直して入れます
- 生成は、読める行と同じ形です。IPv6 のログ転送先に VRF があれば、理由を付けて止まります（G-601）
- **置き換えて知らせるもの（G-614）**: IPv6 の監視の「送信元アドレス」は、そのアドレスを持つ IF を「送信元 IF」にして書きます（持つ IF がなければ止まります）。「監視の出口の IF」（NEC IX の IPv6 の監視には必ずあります）は、監視先への IPv6 のスタティック経路の出力 IF と同じなら、書かずに知らせます（Cisco の監視は経路表に従って送ります。違うときは G-602 として残ります）
- **名前の回線監視（G-614）**: Cisco の回線監視は 1〜1000 の番号です。名前の行（NEC IX のウォッチグループの名前など）は、表にある番号のいちばん大きいものの次から、名前の順に番号を振って書きます。その監視を指すスタティック経路・冗長化・まとめる監視の行も、その番号にします（IPv4 の監視も同じです）

### 確かめていないこと

- 機器が `show running-config` に出す形: IPv6 の宛先の行（`ntp server` の IPv6 アドレスの大文字・小文字など）、OSPFv3 の認証の鍵の表示（`7` を付けて暗号化して表示するか）
- 機器が `show running-config` に出す形: フィルタの行の番号の位置、`ipv6 nd ra dns server` の秒数が省けるか（構文の行には角かっこがありません）、`no ipv6 nd ra suppress` が表示されるか（生成した文面を読み直すための形として読みます）
- フィルタの番号の付き方: IPv6 のコマンドリファレンス（章「IPv6 Commands: n to re」の `permit (IPv6)`）にあるのは、「By default, the first statement in an access list is number 10, and the subsequent statements are incremented by 10」と、`sequence` の値の範囲までです。番号を書いた行の後ろの番号のない行が、機器の中で「前の行 + 10」になるのか、注記が番号を 1 つ取るのか、running-config が番号をどの行に出すのかは、確かめていません（取り込みは行の順に 10 刻みで数え、順番が入れ替わる形と番号が重なる形を「読めなかった」に残します）
- `ipv6 router ospf` の下の `area <エリア> stub`・`nssa`・`default-cost` と `default-information originate` の `metric` の省略: IPv6 のコマンドリファレンスには `area range` と `area (OSPFv3)` の節しかなく、IPv4 の OSPF と同じ形として読み書きしています
- IPv6 のネイバーを足すと、`address-family ipv4` の側にも `no neighbor <IPv6 アドレス> activate` が要るかどうか（機器の既定による）。この行は書いていません
- `ipv6 tcp adjust-mss <数>` を読み書きします（IP Application Services Command Reference の章「ip tcp adjust-mss through ipv6 tcp adjust-mss」にありました。値は 40〜1940）。NEC IX の `auto` は、パックが「IPv6 MTU（なければ MTU）− 60」に置き換えて G-614 で知らせます。どちらも空なら、理由を付けて止まります
- `tunnel mode ipv6` のトンネルに要るほかの行（MTU など）

## 経路制御・BGP・OSPF の残り（別紙 A 3.19 の「経路制御の残り」）

「読まない行」に残っていた、ルートマップ・BGP・OSPF の書き方を読み書きできるようにしたものです。見本は `tests/import/bgp_more/`・`tests/import/routing_more/`、`tests/render/bgp_more/`・`tests/render/routing_more/` です。構文は、上の「参照した資料」の章ごとの PDF で確かめました。**実機の出力では確かめていません。**

### 読める行と入る表

| 分野 | 読める行 | 入る表・列 |
|---|---|---|
| ルートマップ | `match ip next-hop <ACL> …`、`match route-type local\|internal\|external [type-1\|type-2]`、`continue [<順番>]`、`set comm-list <リスト> delete`、`set extcommunity rt <値> … [additive]`、`set extcommunity soo <値>`、`match ipv6 address prefix-list <名前>`、`match ipv6 address <IPv6 のリスト>`、`set ipv6 next-hop <アドレス> …`、`set ipv6 default next-hop <アドレス> …` | route_policies（match_next_hop_acl・match_route_type・continue_to・set_community_delete・set_extcommunity_rt・set_extcommunity_soo・match_ipv6_prefix_list・match_ipv6_acl・set_ipv6_next_hop・set_ipv6_default_next_hop） |
| ルートマップ（IPv6 のネクストホップ） | `match ipv6 next-hop prefix-list <名前>`（IPv6 Command Reference） | route_policies（match_ipv6_next_hop_prefix_list） |
| IPv6 のポリシールーティング | IF の `ipv6 policy route-map <名前>`、`ipv6 local policy route-map <名前>` | ipv6_interfaces（policy_route）、devices（local_policy_route_v6） |
| BGP のネイバー | `neighbor <アドレス> timers <Keepalive> <Hold>`、`default-originate [route-map <名前>]`、`filter-list <番号> in\|out`、`distribute-list <ACL> in\|out`、`maximum-prefix <数> [<割合>] [discard-extra] [restart <分>] [warning-only]`、`weight <数>`、`send-community both\|extended`、`route-reflector-client`、`advertisement-interval <秒>`、`password 7 <値>` | bgp_neighbors |
| BGP のピアグループ | `neighbor <名前> peer-group`、`neighbor <名前> <上と「対応一覧」のネイバーの設定>`、`neighbor <アドレス> peer-group <名前>` | bgp_neighbors（メンバーの行） |
| BGP の全体 | `timers bgp <Keepalive> <Hold>`、`distance bgp <外> <内> <ローカル>`、`bgp default local-preference <数>`、`no bgp log-neighbor-changes`、`mask` のない `network <アドレス>`、`aggregate-address <アドレス> <マスク> [as-set] [summary-only]` | bgp_processes、bgp_networks、bgp_aggregates |
| BGP（IPv6 のネイバー） | `neighbor <IPv6 アドレス> password 7 <値>`、`address-family ipv6` の下の `neighbor <IPv6 アドレス> send-community [standard\|both\|extended]` | bgp_ipv6_neighbors |
| OSPF | `default-information originate … [metric-type 1\|2] [route-map <名前>]`、`max-metric router-lsa`、`distance <数>`、`distance ospf [intra-area <数>] [inter-area <数>] [external <数>]`、`distribute-list prefix <名前> in`・`distribute-list <ACL> in`・`distribute-list route-map <名前> in`、`area <エリア> virtual-link <ルータ ID> [hello-interval <秒>] [dead-interval <秒>]` | ospf_processes、ospf_virtual_links |

### 読み方の決まり

- **ピアグループは、表に持ちません。** グループの設定を、メンバーの行のうち自分で値を持たない列に入れます（グループを使わずにネイバーごとに書いた設定と同じ意味です）。生成は、いつもネイバーごとの行です（取り込んだ元のグループの名前は引き継ぎません）。メンバーが 1 つもないグループの行は「読めなかった」のままです。IPv6 のアドレスのメンバー（`neighbor <IPv6 アドレス> peer-group <名前>`）は読みません
- **`mask` のない `network <アドレス>`** は、アドレスのクラスの長さで入れます（先頭の数が 1〜126 なら /8、128〜191 なら /16、192〜223 なら /24）。Cisco の技術資料（Document ID 19345）に「クラスの境目（255.0.0.0・255.255.0.0・255.255.255.0）のネットワークは mask を書かなくてよい」「クラス B のネットワークは、mask のない `network <アドレス>` だけで /16 として BGP の表に入る」（資料の例）とあります。コマンドリファレンスの `network (BGP and multiprotocol BGP)` の項は、`mask` を省けることだけを示しています。そのクラスのネットワークのアドレスでない行（`network 192.0.2.64`）は「読めなかった」です。**生成は、いつも `mask` を付けます**
- **`set comm-list <リスト> delete`** は、リストが「permit の、1 行に 1 つのコミュニティを書いた標準のリスト」のときだけ読みます（コマンドリファレンスが、この命令に使えるリストの形として示しているものです）。リストの中身を方針の行の「外すコミュニティ」に入れ、リストはコミュニティのリストの表から外します。ほかの形のリスト（正規表現・deny・1 行に 2 つ以上）を指す行は「読めなかった」です
- **`continue`** の番号を省いた形は、`next`（次の行）として入れます
- **`password 7 <値>`** は、「7 <値>」のままセルに入れます（別紙 A 3.26）
- **`send-community both`** は「コミュニティを送る」と「拡張コミュニティを送る」の両方、`extended` は後者だけが有効です
- **`distance ospf`** は、3 つの種類を 1 行に並べた形も、1 つずつ別の行に書いた形も読みます

### 生成と置き換え（adapt.yaml）

- BGP の全体の行（`timers bgp`・`bgp default local-preference`・`no bgp log-neighbor-changes`）は、VRF が空の行だけに書けます（VRF の行に値があれば、理由を付けて止まります）
- **`distance bgp`** は 3 つの数を組で書きます。空の列には、機器の既定（20・200・200。コマンドリファレンスの `distance bgp` の項）を入れて書きます（意味は変わらないので、知らせません）
- 「外すコミュニティ」は、パックが `CD-<方針名>-<順番>` という標準のリスト（1 行に 1 つ）を作って、`set comm-list CD-… delete` と書きます。同じ名前のリストを自分で作ると止まります
- ネイバーの「受信フィルタ」（プレフィックスリスト）と「受信フィルタ（ACL）」は、同じ向きにどちらか 1 つです（両方あれば止まります）
- OSPF の「経路表に入れる経路の絞り込み」は、3 つの列のどれか 1 つです

### 読まない行（「読めなかった」として画面に出ます）

| 行 | 理由 |
|---|---|
| 符号の付いた `set metric`（`+10`・`-10`） | コマンドリファレンス（`set metric (BGP-OSPF-RIP)`）は、値を「-294967295 から 294967295 の整数」と書いているだけで、符号が「今の値に足す・引く」を表すとは書いていません。意味を確かめられないので、読みも書きもしません（書こうとすると、理由を付けて止まります） |
| `match route-type level-1\|level-2`、`match ip route-source`、`match local-preference`、`match extcommunity`、`match ipv6 next-hop`・`match ipv6 route-source` | 入れる列がありません（IS-IS は表にしていません。拡張コミュニティのリストは表にしていません） |
| `set extcommunity rt range …`・`cost`・`vpn-distinguisher`、`set ipv6 next-hop` の `peer-address`・リンクローカルを並べた形・`encapsulate` | 入れる列がありません |
| `ip extcommunity-list …` | 拡張コミュニティのリストは表にしていません（付ける値のルートターゲット・SoO だけを読みます） |
| `neighbor … timers <Keepalive> <Hold> <下限>`、`timers bgp <Keepalive> <Hold> <下限>` | 3 つ目の数（受け入れる Hold の下限）を入れる列がありません |
| `aggregate-address` の `as-confed-set`・`suppress-map`・`advertise-map`・`attribute-map` | 入れる列がありません |
| `neighbor … remove-private-as`・`local-as`・`fall-over`・`transport`・`ttl-security`・`unsuppress-map`・`next-hop-unchanged`・`version` など | 入れる列がありません |
| IPv6 のアドレスのネイバーの `peer-group`、`neighbor <名前> peer-group` だけがあってメンバーがないグループ | メンバーの行に入れる先がありません |
| OSPF の `distribute-list … in <IF>`、`distribute-list … out [<経路の元>]`、`gateway` の付いた形 | 入れる列がありません（機器全体の、経路表に入れる側だけを読みます） |
| `max-metric router-lsa` に `external-lsa`・`include-stub`・`on-startup`・`summary-lsa` を付けた形 | 入れる列がありません |
| `area <エリア> virtual-link` に `authentication`・`retransmit-interval`・`transmit-delay`・`ttl-security` を付けた形 | 入れる列がありません |
| `default-information originate` (BGP)、`bgp default ipv4-unicast`、`bgp bestpath …` | 入れる列がありません（BGP の `default-information originate` は「0.0.0.0 の再配布を許す」設定で、NEC IX の `originate-default`（デフォルト経路を広告する）と意味がそろいません） |

### 公開資料で確かめられず、読まないもの

公開資料で書き方か意味を確かめられなかったもの、設計データの形に入らないものです。どれも「読めなかった」として画面に出ます（黙って落としません）。

| 書き方 | 探した資料と、読まない理由 |
|---|---|
| VRF の中の IPv6（`ipv6 route vrf …` 以外の、`address-family ipv6 vrf …` の BGP、VRF の OSPFv3） | NEC IX は「IPv6 はルーティング機能を含めて VRF 未対応」です（NEC IX の機能説明書 2.17）。BGP の IPv6 の表は VRF を持たない形で、VRF の中の IPv6 の BGP・OSPFv3 は表にしていません（VRF の中の IPv6 のスタティック経路は読み書きします） |
| ND プロキシ | IPv6 Command Reference の章「ipv6 mo to ipv6 ospf da」（`ipv6 nd …`）にあるのは `ipv6 nd dad-proxy`・`ipv6 nd na glean` などで、NEC IX の `ipv6 nd proxy <LAN 側 IF>`（WAN 側で LAN の端末の代わりに答える）に当たる行は見つかりませんでした。書けないままです（G-601） |
| MAP-E（`nat64 map-e domain <番号>` と、その下の `border-relay-address`・`basic-mapping-rule`・`default-mapping-rule` など） | Cisco の MAP-E は、規則（IPv6 のプレフィックス・IPv4 のプレフィックス・ポートの決め方）を手で書く形です。公開資料の 2 つの版（IP Addressing Configuration Guide, IOS XE 17.x の「Mapping of Address and Port Using Encapsulation」と、IP Addressing: NAT Configuration Guide, 15M&T の同じ名前の章）は、境界の装置の書き方（`border-relay-address` と `default-mapping-rule`）、IF での有効にし方（`nat64 enable` とトンネル IF）、行の置き場所（モードの名前）が食い違っていて、往復できる形を決められませんでした。NEC IX の MAP-E は「事業者を選ぶと、規則を自動でもらう」形だけで（CRM 12 章の `tunnel mode map-e jpix\|ocn\|ocn-fixed`）、規則を手で書く行がありません。Cisco の規則を NEC IX へ書くと、規則の値が使われず事業者の規則で動くので、置き換えもしません。表にせず、読めなかった行のままです |
| ポートの名前のうち番号を確かめられなかったもの、`eq` に複数のポート、同じ名前の `ip nat pool` の複数行 | 上の「ACL・NAT・経路・回線監視・DHCP の残り」の節の「読まない行」のとおりです。`eq <ポート> <ポート>` を 1 行ずつに分ける置き換えは、行の番号を振り直すことになる（10・20 の間に入れられない）ので作っていません |

### 確かめていないこと

- **running-config での形。** `distance ospf` が 1 行にまとまって表示されるか、`neighbor … maximum-prefix` の語の順、`set extcommunity rt … additive` の表示は、資料の構文の行のとおりに書いています。機器が表示する形は確かめていません
- **`mask` のない `network` と auto-summary。** 技術資料は「auto-summary が有効なら、そのクラスのサブネットが経路表に 1 つあれば、クラスのネットワークを BGP の表に入れる」とも書いています。このパックは auto-summary を表にしていないので、広告される経路そのもの（クラスの長さ）だけを読みます
- **ピアグループと、メンバーが自分で書いた設定の優先。** メンバーの行の値を優先し、空の列だけにグループの値を入れています。機器が「メンバーの設定がグループの設定に勝つ」ことは、コマンドリファレンスの文（「メンバーはグループの設定を引き継ぐ」）から読み取ったもので、すべての設定で確かめてはいません
- **IPv6 のネイバーの `password 7`** は、IPv4 と同じ形として読み書きしています

## RIP と RIPng（別紙 A 3.27）

構文は、IP Routing: RIP Command Reference・IP Routing: Protocol-Independent Command Reference・IPv6 Command Reference で確かめました。**実機の出力では確かめていません。** 見本は `tests/import/rip/`・`tests/render/rip/` です。

### 読める行と入る表

| 分野 | 読める行 | 入る表・列 |
|---|---|---|
| RIP（IPv4） | `router rip` の下の `version 1\|2`、`[no] auto-summary`、`network <クラスのネットワーク>`、`passive-interface default`・`[no] passive-interface <IF>`、`default-information originate [route-map <名前>]`、`default-metric <数>`、`distance <数> 0.0.0.0 255.255.255.255`、`timers basic <更新> <無効> <保留> <消す>`、`distribute-list prefix <名前> in\|out [<IF>]`、`redistribute connected\|static\|ospf <番号>\|bgp <AS> [metric <数>] [route-map <名前>]` | rip_processes・rip_interfaces・rip_redistribute（種類 ipv4） |
| RIP の IF | `ip rip send version …`・`ip rip receive version …`、`ip rip v2-broadcast`、`ip rip authentication mode text\|md5`・`ip rip authentication key-chain <名前>` と `key chain <名前>` の下の `key <番号>`・`key-string <鍵>`、`[no] ip split-horizon`、`ip summary-address rip <アドレス> <マスク>` | rip_interfaces |
| RIPng | `ipv6 router rip <名前>` の下の `distance <数>`、`timers <更新> <無効> <保留> <消すまで>`、`distribute-list prefix-list <名前> in\|out [<IF>]`、`no split-horizon`・`poison-reverse`、`redistribute …`。IF の `ipv6 rip <名前> enable`・`default-information originate [metric <数>]`・`metric-offset <数>`・`summary-address <プレフィックス>` | rip_processes・rip_interfaces・rip_redistribute（種類 ipv6） |

### 読み方の決まり

- RIP（IPv4）は、`network` に含まれるアドレスを持つ IF ごとに、RIP インタフェースの行を作ります。`network` の行そのものは表に持ちません
- キーチェーンの名前は表に持ちません（生成では `RIP-<IF の短い名前>` と付けます）
- RIPng は、IF が最初に指したプロセスの名前の設定だけを読みます（ほかの名前の行は「読めなかった」）。生成では `ripng` という名前で書きます
- RIPng の `timers` の 4 つ目（無効になってから消すまで）は、「無効とみなすまで」を足した値（最後の更新から消すまで）にして入れます

### 生成

- 行のある IF のアドレスから、`network` の行を作ります。同じクラスのネットワークのアドレスを持つのに行がない IF があると、その IF でも RIP が動いてしまうので、理由を付けて止めます（G-601）
- **書けないもの（理由を付けて止めます。G-601）**: 「受けない」、RIPng の「送らない」、RIP（IPv4）の poisoned_reverse と IF ごとのデフォルト経路の広告、RIPng のプロセスの行のデフォルト経路の広告・既定の「送らない」・再配布のメトリックの既定、IF ごとに違う RIPng のスプリットホライズン
- **書かない列（値があれば G-602）**: RIP（IPv4）の IF の「メトリックに足す値」（`offset-list` は ACL を使う形です）、再配布の「タグ」

### 読まない行（「読めなかった」として画面に出ます）

| 行 | 理由 |
|---|---|
| `neighbor <アドレス>`、`offset-list`、`ip rip triggered`、`maximum-paths`、`address-family ipv4 vrf …`（VRF の中の RIP）、RIPng の `port`・`default-information only` | 入れる列がありません |
| 2 つ目以降の RIPng のプロセス | 表は、機器に種類ごとに 1 つのプロセスを持ちます |

## インタフェースの細かい設定（別紙 A 3.30。M31）

構文は開発用の控え（公開していません）の「インタフェースの細かい設定（M31）」の資料で確かめました（2026-12-02）。**実機の出力では確かめていません。** 見本は `tests/import/if_more`、生成は `tests/render/if_more`・`if_more_adapt`。

### 読める行と入る列

| 行（`interface` の下） | 入る列 |
|---|---|
| `delay <数>` | 遅延（経路計算用。10 マイクロ秒） |
| `load-interval <秒>` | 負荷の集計間隔 |
| `carrier-delay <秒>`・`carrier-delay msec <ミリ秒>` | リンク断を知らせるまでの待ち（ミリ秒で持ちます） |
| `keepalive <秒>`・`no keepalive`（トンネル以外。トンネルは前からの `keepalive <秒> <回数>`。Dialer もここ） | キープアライブの間隔（`off`） |
| `[no] ip redirects`・`[no] ip unreachables`・`[no] ip mask-reply` | ICMP リダイレクト・到達不能・マスク応答を送る |
| `[no] ip directed-broadcast`、`[no] ip local-proxy-arp` | ダイレクトブロードキャストを転送する、ローカル代理 ARP |
| `ip verify unicast source reachable-via rx\|any [allow-default] [allow-self-ping] [<ACL 番号>]`、`ip verify unicast reverse-path [<ACL 番号>]`（strict として読み、新しい形で書きます） | 送信元の確かめ（uRPF）と、その 3 つの列 |
| `ip virtual-reassembly [in\|out]`（向きなしは in） | 断片の組み立て（向き） |
| `[no] ip route-cache [cef\|same-interface\|policy]`、`[no] ip mroute-cache` | 高速転送の 5 つの列 |
| `ip flow ingress\|egress`、`ip nbar protocol-discovery`、`ip accounting [access-violations] [output-packets]` | フローの統計を取る向き、アプリケーションの統計、IP アカウンティング |
| `arp timeout <秒>`、`hold-queue <数> in\|out` | ARP の生存時間、受信・送信の待ち行列の長さ |
| `[no] logging event link-status`、`[no] snmp trap link-status` | リンクの上下をログに残す・SNMP で知らせる |
| `[no] negotiation auto`、`media-type rj45\|sfp\|gbic\|auto-select`、`[no] mdix auto`、`flowcontrol receive\|send on\|off\|desired` | 自動交渉、使うコネクタ、結線の自動、フロー制御の 2 つ |
| `[no] autostate` | VLAN の IF をポートの状態に合わせて上げ下げ |
| `ip helper-address vrf <VRF> <アドレス>`・`ip helper-address global <アドレス>` | DHCP 中継先と「DHCP 中継先の VRF」（IF に 1 つ。VRF の違う中継先が混ざると、後ろの行は「読めなかった」） |
| `ip address dhcp client-id <IF>` | IPv4 アドレス dhcp と「DHCP で名乗る ID（IF）」 |
| `[no] ipv6 redirects`・`[no] ipv6 unreachables` | ipv6_interfaces の ICMPv6 の 2 つの列 |
| `tunnel path-mtu-discovery`、`tunnel tos <数>`、`tunnel ttl <数>`、`tunnel checksum`、`tunnel sequence-datagrams` | tunnels の 5 つの列 |
| Dialer の `dialer idle-timeout <秒>` | pppoe の「無通信で切る時間」 |

### 生成

- 有効・無効の両方を持つ列は、有効なら行を、無効なら `no …` の行を書きます（機器は既定と違う方だけを表示します）。「アプリケーションの統計」の無効と、トンネルの 3 つの無効は、行がないのと同じなので黙って外します（`adapt.yaml`）
- 負荷の集計間隔が 30〜600 の 30 の倍数でないとき（別メーカーの 5 秒刻みなど）は、上の 30 の倍数に置き換えて知らせます（G-614）
- リンク断の待ちは、1000 で割り切れて 60 秒以内なら秒の形、1000 ミリ秒以内ならミリ秒の形で書きます。ほかの値は止まります
- 止まるもの（G-601）: トンネル IF の「キープアライブの間隔」（シート「トンネル」に書きます）、番号でない「uRPF で落ちたときに見る ACL」、uRPF なしの uRPF の 3 つの列、中継先のない「DHCP 中継先の VRF」、アドレスが dhcp でない「DHCP で名乗る ID」、種類が gre でないトンネルのチェックサム・順番の番号

### 読まない行

| 行 | 理由 |
|---|---|
| `carrier-delay up\|down …`、`ip directed-broadcast <ACL>`、`… reachable-via rx l2-src`、`ip virtual-reassembly` の数の語、`media-type … auto-failover`、`tunnel path-mtu-discovery` の後ろの語、`tunnel bandwidth …`、`snmp trap link-status permit duplicates`、`logging event subif-link-status` | 入れる列がありません |
| `dialer persistent`、`ppp ipcp dns request`・`ppp ipcp route default`・`ppp ipcp address accept`、`ppp multilink`、`ppp mtu adaptive` | 入れる列がありません（`ppp ipcp` のデフォルト経路は、下の「確かめていないこと」のとおり語の順が資料で違います） |
| `dampening` | 入れる列がありません（`no mop enabled`・`no mop sysid` は、M32 から「MOP を使う」「MOP の識別の通知を送る」に入ります） |
| OSPF の IF の残り（`ip ospf mtu-ignore` など）、`ip dhcp relay information …` | 経路・スイッチの担当の節（別紙 A 3.31・3.32） |

### 確かめていないこと

- `ip flow`・`ip nbar protocol-discovery`・`ip mroute-cache`・`autostate`・`negotiation auto`・`media-type sfp`／`auto-select`・`ip virtual-reassembly in`／`out`・`ip address dhcp client-id` は、コマンドリファレンスの章を開けず（または構文の行に無く）、running-config に出る形として読み書きしています
- `ip unreachables` の既定は、コマンドリファレンスの既定の欄では「有効でない」ですが、`no ip unreachables` を読み書きするので、既定に頼りません

## EIGRP（別紙 A 3.28）

構文は、IP Routing: EIGRP Command Reference・IP Routing: Protocol-Independent Command Reference の章の PDF で確かめました（上の「参照した資料」）。**実機の出力では確かめていません。** 見本は `tests/import/eigrp/`・`tests/import/eigrp_named/`・`tests/render/eigrp/`・`tests/render/eigrp_named/` です。

### 読める行と入る表

| 分野 | 読める行 | 入る表・列 |
|---|---|---|
| クラシック（IPv4） | `router eigrp <AS>` の下の `network <アドレス> [<ワイルドカード>]`、`passive-interface default`・`[no] passive-interface <IF>`、`eigrp router-id`、`eigrp stub [connected] [static] [summary] [redistributed]`・`eigrp stub receive-only`、`[no] shutdown`、`[no] eigrp log-neighbor-changes`、`[no] auto-summary`、`default-metric <5 つ>`、`distance eigrp <内部> <外部>`、`variance`、`maximum-paths`、`timers active-time <分>\|disabled`、`distribute-list prefix <名前> in\|out [<IF>]`・`distribute-list <ACL> in\|out [<IF>]`・`distribute-list route-map <名前> in`、`redistribute connected\|static\|rip\|ospf <番号>\|bgp <AS>\|eigrp <AS> [metric <5 つ>] [route-map <名前>]`。VRF は `address-family ipv4 [unicast] vrf <VRF> [autonomous-system <AS>]`（下に `autonomous-system <AS>` も）と `exit-address-family` | eigrp_processes・eigrp_interfaces・eigrp_redistribute（種類 ipv4） |
| クラシック（IPv6） | `ipv6 router eigrp <AS>` の下の、上と同じ行（`network`・`auto-summary`・ACL のフィルタを除く）と `distance <内部> <外部>`・`distribute-list prefix-list <名前> in\|out`。IF の `ipv6 eigrp <AS>` | 同じ（種類 ipv6） |
| IF の下（クラシック） | `ip\|ipv6 hello-interval eigrp <AS> <秒>`、`hold-time eigrp`、`authentication mode eigrp <AS> md5`、`authentication key-chain eigrp <AS> <名前>` と `key chain <名前>` の下の `key <番号>`・`key-string <鍵>`、`[no] … split-horizon eigrp <AS>`、`[no] … next-hop-self eigrp <AS>`、`… bandwidth-percent eigrp <AS> <%>`、`ip summary-address eigrp <AS> <アドレス> <マスク>`・`ipv6 summary-address eigrp <AS> <プレフィックス>` | eigrp_interfaces |
| 名前付き | `router eigrp <名前>` の下の `address-family ipv4\|ipv6 [unicast] [vrf <VRF>] autonomous-system <AS>`、その下の `af-interface default`（`passive-interface`）、`af-interface <IF>`（`[no] passive-interface`、`hello-interval`、`hold-time`、`authentication mode md5`、`authentication key-chain`、`summary-address`、`[no] split-horizon`、`[no] next-hop-self`、`bandwidth-percent`、IPv6 の `shutdown`）、`topology base`（クラシックのプロセスの下と同じ行）、`network`・`eigrp router-id`・`eigrp stub` など、`exit-af-interface`・`exit-af-topology`・`exit-address-family` | 同じ。「名前付きの書き方の名前」に名前 |

### 読み方の決まり

- IPv4 は、`network` に含まれるアドレスを持つ、同じ VRF の IF ごとに、EIGRP インタフェースの行を作ります（OSPF と同じ。`network` の行そのものは表に持ちません）。IF の下の行は、その IF の VRF の EIGRP の AS 番号を書いた行だけを読みます
- IPv6 は、クラシックは IF の `ipv6 eigrp <AS>`、名前付きは IPv6 のアドレスを持つ同じ VRF の IF ぜんぶ（`af-interface <IF>` の下の `shutdown` で外した IF を除く）に行を作ります
- キーチェーンの名前は表に持ちません（生成では `EIGRP-<IF の短い名前>`、IPv6 は `EIGRP6-…` と付けます）
- 同じ機器・種類・VRF の 2 つ目の EIGRP は読みません（表は 1 つ持ちます）

### 生成

- 「名前付きの書き方の名前」が空の行はクラシック、名前のある行は名前ごとに 1 つの `router eigrp <名前>` の下に書きます。クラシックの VRF の行は、全体の経路表の `router eigrp <AS>` の下に `address-family ipv4 vrf …` で書きます
- IPv4 の `network` は、行のある IF ごとに `network <IF のアドレス> 0.0.0.0` と書きます（元の書き方には戻しません。動きは同じで、行の無い IF で EIGRP が動くことはありません）
- 置き換え（`adapt.yaml`。知らせません）: 再配布の元 ospf の「元のプロセス番号」が空で、OSPF（IPv6 は OSPFv3）のプロセスが 1 つだけなら、その番号を書きます
- **書けないもの（理由を付けて止めます。G-601）**: クラシックの VRF の行だけがあって全体の経路表の行が無い、クラシックの IPv6 の VRF、メトリック（5 つ）・優先度（2 つ）の組の片方、スタブの receive_only とほかの値、ipv6 の行の ipv4 だけの列、固定の IPv4 アドレスの無い IF、名前付きと IPv6 のクラシックの IF ごとのフィルタ、IPv6 への RIP の再配布、クラシックで IF の「受動」が「既定を受動にする」と同じ値

### 読まない行（「読めなかった」として画面に出ます）

| 行 | 理由 |
|---|---|
| `offset-list`、`neighbor`、`metric weights`・`metric maximum-hops`・`metric rib-scale`、`traffic-share`、`nsf`、`eigrp default-route-tag`、`eigrp log-neighbor-warnings`、`default-information`、`maximum-prefix`、`add-paths`・`bfd`・`dampening-change`・`dampening-interval` | 入れる列がありません |
| `eigrp stub … leak-map`、距離か `leak-map` の付いた集約、`authentication mode hmac-sha-256`、`distribute-list route-map … out`・`gateway`、`redistribute` の `match`・`tag` など | 入れる列がありません |
| `af-interface default` の下の `passive-interface` 以外の行、名前付きの IPv4 の `af-interface <IF>` の `shutdown` | 「すべての IF の既定」と「IF を止める」を持つ列がありません |
| IF の下の、その IF の VRF の EIGRP と違う AS 番号の行、EIGRP の動いていない IF の行、機器に無い IF の `af-interface` | 当てる EIGRP インタフェースの行がありません |

### 確かめていないこと

- 名前付きの `address-family` が running-config で `unicast` を付けて出るか（付いていても読めます。生成では付けません）、`af-interface`・`topology base` の字下げの深さ
- 語なしの `eigrp stub` の表示（`eigrp stub connected summary` と出ると思われます。どちらも読めます）
- 名前付きの `topology base` で IF ごとの `distribute-list` を書けるか（生成では止めます）

## 確かめていないこと

資料に決まりが書かれていないか、見つけられなかった点です。実機の出力が手に入ったら、ここから確かめます。

### 全般

- running-config の体裁（先頭行、`!` の入り方、字下げ 1 桁、`end`、banner の区切り）。資料の出力例で見ただけです
- 1 行に並ぶオプションの順（`ip route` の `name` と `track` など。どちらの順でも読めます）
- VRF・回線監視・NAT が running-config のどこに出るか。VRF はインタフェースの前、回線監視はインタフェースの後ろで経路の前、NAT はアクセスリストの後ろに書いています（使われる前に定義がある順）
- 端末ログ: 機器がページ送りの跡をどう消すか（後退の文字で消すのか、空白を重ねるのか）。資料に書かれていません。制御文字が残っているログも、残っていないログも読めるようにしてありますが、実機のログでは確かめていません
- 端末ログ: 行ごとに時刻が付くログ（端末ソフトの設定）は読めません
- 生成: 生成した文面を実機に入れて確かめていません。とくに、ハッシュの始まりと種別の番号の対応（資料の例と Cisco Community の記事で見た範囲です）、「線の範囲」に書いた本数の線を機種が持てるか（空のときの `line vty 0 4` は、どの機器にもある 5 本です）、バナーの区切りの文字、すべての有効な IF に `no shutdown` を書くことの影響
- `match qos-group`・`ip name-server vrf`・`tunnel mode` の語の一覧は、検索結果の要約で見ただけです（「参照した資料」）

### 機器の基本

- `service timestamps` の語が、running-config でこの順（`msec` → `localtime` → `show-timezone` → `year`）に出ること（構文の行の順です）。別の順に出る機器の行は「読めなかった」になります

### インタフェース・トンネル・PPPoE

- PPPoE のクライアントに `pppoe enable group global` が要るか。IOS XE の設定ガイドの手順にはあり、古い IOS 12.2T の例にはありません。要ると言い切る文は見つけていません（必ず書いています）
- `dialer-group`・`dialer-list` がなくても PPPoE がつながり続けること。IOS XE の設定ガイドの手順と例に出てこないことと、コマンドリファレンスの「通信があるときだけつなぐ設定をしたときは、これらも要る」という文から、「つなぐきっかけの通信」が空の行には書いていません。古い IOS では要るかもしれません（要るなら「つなぐきっかけの通信」に `ip` と書くと、`dialer-group` と `dialer-list … protocol ip permit` を書きます）
- `ppp chap password`・`ppp pap sent-username … password` の種別の番号（`0`・`7`）。構文の行にはなく、例にだけあります。取り込みは `0` 付きと番号なしを読み、生成は番号なしです
- PPPoE のデフォルト経路を自動で作る行。コマンドリファレンスは `ppp ipcp default route`、新しい設定例は `ppp ipcp route default` と、語の順が違います。どちらも読まず、書きません
- Dialer（PPP）の下の `keepalive` の働き。資料に記述がないので、PPPoE の「監視間隔」には入れず、IF の「キープアライブの間隔」として読み書きします（別メーカーへは、PPP の監視間隔として引き継ぎません）
- Dialer の下の行の並び（`encapsulation ppp` をアドレスの後ろに書いています）
- `pppoe-client dial-pool-number` の後ろの語を 2 つ以上並べられること・その順（コマンドリファレンスの構文は、語を `|` で区切って 1 つだけ選ぶ形です）。引用符で囲んだ `service-name` を機器が受けること
- `dialer-list` の番号の範囲（1 から順に振ります）

### 経路・VRF・OSPF・BGP・冗長化

- `vrf definition` の下の `description`（取り込みと生成の両方にありますが、読んだ資料に構文の行がありません）
- `route-target` を `address-family ipv4` の下に書いた機器で、`vrf definition` のすぐ下に書き直してよいか（どちらにも書けると資料にあります。すぐ下に書いています）
- `ip route` の `permanent` と `tag` の表示の順（構文の順で書き、どの順でも読めます）
- OSPF の `area … range` の既定が「広告する」であること（構文の行で `advertise` が省けることから、既定値として入れています。既定を述べた文は見つけていません）
- `router bgp` の直下に書いたネイバーを、IOS XE が `address-family ipv4` の下に移して表示すること（どちらの形でも読めます）
- VRRP の版 3: running-config での形（グループの下の行の順、`exit-vrrp` が出るか、IPv6 のアドレスを大文字で出すか）。どの順・どちらの形でも読めるように書いてあります。`preempt` だけの行（遅れなしの有効）を受け付けるか（生成では書きません）。`track` の `decrement` を省いたときに下げる値（コマンドリファレンスに既定の値が書かれていません）。`vrrpv2` を付けたグループが、版 2 の相手と実際にどう話すか（設定ガイドの「VRRPv2 しか話さない機器とつなぐため」という説明だけで入れています）
- `no standby <グループ> preempt`・`no vrrp <グループ> preempt` が running-config に出るか（入力としては受け付けられる形です。VRRP は既定が有効なので、無効にした機器では出るはずです）

### 経路制御の方針

- ルートマップ・AS パスのリスト・コミュニティのリストが running-config のどこに出るか（プレフィックスリストの後ろに書いています）。ルートマップの下の行の並び（どの順でも読めます）
- `match community` の完全一致の語。コマンドリファレンスの構文は `exact` です。機器が `exact-match` と表示するかもしれないので、取り込みは両方を読み、生成は `exact` です
- `set community` に値を並べたときの `additive` の位置（構文は値の後ろです。行の最後に書いています）と、コミュニティが `AA:NN` と 1 つの数のどちらで表示されるか（`ip bgp-community new-format` によります。どちらも読めます。この行そのものは読みません）
- `set ip next-hop self`（BGP Command Reference にあります）を、ポリシールーティングの方針に書いたときの働き
- `match ip next-hop prefix-list <名前>` の形（読んだコマンドリファレンスの構文には、ACL の形しかありません。読まず、書きません）

### アクセスリスト・NAT・回線監視・DHCP

- アクセスリスト・プレフィックスリストが running-config のどこに出るか（経路の後ろに書いています）
- アクセスリストの番号が出る版と出ない版の境目
- 注記の行に番号を付ける書き方（`15 remark …`）は IOS XE 16.12 以降の設定ガイドにあるもので、それより前の版で受け付けられるかは確かめていません。行が 10 刻みで「行の注記」もないリストでは番号を書かないので、当たりません
- 注記を、説明する行と同じ番号にした形（`10 remark …` と `10 permit …`）が、running-config にこの順で出ること。公開の不具合情報（CSCvv91741）の回避策の例で見た形で、設定ガイドには例がありません。取り込みは、注記が行の前でも後ろでも同じ行の「行の注記」にします。番号のない注記と番号を書いた行が同じリストに混ざる出方があるかは、確かめていません（その注記は「読めなかった」に残ります。番号のない注記が、機器の中で番号を 1 つ取るのか、次の行に付くのかも、確かめていません）
- 名前が番号のリストを `ip access-list standard 10` と入れたとき、機器が `access-list 10 …` と `ip access-list standard 10` のどちらで出すか
- 番号のアクセスリスト（拡張）のポート付きの行が、running-config に出る形（名前付きのリストの行と同じ形として読みます）
- **running-config での語の順番。** アクセスリストの行の末尾の語は、順番を問わずに読みます。生成の順番は、上に書いたとおりで、資料の構文の行に合わせています。機器が表示する順番は確かめていません
- **UDP のポートの名前の番号**は、IOS の資料ではなく、ASA の設定ガイドの表によります（同じ名前が同じ番号を指す、という前提です）
- **`ip nat inside source static network` の長さ**は、`/26` の形で書きます。機器が `/26` とマスクのどちらで表示するかは確かめていません（取り込みは両方を読みます）
- **つないだリストの名前**（`Gi0-0-in`）は、このパックが決めたものです。同じ名前の ACL がすでにあれば、理由を付けて止まります
- **時間帯の時刻**は、書かれたとおりの字（`8:00`）で持ちます。機器が `08:00` と表示する版があれば、往復の確認（G-604）で違いが出ます
- `ip nat inside source static tcp|udp <内側> <ポート> interface <IF> <ポート>` の形。コマンドリファレンスの構文の行が、この箇所で崩れています（`interface` の語があることだけ読めます）
- IP SLA の `timeout` が `threshold` より短いと受け付けられないこと。資料には「threshold は timeout を超えられない」とあり、そこから `threshold` を先に書いています。実機では確かめていません
- `track` を、それを使う `ip route … track` より先に書く必要があるか（先に書いています）
- `ip sla` の `frequency` と `timeout` が、`icmp-echo` の下に出るか横に出るか（両方を読めます）

### IPsec

- `crypto map` の `match address` が指すアクセスリストを、マップより先に定義しておく必要があるか（先に書いています）
- IKE の提案が 2 つ以上ある機器で、どの提案がどの相手に使われるか（機器が相手と折り合いを付けます）。取り込みは、番号の小さい順に 1 番目を IPsec の行、2 番目以降を「IPsec 追加の提案」に入れ、生成は 10・20・30… の番号で書きます
- トランスフォームセットの `esp-sha256-hmac`・`esp-sha384-hmac`・`esp-sha512-hmac`。コマンドリファレンスの語の表（A to C、2021-01-11）には SHA-2 の語が 1 つもありません。メーカーの文書に出てくるのは、例と表示だけです（`esn` の項の例 `esp-aes esp-sha512-hmac`、ASR 920 の設定ガイドの表示 `esp-sha384-hmac`・`esp-sha512-hmac`、cBR の設定ガイドの `esp-aes esp-sha256-hmac`、SD-WAN の設定ガイドの `[esp-sha384-hmac | esp-sha256-hmac]`、データモデルのページの選択肢）。3 語とも、その字面で読み書きしています
- `esp-gcm` の 128 ビットを running-config がどう表示するか（`esp-gcm` と書き、`esp-gcm 256` だけを 256 と読んでいます。コマンドリファレンスの「既定は 128 ビット」「`esp-gcm 256`」からの読みです）
- `no crypto ipsec nat-transparency udp-encaps` が IKE の版 2 の NAT 越えも止めるか（コマンドリファレンスは版を分けて書いていません。機器に 1 つの設定として、全部の行に当てています）
- `tunnel protection ipsec policy ipv4` と `tunnel protection ipsec profile` の行の並び（設定例の順で、policy を先に書いています）。このコマンドは IOS XE 16.12.1 で入ったもので、それより前の版・IOS 15 にはありません（版で止める決まりは入れていません）
- L2TP/IPsec の受け口で、動的なマップにアクセスリスト（UDP 1701）を付けない形と付ける形の、どちらが機器の推す形か（メーカーの設定例は付けていません。取り込みはどちらも読み、生成は対象通信の行があるときだけ付けます）
- 名前が「マップ名/番号」でない行を入れるマップの名前（`CMAP-<IF 名>`）は、このパックの決まりです（31 字などの長さの上限は確かめていません）
- `crypto isakmp key` の種別の番号 `0`（平文の印）。取り込みは `0` 付きと番号なしを読み、生成は番号なしです（`6` は暗号化した形で、`6 <値>` のまま持ちます。「読み方の決まり」の「IPsec」）
- IKE 版 2 の行（`crypto ikev2 …`）が running-config でどの位置・どの順に出るか、キーリングの `peer` の下の字下げ、`keyring local <名前>` と `keyring <名前>` のどちらで出るか（どちらも読めます。生成は `keyring local`）
- IKEv2 のキーリングの `pre-shared-key <鍵>`（`local`・`remote` のない形）。コマンドリファレンスの構文の行は `{local | remote}` を省けない形で、「既定は対称の鍵」という文と設定例に、語のない形があります。生成は、鍵が 1 つなら語のない形です
- IKEv2 の `dpd` の再送間隔の範囲（コマンドリファレンスに範囲がありません。値は表のままを書きます）
- IKE 版 1 で、名前で書いた相手の鍵（`crypto isakmp key … hostname`）がメインモードで使われるか。コマンドリファレンスには「メインモードでは、鍵はアドレスだけで引く」とあります。生成はこの形で書きますが、つながるかどうかは確かめていません
- `crypto isakmp key <鍵> address 0.0.0.0`（マスクなし）と `0.0.0.0 0.0.0.0` のどちらで表示されるか（両方を読み、マスク付きで書きます）
- 動的なクリプトマップを指す項目を、マップの中でいちばん大きい番号にする決まり（コマンドリファレンスの勧め）。生成は、表の行の番号のままです
- `self-identity address` が送るアドレス（自分側 IF のアドレスと同じときだけ書いています）
- ISAKMP プロファイルの下の `keepalive <秒> retry <秒>` は読むだけで、生成は機器全体の `crypto isakmp keepalive` です
- 「有効量（キロバイト）」の範囲はメーカーで違います（Cisco は 2560 以上）。範囲の外の値も、表のままを書きます
- `match identity address 0.0.0.0`（どの相手でも）の書き方。コマンドリファレンスの構文は `address <アドレス> [<マスク>] [<fvrf>]` で、`0.0.0.0` の意味を書いた文は読めていません（`0.0.0.0` だけの形と、マスク `0.0.0.0` を付けた形の両方を読み、マスクなしで書きます）
- 外側の VRF を名前で書いた `crypto keyring <名前> vrf <VRF>` と `match identity address <アドレス> <マスク> <VRF>` の設定例（構文の行と説明だけで、値の入った例は公開資料に見つかりませんでした）。`tunnel vrf` を IPsec のトンネル IF で使った設定例も同じです（`tunnel vrf` の例は、IPsec でないトンネルです）
- IKE 版 1 の仮想テンプレートに `tunnel source` を書いてよいか（メーカーの版 1 の例にはなく、版 2 の例にあります。表に「送信元」があるときだけ書きます）。仮想テンプレートの下の `no shutdown`（ほかの IF と同じに書いています）
- ISAKMP プロファイルの下の行の並び（`vrf`・`keyring`・`self-identity`・`match identity`・`virtual-template` の順で書いています）
- `nat force-encap`: コマンドリファレンスに項目がなく、設定ガイド（Session Initiation Protocol Triggered VPN）の本文で確かめました
- 種別 `6` の鍵を、`key config-key password-encryption` の親の鍵が違う機器に入れたときの動き（元に戻せないはずです。同じ機器へ書き戻す使い方を想定しています）

### QoS

- QoS の表示の形（cmdref 7.16・7.17）: 既定の `match-all` が出るか、DSCP・precedence が名前と数のどちらで出るか、`match ip dscp` の `ip` が付くか、`police` が 1 行か複数行か、`shape`・`police` の値が bps に直って出るか、クラスの下の動作の順。取り込みはどの形でも読みます
- `traffic-shape rate` の値の単位と、省いたバーストが表示で補われるか（4 つ目の数（バッファの上限）は読みません）。`rate-limit` の条件と bps の並び（「条件の後ろに bps」として読みます）。隠されたコマンド（`priority-group`・`custom-queue-list`）が 15.x の running-config に残るか
- サブインタフェースやトンネルに、絞る速さのないキュー付きのポリシーを当てられるか（古い資料では、親のシェーピングを持つ二段のポリシーが要ります。今の IOS XE でも要るかは確かめていません。パックは足しません）
- QoS の新しい行（`police … pir …`、`shape peak`、`random-detect`、`queue-limit … bytes`）が、running-config にどの形で出るか（1 行か複数行か、既定の語が出るか）。取り込みは、コマンドリファレンスの構文の形を読みます
- `random-detect prec-based` を IOS XE が受け付けるか。パックはコマンドリファレンスの `prec-based` で書きます。IOS XE 17.x の設定ガイド（Queue Limits and WRED）の構文と例は `precedence-based` だけです（取り込みは両方を読みます）
- `queue-limit` と `random-detect` を同じクラスに書けるか。コマンドリファレンスの `queue-limit` の項は「mutually exclusive」と書き、パックはこれに合わせて止めます（G-601）。IOS XE 17.x の設定ガイド（Queue Limits and WRED）には、同じクラスに両方を書いた例があります（`queue-limit 50 ms` の下に `random-detect dscp-based`）。IOS XE の機器から読んだ両方のある行を書くときは、どちらかを追加コンフィグに移してください

### L2TP

- L2TP（別紙 A 3.21）: `l2tp-class`・`pseudowire-class`・`vpdn-group` とその下の行が running-config でどの位置・どの並びで出るか（設定ガイドの例の順で書いています）。`protocol` の行がない `pseudowire-class` を機器がどう扱うか（行がない設定は読みません）。`cookie size` の書き方（手順の表と設定例で形が違うため、読みも書きもしません）。Virtual-Template の `encapsulation ppp` が表示されるか（設定ガイドの例にはあります。読まず、書きません）。Virtual-Template に `no shutdown` を書いてよいか（ほかの IF と同じに書いています）。`l2tp tunnel password`・`password`（`l2tp-class`）の種別の番号（`0`・`7`）は構文の行になく、例にだけあります
- L2TP の利用者を `password`（`secret` でなく）で書いたユーザと見なす決まりは、資料の決まりではなく、このパックの読み方です（Cisco は利用者とログインのユーザを分けて持ちません）
- `Virtual-Template` の下に、LAC が PPPoE を受けるために要る行がほかにあるか（`ppp authentication` だけを書きます）。Cisco の LAC で PPPoE を受ける設定例は、資料で確かめられていません（`bba-group` と `vpdn-group` の `request-dialin` を、それぞれの構文で書いています）

### VLAN とスイッチ、IPv6、ルートマップ・BGP・OSPF

それぞれの節の「確かめていないこと」にあります。

## スイッチ・セキュリティ・サービスの残り（M31。別紙 A 3.32）

仕様書 14.33.5。構文は開発用の控え（公開していません）の「スイッチ・セキュリティ・サービスの残り（M31）」の資料で確かめました（Catalyst 9300 のコマンドリファレンス 17.12、Catalyst 9300 のセキュリティとシステム管理の設定ガイド 17.12、IOS の IP Addressing Services・Security・IP Application Services・Flexible NetFlow・QoS のコマンドリファレンス）。

### 読める行と入る表

| 行 | 入る表・列 |
|---|---|
| `ip dhcp snooping information option allow-untrusted`（`no` の形も）、`ip dhcp snooping database <URL>`、`ip arp inspection validate [src-mac] [dst-mac] [ip]`、`mac address-table notification change [interval <秒>\|history-size <数>]`、`mac address-table notification mac-move`、`dot1x system-auth-control`、`[no] spanning-tree etherchannel guard misconfig`、`no errdisable detect cause <原因>` | l2_settings |
| `mac address-table static <MAC> vlan <番号> interface <IF>\|drop` | mac_static |
| IF の下の `switchport trunk pruning vlan`、`switchport block unicast\|multicast`、`power inline auto\|static [max <mW>]`・`never`・`port priority high\|low`・`police`、`ip verify source [mac-check]`、`ip arp inspection limit rate <数> [burst interval <秒>]`・`limit none`、`authentication host-mode\|open\|order\|priority\|port-control\|periodic\|timer reauthenticate\|violation`、`mab [eap]`、`dot1x pae`、`dot1x timeout tx-period`、`dot1x max-reauth-req` | switchports |
| `object-group network <名前>`（下の `description`・`host`・`<アドレス> <マスク>`・`range`・`group-object`）、`object-group service <名前>`（下の `description`・`tcp\|udp\|tcp-udp [source <比べ方>] [<比べ方>]`・`icmp [<種類>]`・プロトコル・`group-object`） | object_groups、object_group_entries（中身は 10 刻みの番号） |
| 拡張 ACL の `object-group <サービス>`（プロトコルの位置）・`object-group <ネットワーク>`（アドレスの位置） | acl_entries の service_group・src_group・dst_group |
| DHCP のプールの `netbios-name-server`・`netbios-node-type`・`next-server`・`bootfile`・`host`・`hardware-address`・`client-identifier`、`option <番号> ip\|hex\|ascii` | dhcp_pools、dhcp_options（hex は点を外して持ちます。書くときは 4 文字ごとに点を入れます） |
| `[no] service dhcp`、`[no] ip dhcp conflict logging`、`ip dhcp ping packets\|timeout`、`ip dhcp database <URL>`、`[no] ip dhcp relay information option`、`ip dhcp relay information trust-all`、`ip nat translation timeout\|tcp-timeout\|udp-timeout\|dns-timeout\|icmp-timeout\|syn-timeout\|finrst-timeout <秒>\|never`、`ip nat log translations syslog`、`ip access-list logging interval`、`ip icmp rate-limit unreachable [df] <ミリ秒>`、`control-plane` の下の `service-policy input\|output` | ip_services |
| `ip nat inside source route-map <名前> interface <IF> overload`・`… pool <名前> [overload]`、`ip nat inside source static … [extendable] [no-alias] [route-map <名前>]`、`ip nat inside source static tcp\|udp … [extendable] [no-alias]`、`ip nat outside source static <外側> <内側> [extendable] [no-alias]` | nat_rules（route_map・no_alias、種類 outside_static） |
| `flow record`（`description`・`match …`・`collect …`）、`flow exporter`（`description`・`destination [vrf]`・`source`・`transport udp`・`export-protocol`・`template data timeout`・`dscp`）、`flow monitor`（`description`・`record`・`exporter`・`cache timeout active\|inactive`・`cache entries`）、IF の下の `ip flow monitor <名前> input\|output` | flow_records、flow_exporters、flow_monitors（IF は if_input・if_output。項目の語は `_` でつないで持ちます） |

### 読まない行（理由）

| 行 | 理由 |
|---|---|
| ゾーンのファイアウォール・古い検査（`ip inspect`）のうち、アプリケーション（L7）の検査など | M32 で、ゾーン・ゾーンの組・L3/L4 のクラスとポリシー・検査の設定・古い検査を読むようにしました。まだ読まない行は、下の「ゾーンのファイアウォールと古い検査」の節の「読まない行」 |
| `access-session …` と `service-policy type control subscriber …`（新しい形の 802.1X） | 動きを決めるのが、別に書くポリシー（`policy-map type control subscriber`）で、入れる表がありません。古い形の `authentication …` は読みます。**M32 で多くを読むようにしました（下の「M32」の節）** |
| `authentication event …`・`authentication timer restart\|inactivity`・`authentication fallback`・`dot1x timeout` の `tx-period` 以外、`dot1x critical …`・`authentication critical …` | 入れる列がありません（主なものから読みました）。**M32 で多くを読むようにしました（下の「M32」の節）** |
| 古い NetFlow（`ip flow-export …`・`ip flow-cache …`・IF の `ip flow ingress\|egress`） | Flexible NetFlow と持ち方が違い、入れる表がありません。**M32 で多くを読むようにしました（下の「M32」の節）** |
| DHCP のプールの `class`・`update arp`・`import all`・`option … instance …`、空白のある `option … ascii "…"` | 入れる列がありません。**M32 で多くを読むようにしました（下の「M32」の節）** |
| `ip access-list log-update threshold`、`ip access-list resequence` | 前者は構文を資料で確かめられませんでした。後者は設定を並べ直す命令で、running-config に残りません |
| `ip icmp rate-limit unreachable … log …` | 入れる列がありません |

### 生成で決めたこと

- オブジェクトグループは ACL の前に書きます。中に入れるグループを先に書きます（互いに入れ合うときは止めます）
- `ip verify source` の MAC も見る形は、今の形 `ip verify source mac-check` で書きます
- `power inline` の上限（mW）だけがあって給電の形が空のときは止めます（`auto` か `static` を書いてください）
- `control-plane` は QoS のポリシーの後ろ（ip_services.j2）に書きます。フローの送り先の `source` の IF は、IF より前に書きます（機器に IF が無いと受け付けられないことがあります。確かめていません）

### 確かめていないこと

- 802.1X の行が running-config に出る順（`authentication host-mode`・`open`・`order`・`priority`・`port-control`・`periodic`・`timer`・`violation`・`mab`・`dot1x …` の順で書いています）
- オブジェクトグループのサービスの行で、`eq` を省いた入力（`tcp 200`）が表示で `tcp eq 200` になるか（設定ガイドの表示の例は `tcp eq www` です。取り込みは `eq` などの語のある形だけを読みます）
- `ip nat translation max-entries <数>`（語のない形）が IOS XE で受け付けられるか

## 経路・ポリシーの残り（別紙 A 3.31。仕様書 14.33.4。2026-12-02）

出典は開発用の控え（公開していません）の「経路・ポリシーの残りの構文」（Cisco の OSPF・BGP・Protocol-Independent・First Hop Redundancy Protocols・IP SLAs・IP Application Services の各 Command Reference。PDF）。見本は `tests/import/routing_rest/`・`tests/render/routing_rest/`（架空の値。前のパックでは 235 行のうち 134 行が「読めなかった」で、今は 15 行）。

### 読める行と入る表

| 分野 | 読める行 | 入る表・列 |
|---|---|---|
| キーチェーン | `key chain <名前>` の下の `key <番号>`、その下の `key-string [0\|7] <鍵>`、`accept-lifetime`・`send-lifetime <始め> {infinite\|<終わり>\|duration <秒>}`、`cryptographic-algorithm hmac-sha-1\|hmac-sha-256\|aes-128-cmac` | key_chains（RIP の IF の鍵としてだけ使うチェーンは、今までどおり rip_interfaces の鍵。下の「読み方の決まり」） |
| BFD | `bfd-template single-hop\|multi-hop <名前>` の下の `interval min-tx … min-rx … multiplier …`。IF の下の `bfd interval … min_rx … multiplier …`、`bfd template <名前>`、`no bfd echo`。OSPF の `bfd all-interfaces`、IF の `ip ospf bfd`。BGP の `neighbor … fall-over bfd`。`ip route static bfd <IF> <アドレス>` | bfd_templates、bfd_interfaces、ospf_processes の bfd_all、ospf_interfaces の bfd、bgp_neighbors の fall_over_bfd、static_routes の bfd |
| OSPF のプロセス | `timers throttle spf <3 つ>`、`timers throttle lsa [all] <3 つ>`、`max-metric router-lsa on-startup <秒>\|wait-for-bgp`、`nsf [ietf\|cisco]`、`nsf ietf helper disable`、`[no] compatible rfc1583`、`capability vrf-lite`、`default-metric`、`summary-address <アドレス> <マスク> [not-advertise] [tag <数>]` | ospf_processes、ospf_summaries |
| OSPF のエリア | `area … nssa [no-redistribution] [default-information-originate [metric <数>] [metric-type 1\|2]] [no-summary]`、`area … default-cost`、`area … authentication [message-digest]`、`area … filter-list prefix <名前> in\|out`、`area … range … cost <数>` | ospf_areas、ospf_ranges |
| OSPF の IF | `ip ospf mtu-ignore`、`ip ospf retransmit-interval`、`ip ospf transmit-delay`、`ip ospf database-filter all out`、`ip ospf authentication key-chain <名前>` | ospf_interfaces |
| BGP 全体 | `bgp bestpath compare-routerid`・`med missing-as-worst`・`med confed [missing-as-worst]`、`bgp always-compare-med`、`bgp deterministic-med`、`bgp graceful-restart [restart-time\|stalepath-time <秒>]`、`bgp cluster-id`、`bgp confederation identifier\|peers`、`no bgp fast-external-fallover`、`bgp maxas-limit`、`timers bgp <ka> <hold> <min>` | bgp_processes（VRF が空の行） |
| BGP のアドレスファミリ（全体・VRF） | `bgp dampening [<4 つ>]`、`table-map <名前> [filter]`、`maximum-paths [ibgp] <数>`、`default-information originate`、`default-metric`、`network … mask … route-map <名前>`、`aggregate-address … [suppress-map\|advertise-map\|attribute-map <名前>]`、`redistribute ospf <番号> match internal\|external 1\|external 2\|nssa-external 1\|2 …` | bgp_processes、bgp_networks、bgp_aggregates、bgp_redistribute |
| BGP のネイバー（ピアグループも） | `local-as <AS> [no-prepend [replace-as [dual-as]]]`、`next-hop-self all`、`remove-private-as [all [replace-as]]`、`transport connection-mode passive`、`ttl-security hops`、`timers <ka> <hold> <min>`、`fall-over [bfd]`、`advertise-map <名前> exist-map\|non-exist-map <名前>`、`disable-connected-check`、`allowas-in [<数>]`、`as-override` | bgp_neighbors |
| VRF | `import map <名前>`（`ip vrf` の下、`address-family ipv4` の下）、`address-family ipv6` と下の `route-target` | vrfs の import_map・ipv6・rt6_import・rt6_export |
| スタティック経路 | `ipv6 route … tag <数>` | ipv6_routes の tag |
| 経路制御の方針 | `match length <下限> <上限>`、`match source-protocol <プロトコル> [<番号>]`、`set ip next-hop verify-availability <アドレス> <順番> track <番号>`、`set ip next-hop recursive <アドレス>` | route_policies |
| 回線監視 | `track … interface <IF> ip routing`、`object <番号> not`、`ip sla` の下の `vrf`・`request-data-size`・`tos` | tracks の up_when（ip_routing）・members_not・vrf・data_size・tos |
| HSRP・VRRP | `standby\|vrrp <番号> ip <アドレス> secondary`、`standby <番号> timers [msec] <値> [msec] <値>`、`standby <番号> preempt delay [minimum <秒>] [reload <秒>] [sync <秒>]`、`standby\|vrrp <番号> authentication md5 key-chain <名前>\|key-string [7] <鍵>`、`vrrp <番号> authentication [text] <鍵>`、`vrrp <番号> description`・`shutdown`・`timers advertise msec <数>`・`timers learn`、`standby\|vrrp <番号> name <名前>`、`standby <番号> mac-address` | fhrp |
| 既定の行 | `ip cef`、`ipv6 cef`、`ip classless` | （値を入れない） |

### 読み方の決まり

- **監視つきのネクストホップ**は、`set ip next-hop verify-availability` の行の順（機器は順番の小さい順に出す）に「アドレス:回線監視の番号」を並べます。順番の数は持たず、書き戻しは 10・20…
- **経路を作ったプロトコル**は `bgp:64496`・`ospf:1`・`connected` の形で持ちます
- `allowas-in` の数のない行は 3（機器の既定）として持ち、`allowas-in 3` と書き戻します
- **スタティック経路の BFD**: `ip route static bfd <IF> <アドレス>` は、同じ出力 IF とネクストホップを持つ VRF の無い経路の「ネクストホップを BFD で監視」を有効にします。使う経路が無い行は「読めなかった」です（表に入れる所がありません）。`vrf`・`group`・`passive`・`unassociate` の付いた行も「読めなかった」です
- **エリアの認証**: `area <エリア> authentication [message-digest]` があるエリアの IF は、IF に `ip ospf authentication` の行が無く鍵の行だけでも、その鍵を ospf_interfaces に入れます（認証の列は空のまま）
- **RIP のキーチェーン**: キーチェーンはどれも key_chains に入ります。RIP の IF の鍵としてだけ使われるチェーン（鍵が 1 つ・期間と方式なし・OSPF と冗長化から指されない）は、RIP の IF の行に鍵を写したうえで key_chains から外します（RIP のテンプレートが IF ごとに `RIP-<IF>` のチェーンを書くので、同じ鍵を 2 回書かないため）
- `nsf` だけの行は `nsf cisco` と同じ（OSPF Command Reference の `nsf (OSPF)`）として読みます

### 生成

- キーチェーンと BFD のひな形は `routing_pre.j2`（VRF の後、インタフェースの前）、OSPF の IF の残りと IF の BFD は `routing_if.j2`、冗長化の残りは `fhrp_more.j2`（グループの行の後）
- 組で書く値の片方だけ（SPF・LSA の 3 つ、ダンプニングの 4 つ、BFD の間隔の 3 つ、パケットの長さの下限と上限）は G-606 で止まります
- 一緒に書けない値（Hello・Hold・広告間隔の秒とミリ秒、認証の鍵とキーチェーン、`ttl-security` と `ebgp-multihop`、条件付き広告の 2 つの条件、IF の BFD の間隔とひな形、`local-as` の後ろの語の並び、起動後の 2 つの「通過させない」）は G-601 で止まります。同じ出力 IF とネクストホップの経路で「ネクストホップを BFD で監視」がそろっていなければ止まります（Cisco の BFD はネクストホップごとの設定のため）
- VRRP の版 3 の形（機器の「VRRP の版（IPv4）」が 3）では、冗長化の足した列（2 つ目以降の仮想 IP・説明・グループ名・ミリ秒の間隔・`timers learn`・キーチェーン・有効）は書き方を確かめていないので止まります
- HSRP の「有効」が無効の行は止まります（HSRP のグループを止める行を確かめていません）。HSRP の md5 の認証は、鍵（`key-string`）かキーチェーンで書きます（前は止めていました）

### 読まない行（「読めなかった」として画面に出ます）

- 列にしにくいもの: `track … list threshold weight|percentage`、`ip sla` の udp-jitter・tcp-connect（回線監視ではないため）、`ip sla responder`・`ip sla reaction-configuration`・`ip sla enable reaction-alerts`、`ip sla schedule` の `life forever start-time now` 以外の形、`timers lsa arrival`・`timers pacing …`、`max-metric router-lsa` の `external-lsa`・`summary-lsa`・`include-stub`、`area … nssa … nssa-only`・`area nssa translate`、`ip ospf demand-circuit`・`flood-reduction`・`resync-timeout`・`ttl-security`・`prefix-suppression`・`dead-interval minimal`、`bgp scan-time`・`bgp listen`・`bgp asnotation`、`neighbor … transport path-mtu-discovery`・`capability orf`・`send-label`・`unsuppress-map`・`dmzlink-bw`・`version`、`neighbor … fall-over bfd single-hop|multi-hop`、`address-family vpnv4`、`standby use-bia`・`follow`・`track … shutdown`・`delay minimum`、`bfd map`・`bfd slow-timers`、`match metric … +- …`・`set metric +<数>`・`set level`・`set automatic-tag`・`set dampening`・`set as-path prepend last-as`・`match tag list`・`match local-preference`・`match extcommunity`・`match ip route-source`
- 資料で構文を確かめられなかったもの: `bgp bestpath as-path multipath-relax`、`network … backdoor`、`set vrf`・`set global`、VRF の `export map`、ルートマップの `description`、`ispf`、OSPF の `graceful-restart`、`ip subnet-zero`
- 作りが要るもの: `no bgp default ipv4-unicast`（このパックはネイバーを有効にする行〈`activate`〉を書かないので、読むと IPv4 の経路を交換しないネイバーに変わります）

### 確かめていないこと

- 足した行が running-config に出る順と、既定の行（`ip cef` など）が出るかどうか（取り込みは順を問わず読みます）
- `area … range … cost` の IPv4 の構文（IPv6 の構文の行で確かめました）、`redistribute ospf … match nssa-external`（構文の行に無い語。同じ形で読み書きします）、`allowas-in` と `as-override` の項そのもの（ピアポリシーテンプレートの一覧と例で確かめました）
- キーチェーンの期間の形（`hh:mm:ss Month date year`）の月の書き方（資料の例の `Jan` の形で読みます）


## 機種固有の設定（M32。別紙 A 3.35。仕様書 14.34.3）

その機種・そのソフトウェアだけの設定の行（ライセンス・冗長・起動時の診断・Call Home・スタック・Catalyst が初めから持つ機器あての通信のポリシー・音声の既定・プログラマビリティ）は、列に分けず、表「機種固有の設定」（platform_lines）に**機器の書き方のまま 1 行ずつ**入れます。同じメーカーへは、そのまま書き戻します。別のメーカーのパックは書かずに、機器ごとに 1 件知らせます（G-614）。

### 読める行と入る表

規則は `import/14_platform.yaml`（ID は `plt.` で始まります）と、IF の下の行は `import/20_interfaces.yaml` の `plt.if.*`。

| かたまり | 行 | 入る所 |
|---|---|---|
| プラットフォーム・メモリ | `[no] platform punt-keepalive disable-kernel-core`、`platform qfp utilization monitor load`、`platform hardware throughput level|crypto`、`[no] platform shell`、`platform usb disable`、`memory-size iomem`、`memory reserve` | platform_lines |
| ライセンス | `license accept end user agreement`、`license boot level|module`、`license feature`、`[no] license smart …` | platform_lines |
| 冗長・診断 | `redundancy`・`transceiver type all`（下の行ごと）、`diagnostic bootup level`、`[no] diagnostic monitor syslog`、`power redundancy-mode` | platform_lines |
| Call Home | `[no] service call-home`、`call-home`（下の行ごと。`profile` の下も） | platform_lines |
| スタック | `stack-mac persistent timer`・`stack-mac update force`、`software auto-upgrade enable`、`stackwise-virtual`（下の行ごと）、IF の `stackwise-virtual link|dual-active-detection` | platform_lines |
| Catalyst の全体 | `system mtu routing|jumbo`、`sdm prefer`、`mls qos aggregate-policer …`、`auto qos srnd4`、`auto qos global compact`（ほかの MLS QoS の行は「古い Catalyst の QoS」の列） | platform_lines |
| 機器あての通信の既定のポリシー | `class-map match-any system-cpp-…`、`policy-map system-cpp-policy`（どちらも下の行ごと） | platform_lines（QoS の表には入れません） |
| 既定の行 | `service internal`・`service unsupported-transceiver`、`ip forward-protocol nd`・`ip tftp blocksize`・`no ipv6 cef`、`multilink bundle-name`、`subscriber templating`、`cts logging verbose`、`mmi …`、`scheduler max-task-time`、`exception data-corruption buffer truncate`、`config-register`、`aqm-register-fnf` | platform_lines |
| プログラマビリティ | `iox`、`netconf-yang`、`restconf`、`app-hosting appid`・`telemetry ietf subscription`・`wsma agent`・`wsma profile listener`（下の行ごと） | platform_lines |
| 音声の既定 | `mgcp behavior …`、`sccp …`、`voice-card`・`voice service`・`mgcp profile`・`gatekeeper`・`sccp ccm group`・`dial-peer voice`・`dspfarm profile`・`voice-port`・`telephony-service`（下の行ごと） | platform_lines |
| MOP | IF の `[no] mop enabled`・`[no] mop sysid` | interfaces の「MOP を使う」「MOP の識別の通知を送る」 |
| 筐体の製品 ID | `license udi pid … sn …` | 無視（機器が自動で付ける行） |

前から読めていた行（見本で確かめました）: `vrf definition Mgmt-vrf`・`Mgmt-intf` と管理用 IF の `vrf forwarding`（VRF とインタフェース）、`switch <n> provision`（スタックのメンバー）、`spanning-tree extend system-id`・`vlan internal allocation policy`・`mac address-table aging-time`・`lldp run`・`errdisable recovery`（L2 の全体設定）、`control-plane` の `service-policy input`（IP サービスの全体設定）、`ip cef`・`ip classless`、`boot-start-marker`・`boot-end-marker`・`version`（無視）、`! Last configuration change at …`・`! NVRAM config last updated at …`（区切り）。

### 読み方の決まり

- 「設定の行」は、字下げを除き、空白を 1 つにそろえた形です。「かたまり」は、その行が入るかたまりの最初の行（入れ子は「 / 」でつなぎます。3 段まで）
- 「順番」は読んだ順に 1 から振ります。書き戻しは順番の順です（行の並びではありません）
- かたまりの下の行は、中身を問わずに入れます（解釈しません）。ただし `password`・`secret`・`key`・`key-string`・`community`・`credentials` の語を持つ行は読みません（「設定の行」は秘密の列ではなく、持ち出しで伏せられないため。「読めなかった」に出ます）
- `class-map match-any system-cpp-…`・`policy-map system-cpp-policy` は、QoS の規則より先に当たります。ほかの名前の `class-map`・`policy-map` は QoS の表に入ります
- IF の種類に、資料に出る名前を足しました（`pack.yaml`。`TwentyFiveGigE`・`HundredGigE`・`AppGigabitEthernet`・`Cellular` など 15 個）

### 生成

- `templates/platform.j2`（管理の後ろ）と `templates/if_platform.j2`（IF の下）。「書き方のメーカー」が cisco_ios の行だけを書きます。ほかの行は外して知らせます（G-614）
- かたまりの最初の行が表に無い行、IF が「インタフェース」の表に無い行は、理由を付けて止まります（G-601）
- 機種が変わるとき（ルータ → スイッチ など）も、行はそのまま書きます。パラメータブックの「機種固有の設定」のシートを見直してください

### 読まない行（「読めなかった」として画面に出ます）

| 行 | 理由 |
|---|---|
| `platform console serial|virtual`、`pnp profile`、`no ip gratuitous-arps`、`upgrade fpd auto`、`facility-alarm` | 公開資料で形を確かめられませんでした |
| ~~`hw-module …`、`diagnostic monitor interval|threshold`、`transport-map`、`platform trace`~~ | 2026-12-04 から、機器の書き方のまま読みます（「読まなかった行を機種固有の設定に」の節） |
| ~~`controller …`・`card type`・`network-clock`・`isdn`~~ | 2026-12-04 から、機器の書き方のまま読み、IF より前に書きます（同じ節） |
| IF の `encapsulation slip`（Async・Cellular）、`security …`・`login on-success log`・`crypto pki …`・`device-tracking …`・`ip admission …` | ほかのかたまり（PPP・管理・スイッチ）の行です |

### 確かめていないこと

- `cts logging verbose`・`aqm-register-fnf`・`mmi …` は、資料の `show running-config` の出力例にあるだけで、コマンドの項を読んでいません（値の範囲は見ていません。数は数字として読みます）
- 音声・WSMA・アプリケーションホスティング・テレメトリのかたまりの、下の行の構文（書かれたとおりに持ちます）
- 行が running-config に出る順（取り込みは順を問わず読み、書き戻しは「順番」の順です。機器が並べ直す順とは違うことがあります）

## ゾーンのファイアウォールと古い検査（別紙 A 3.33。仕様書 14.34.1。M32）

構文は、Cisco IOS Security Command Reference（Commands A to C・D to L・M to R・S to Z）の本の PDF と、Security Configuration Guide: Zone-Based Policy Firewall（Cisco IOS XE 16 の本と、Cisco IOS Release 15M&T の本）の PDF で確かめました（2026-12-02。読んだ項は下の表）。**実機の出力では確かめていません。** 見本は `tests/import/zone_fw/`・`tests/import/zone_fw_cbac/`・`tests/import/zone_fw_app/`・`tests/render/zone_fw/`・`tests/render/zone_fw_app/`・`tests/render/zone_fw_failed/` です。

| 資料 | 項 |
|---|---|
| Security Command Reference: Commands A to C | `alert (zone-based policy)`、`audit-trail (zone)`、`class type inspect`、`class-map type inspect` |
| 同 Commands D to L | `description (identify zone)`、`dns-timeout`、`drop (zone-based policy)`、`icmp idle-timeout`、`inspect`、`ip inspect`・`ip inspect alert-off`・`audit-trail`・`dns-timeout`・`log drop-pkt`・`max-incomplete high`／`low`・`name`・`one-minute high`／`low`・`tcp finwait-time`・`tcp idle-time`・`tcp max-incomplete host`・`tcp synwait-time`・`tcp window-scale-enforcement loose`・`udp idle-time`、`log (parameter-map type)` |
| 同 Commands M to R | `match access-group`、`match class-map`、`match protocol (zone)`、`max-incomplete`、`one-minute`、`parameter-map type inspect`・`inspect-global`、`pass`、`police (zone policy)`、`policy-map type inspect` |
| 同 Commands S to Z | `service-policy type inspect`、`sessions maximum`、`tcp finwait-time`・`tcp idle-time`・`tcp max-incomplete`・`tcp synwait-time`・`tcp window-scale-enforcement loose`、`udp idle-time`、`zone security`、`zone-member security`、`zone pair security`、`zone-mismatch drop` |
| 同 Commands M to R・S to Z（アプリケーションの検査。2026-12-02 の 2 回目） | `parameter-map type regex`、`reset (zone-based policy)`、`service-policy (policy-map)`（アプリケーションの名前の一覧）。Commands A to C の `class-map type inspect`（L7 のクラスの構文とアプリケーションの名前の一覧: aol・edonkey・fasttrack・gnutella・gtpv0/1/2・h323・http・icq・imap・kazaa2・msnmsgr・pop3・sip・smtp・sunrpc・winmsgr・ymsgr） |
| Security Configuration Guide: Zone-Based Policy Firewall（Cisco IOS Release 15M&T） | 「Configuring Layer 7 Protocol-Specific Firewall Policies」（HTTP のクラスの `match` の形・HTTP のポリシーの `allow`・`log`・`reset`、IMAP・POP3・SMTP のクラス〈`match data-length gt <数>`〉） |
| Security Configuration Guide: Zone-Based Policy Firewall（Cisco IOS XE 16） | 章「Zone-Based Policy Firewalls」（ゾーン・ゾーンの組・`class class-default`・`log dropped-packets` の 2 つの形）、IPv6 の章（`match access-group name <IPv6 の ACL>`） |

### 読める行と入る表

| 分野 | 読める行 | 入る表 |
|---|---|---|
| ゾーン | `zone security <名前>\|default` と下の `description`、IF の下の `zone-member security <名前>` | fw_zones（IF は「属する IF」に並びます） |
| ゾーンの組 | `zone-pair security <名前> source <ゾーン>\|self\|default destination <ゾーン>\|self\|default` と下の `description`・`service-policy type inspect <ポリシー>` | fw_zone_pairs |
| クラス（L3/L4） | `class-map type inspect match-any\|match-all <名前>` と下の `match protocol <名前>`・`match access-group <番号>`・`match access-group name <名前>`・`match class-map <名前>` | fw_classes・fw_class_matches |
| ポリシー（L3/L4） | `policy-map type inspect <名前>` の下の `class type inspect <クラス>`・`class class-default` と、その下の `inspect [<検査の設定>]`・`pass [log]`・`drop [log]`・`police rate <bps> [burst <バイト>]` | fw_policies |
| 検査の設定 | `parameter-map type inspect <名前>\|global\|default` の下の `alert on\|off`・`audit-trail on\|off`・`log dropped-packets [enable\|disable]`・`dns-timeout`・`icmp idle-time`（`idle-timeout` も）・`udp idle-time`・`tcp idle-time`・`tcp finwait-time`・`tcp synwait-time`・`max-incomplete low\|high`・`one-minute low\|high`・`tcp max-incomplete host <数> [block-time <分>]`・`sessions maximum`・`tcp window-scale-enforcement loose`・`zone-mismatch drop`。IOS XE の `parameter-map type inspect-global` の下は `alert on\|off`・`log dropped-packets`・`zone-mismatch drop` | fw_parameters（種類 map・device） |
| アプリケーション（L7）の検査 | `class-map type inspect <アプリケーション> match-any\|match-all <名前>` と下の `match <条件>`（条件は語のまま）、`policy-map type inspect <アプリケーション> <名前>` の下の `class type inspect <アプリケーション> <クラス>`・`class class-default` と、その下の `allow`・`reset`・`log`、L3/L4 のポリシーのクラスの下の `service-policy <アプリケーション> <ポリシー>`、`parameter-map type regex <名前>` と下の `pattern <正規表現>` | fw_classes（アプリケーション）・fw_class_matches（アプリケーションの条件）・fw_policies（アプリケーション・動作 allow・reset・アプリケーションの検査のポリシー）・fw_regex |
| 古い検査（CBAC） | `ip inspect name <名前> <プロトコル> [alert on\|off] [audit-trail on\|off] [router-traffic] [timeout <秒>]`、IF の下の `ip inspect <名前> in\|out`、全体の `ip inspect audit-trail`・`alert-off`・`log drop-pkt`・`dns-timeout`・`max-incomplete low\|high`・`one-minute low\|high`・`udp idle-time`・`tcp idle-time`・`tcp finwait-time`・`tcp synwait-time`・`tcp max-incomplete host <数> block-time <分>`・`tcp window-scale-enforcement loose` | fw_inspect_rules・fw_inspect_bindings・fw_parameters（種類 classic） |

### 読み方の決まり

- ポリシーのクラスの順は、書かれた順に 10 刻みの「順番」で持ちます。`class class-default` は default。動作の行が無いクラス（`class class-default` だけの行）は、動作を空のまま持ちます
- クラスの条件は、書かれた順に 10 刻みの「順番」で持ちます（番号はコンフィグに無いので、比べるときは並びの順で突き合わせます）
- `match access-group name <名前>` の名前は、IPv4 の ACL でも IPv6 の ACL でもよいので、型は文字です（チェック V-340 が、どちらの表にも無い名前を見つけます）
- `zone-member security` だけがあって `zone security` の行が無いゾーンも、ゾーンの行になります（生成では `zone security` の行も書きます）
- `icmp idle-time` は、コマンドリファレンスの見出しが `icmp idle-timeout`、例が `icmp idle-time` なので、両方を読み、`icmp idle-time` で書きます
- `log dropped-packets`（語なし。IOS XE の設定ガイドの形）は `log dropped-packets enable` と同じに読みます

### 生成

- 順は、検査の設定 → 正規表現 → クラス（ほかのクラスを指すクラスは、指されるクラスの後）→ アプリケーションのポリシー → ゾーンの組のポリシー（default は最後）→ ゾーン → ゾーンの組 → 古い検査の全体の設定と規則。IF の `zone-member security`・`ip inspect <名前> in|out` は IF の下に書きます
- **書けないもの（理由を付けて止めます。G-601）**: 1 行に 2 つ以上（か 0）の条件、クラスの行が無い条件、inspect の行の「記録する」、inspect でない行の「検査の設定」「絞る速さ」「絞るバースト」、速さの無いバースト、数の無い「超えた宛先を止める時間」、機器の既定と同じ値を書いた列（検査の設定の「TCP のウィンドウスケールを厳しく見ない」「ゾーンの組が合わない通信を捨てる」の無効、古い検査の「警告を出す」の有効・「通信の記録を出す」の無効）、古い検査の tcp・udp・h323 でない行の「機器自身の通信も検査する」、インタフェースの表に無い IF
- アプリケーションのクラスの条件は「アプリケーションの条件」をそのまま `match` の後ろに書きます。L3/L4 のクラスに「アプリケーションの条件」、アプリケーションのクラスにプロトコル・ACL・ほかのクラスがあれば止めます。アプリケーションのポリシーの動作は allow・reset（と `log`）だけ、ゾーンの組のポリシーは inspect・pass・drop だけ。`service-policy <アプリケーション> <ポリシー>` のアプリケーションは、指すポリシーの「アプリケーション」です（V-344）
- 種類 device（`parameter-map type inspect-global`）と classic（古い検査）の行は、このパックが読む列だけを書きます。ほかの列に値があれば、使われなかった値（G-602）として指摘に出ます

### 読まない行（「読めなかった」として画面に出ます）

| 行 | 理由 |
|---|---|
| アプリケーション（L7）の検査のうち、`match-any`・`match-all` の無いクラス、アプリケーションのポリシーの下の `allow`・`reset`・`log` でない行（`drop` など）、URL フィルタ（`class-map type urlfilter`・`policy-map type inspect urlfilter`・`parameter-map type urlfpolicy` ほか）、`parameter-map type protocol-info` | 入れる列がありません（アプリケーションの検査は 2026-12-02 に読むようにしました。条件の語は確かめずにそのまま持つので、資料にない形でも読みます） |
| `match protocol <名前> signature`・`match protocol <名前> <パラメータマップ>`、`match security-group source\|destination <番号>` | 入れる列がありません |
| `match-any`・`match-all` の無い `class-map type inspect <名前>` | コマンドリファレンスの構文は、どちらかを必ず書く形です（どちらが既定かを、資料と実機で確かめていません） |
| 検査の設定の `… ageout-time <秒>` の付いたタイムアウト、`sessions rate`、`sessions packet`、`tcp half-open\|half-close\|idle reset`、`udp half-open idle-time`、`log summary`・`log flow-export`、`max-incomplete low\|high unlimited`、`redundancy`、`application-inspect` | 入れる列がありません |
| `parameter-map type inspect-global` の下の、上に書いた 3 つ以外（`max-incomplete [tcp\|udp\|icmp]`・`aggressive-aging`・`tcp syn-flood limit`・`vrf <VRF> inspect <名前>` など）、`parameter-map type inspect-zone`・`inspect-vrf`・`urlfilter`・`protocol-info` などほかの種類のパラメータマップ | 入れる表がありません |
| ゾーンの組の下の `platform inspect match-statistics per-filter` | 入れる列がありません |
| 古い検査: `ip inspect name` の HTTP の `java-list`・`urlfilter`、SMTP の `max-data`、`rpc program-number`、`fragment`、`appfw`、`parameter max-sessions`、IMAP・POP3 の `reset`・`secure-login`、tcp・udp・h323 でないプロトコルの `router-traffic` | 入れる列がありません（`router-traffic` は、資料がこの 3 つだけに書けるとしています） |
| 古い検査: 全体の設定の `vrf <VRF>` の付いた行、`ip inspect tcp block-non-session`・`hashtable`・`tcp reassembly`・`waas enable`・`L2-transparent dhcp-passthrough`、IF の下の `ip inspect <名前> in\|out redundancy …` | 入れる列がありません |

### 別メーカーへ（NEC IX・NEC QX）

ゾーンの組ごとに「検査して戻りを通す」設定は、NEC IX・NEC QX にありません。NEC IX へは、NEC IX のパックが IF ごとのフィルタと動的フィルタに置き換えて書きます（通る通信を広げない形だけ。2026-12-03 から、ゾーンが 3 つ以上の形と、外側のアドレスが決まっていない〈PPPoE・DHCP〉形も置き換えます。NEC IX のパックの README の「ゾーンのファイアウォール（置き換え）」）。NEC QX には状態を見るフィルタが無いので、新機器が NEC QX の機器に 8 つの表のどれかの行があれば、機種の定義の `unsupported` でエラー（G-607）にし、機種が分からなければテンプレートが同じ文で止めます（G-601）。

NEC IX のデータから来た ACL の種類 stateful（NEC IX の動的フィルタ）は、このパックでは書けないので、理由を付けて止めます（G-601。ゾーンのファイアウォールの検査で設計し直す）。種類 device の検査の設定の 6 つの時間（NEC IX の `ip access-list dynamic timer`）は、このパックが種類 device では書かないので、使われなかった値（G-602）になります。

### 確かめていないこと

- running-config に出る行の順と字下げ（取り込みは順を問わず読みます）、既定と同じ値の行が出るかどうか
- `match-any`・`match-all` を書かなかったクラスが running-config にどちらで出るか
- 検査の設定の `log dropped-packets` が、IOS と IOS XE でどちらの形で出るか（両方を読み、種類 map は `enable` を付けて、種類 device は語なしで書きます）
- `ip inspect name` の行で、`alert`・`audit-trail`・`router-traffic`・`timeout` が running-config に出る順（構文の行の順で読み書きします。別の順の行は「読めなかった」になります）
- `match protocol` に書けるプロトコルの名前の一覧（資料は「機器のヘルプで見る」としています。名前はそのまま持ちます）

## 管理の残り（別紙 A 3.34。仕様書 14.34.2。M32）

構文は開発用の控え（公開していません）の「管理の残り（M32）」の資料（SNMP Support・Security〈A〜Z の 4 冊〉・Basic System Management・Configuration Fundamentals・Embedded Syslog Manager・Embedded Event Manager・HTTP Services・IP Application Services・IP Addressing Services・IPv6・Terminal Services・Wide-Area Networking の各 Command Reference、Cisco Networking Services と PKI の設定ガイド、Catalyst 9300 17.12 のコマンドリファレンスとセキュリティの設定ガイド。どれも PDF）で 2026-12-02 に確かめました。**実機の出力では確かめていません。** 見本は `tests/import/mgmt_rest`（架空の値。区切りを除いて 373 行。前の規則では 308 行が「読めなかった」で、今は 17 行）、生成は `tests/render/mgmt_rest`。規則は `import/13_mgmt_rest.yaml`（ID は `mg2.`）、テンプレートは `templates/mgmt_rest.j2`・`line_more.j2` と、`services.j2`・`system.j2`・`mgmt.j2`・`lines.j2` に足した所です。

### 読める行と入る表

| 行 | 入る表・列 |
|---|---|
| `snmp-server group <名前> v1\|v2c\|v3 auth\|noauth\|priv [context] [read] [write] [notify] [access [ipv6 <名前>] [<ACL>]]` | snmp_groups |
| `snmp-server view <名前> <枝> included\|excluded` | snmp_views |
| `snmp-server user <名前> <グループ> v1\|v2c\|v3 [encrypted] [auth md5\|sha\|sha-2 256\|384\|512 <鍵>] [priv des\|3des\|aes 128\|192\|256 <鍵>] [access …]` | snmp_users（`encrypted` の鍵は「encrypted <値>」） |
| `snmp-server community <文字> view <ビュー> …`・`… ipv6 <名前> …` | snmp_communities の view・ipv6_acl |
| `snmp-server host <アドレス> [vrf] [informs\|traps] [version 1\|2c\|3 <段>] <コミュニティかユーザ> [udp-port] [<通知の種類>…]` | snmp_hosts の notify_type・udp_port・vrf・traps・security_level |
| `snmp-server source-interface traps <IF>` | 前からの「SNMP 通知の送信元」（`trap-source` と同じ） |
| `snmp-server source-interface informs`・`engineID local`・`ifindex persist`（`snmp ifmib ifindex persist` も）・`packetsize`・`queue-length`・`trap-timeout`・`chassis-id`・`system-shutdown`・`trap link ietf`・`manager`・`tftp-server-list`・`ip dscp`・`inform …`・`context` | mgmt_settings |
| `login block-for … attempts … within …`・`login quiet-mode access-class`・`login delay`・`login on-failure log`・`login on-success log`、`security passwords min-length`・`security authentication failure rate <回> log`、`enable algorithm-type md5\|sha256\|scrypt`、`aaa local authentication attempts max-fail` | mgmt_settings |
| `username … algorithm-type <方式> secret <平文>`・`one-time secret …`・`privilege <段>`（1 行だけの形）・`nopassword`・`autocommand`・`nohangup`・`noescape`・`access-class <番号>`・`view <名前>` | users の hash_algorithm・one_time・privilege・nopassword・autocommand・nohangup・noescape・acl・view |
| `ip ssh server algorithm encryption\|mac\|kex\|hostkey\|publickey\|authentication …`・`ip ssh client algorithm encryption\|mac …`・`ip ssh dh min size`・`logging events`・`rsa keypair-name`・`dscp`・`port <番号> rotary <グループ>` | mgmt_settings |
| `ip ssh pubkey-chain` → `username <名前>` → `key-hash <種類> <指紋> [<名前>]` | ssh_public_keys |
| `ip tcp …`（synwait-time・path-mtu-discovery [age-timer]・selective-ack・timestamp・ecn・window-size・mss・queuemax・chunk-size・keepalive）、`[no] service pad\|config\|nagle\|linenumber\|compress-config\|udp-small-servers\|tcp-small-servers\|exec-wait\|prompt config\|slave-log\|pt-vty-logging\|telnet-zeroidle\|password-recovery`・`service counters max age`、`[no] ip source-route`・`ip bootp server`・`ip finger`（`service finger` も）・`ip gratuitous-arps`、`ip telnet source-interface`、`ip domain list\|timeout\|retry\|round-robin`、`ip dns server`、`memory free low-watermark`、`exception …`、`process cpu statistics limit …`、`scheduler allocate\|interval\|process-watchdog` | system_settings |
| `process cpu threshold type total\|process\|interrupt rising … interval … [falling … interval …]` | cpu_thresholds |
| `ip host [vrf <VRF>] <名前> <アドレス>…` | host_names |
| `alias <モード> <別名> <コマンド>`、`privilege <モード> [all] level <段> <コマンド>`、`menu <名前> …` | command_aliases、command_privileges、menus（1 行のまま） |
| `kron policy-list <名前> [conditional]` → `cli …`、`kron occurrence …` → `policy-list …` | kron_policies、kron_occurrences |
| `event manager applet <名前> [<指定>]` → `description`・`event`・`trigger`・`action`・`trap`・`class`、`event manager environment <名前> <値>` | event_applets（1 行のまま）、event_variables |
| `file prompt`・`file verify auto`、`clock save interval`・`clock initialize nvram`、`ip http timeout-policy`・`max-connections`・`secure-ciphersuite`・`secure-trustpoint`・`client source-interface`・`port`・`secure-port`・`path`・`session-idle-timeout`・`secure-client-auth`・`[secure-]active-session-modules` | mgmt_settings |
| `logging userinfo\|count\|buginf\|esm config`・`[no] logging on`・`queue-limit`・`history size`・`history <重要度>`・`message-counter`・`reload …`・`source-interface <IF> vrf <VRF>`、`ntp logging\|passive\|panic update\|max-associations\|maxdistance\|orphan\|broadcastdelay` | mgmt_settings |
| `logging host <アドレス> [vrf] transport udp\|tcp [port <番号>]` | syslog_servers の transport・port |
| `ntp server\|peer [vrf] <アドレスか名前> [version] [key] [source] [prefer] [minpoll] [maxpoll] [burst] [iburst]` | ntp_servers の peer・version・minpoll・maxpoll・burst・iburst |
| `archive` の下の `log config` → `logging enable`・`logging size`・`notify syslog [contenttype …]`・`hidekeys`、`write-memory` | mgmt_settings |
| `crypto pki trustpoint <名前>` の下（`enrollment url\|terminal\|selfsigned [pem]`・`subject-name`・`serial-number [none]`・`ip-address`・`revocation-check`・`rsakeypair`・`source interface`・`vrf`・`auto-enroll`・`hash`・`usage`） | pki_trustpoints |
| `line con 0`・`line aux 0`・`line vty` の下の、`session-timeout`・`absolute-timeout`・`privilege level`・`transport output\|preferred`（コンソールと補助ポートは `transport input` も）・`escape-character`・`length`・`width`・`history size`・`[no] exec`・`exec-banner`・`motd-banner`・`timeout login response`・`access-class … out`・`ipv6 access-class`・`rotary`・`session-limit`・`autocommand`・`lockable`・`terminal-type`・`international`・`ip netmask-format`・`speed`・`stopbits`・`databits`・`parity`・`flowcontrol`。補助ポートの `exec-timeout`・`login [local]`・`password`・`access-class … in` | terminal_lines（線ごとに 1 行）。遠隔ログインの線の `access-class <ACL> in vrf-also` は、ACL を remote_access に、`vrf-also` を terminal_lines に入れます |

### 読み方の決まり

- 機器に 1 つの値は、mgmt_settings（管理）と system_settings（機器の動き）の 1 行に入れます。`no service pad` のように機器の既定を止める行は「無効」として読み、`no` の形で書き戻します
- SNMP のユーザのビュー・グループの制限は、取り込みの後でグループの行から写します（`derive` の `mg2.snmp.user.group`）
- メニューと EEM の手順は、1 行を 1 行のまま、順番を振って持ちます（メーカーの外に同じものが無く、置き換えもできないため）
- kron の打つコマンドと EEM の行には、「書き方のメーカー」cisco_ios を入れます（2026-12-03。別紙 B 12.4.2）。生成は cisco_ios の行だけを書き、ほかのメーカーの行は理由を付けて止めます（Cisco への置き換えはまだ作っていません）。NEC IX・NEC QX へは、時刻で動く EEM と kron を、それぞれのパックが置き換えて書きます
- 線の残りの規則は `mg2.line` に書き、`line con 0`・`line vty`（`10_system.yaml`）が `children_from` で借ります。devices・remote_access が持つ行はそちらが先に読みます

### 「無視」にする行

- `crypto pki trustpoint TP-self-signed-<数>` とその下（HTTPS のサーバが自分で作る自己署名の証明書の置き場所。Catalyst 9300 の Security Configuration Guide「Configuring Secure Socket Layer HTTP」）
- `crypto pki certificate chain <名前>`（`crypto ca …` も）とその下（登録した証明書の中身。機器ごとに取り直すもので、別の機器へ写しても使えません）
- `ntp clock-period <数>`（NTP が測った値を機器が書きます。Basic System Management Command Reference に「このコマンドを使わない」）

### 生成

- 節 `mgmt_rest`（`render.yaml`）に、ログインの守り・SSH・Web の管理・SNMP の全体・ログ・NTP・ファイル・時刻・機器の動き・CPU・名前・別名・権限の段・メニュー・kron（コマンドの並びを予定より前に）・EEM・SSH の公開鍵・証明書の置き場所を書きます。SNMP のビュー・グループ・ユーザ・通知先は `services.j2`、ユーザの残りは `system.j2`、設定の変更の記録は `mgmt.j2` の `archive` の下、線の残りは `lines.j2` から `line_more.j2` を読みます
- SNMP のグループは 1 回だけ書きます。`adapt.yaml` で、グループの行が無いユーザにはグループの行を作り、ユーザの値がグループと違えば止めます
- 証明書そのものは書きません（`crypto pki authenticate`・`enroll` は機器で打つ操作です）
- 組で書く値（ログインを止める 3 つ、Web の管理の 3 つ、スケジューラの 2 つ、CPU の下がったときの 2 つ、RSA 鍵の名前と長さ など）が欠けていれば、理由を付けて止めます。「無効」に意味の無い列の「無効」も止めます（セルを空にしてと案内します）

### 読まない行（「読めなかった」として画面に出ます）

| 行 | 理由 |
|---|---|
| `logging discriminator …`、`logging buffered discriminator …`、`logging host … discriminator …` | ログのフィルタの式で、メーカーの外に持てません |
| `no logging rate-limit` | ログの上限の列に「上限なし」がありません |
| `enable algorithm-type <方式> secret <値>`、`login on-failure\|on-success log every <n>`（線の `exec prompt timestamp` は 2026-12-11 から読みます） | 公開資料に構文の行がありません |
| `enable secret level <n> …` | 段ごとの特権パスワード。特権パスワードの列は 1 つです |
| `ntp server ip\|ipv6 <名前>` | 名前を引くアドレスの種類の列がありません |
| `ip ssh pubkey-chain` の下の `key-string` とその下 | 鍵そのもの。機器は指紋（`key-hash`）にして保存するので、running-config には出ません |
| `snmp-server engineID remote …`、`snmp-server user … remote …` | 相手のエンジンとそのユーザ。入れる列がありません |
| `privilege … reset …` | 既定に戻す操作で、設定ではありません |
| `ip host` のポート・ビュー・ほかの種類のレコードの形 | 入れる列がありません |

### 別メーカー

- NEC IX: SNMPv3（ビュー・版 3 のグループ・ユーザ・版 3 の通知先）と SNMP のパケットの大きさを書きます（NEC IX のパックの README）。エンジン ID は外して知らせます。ほかの列と表は、値があれば「使われなかった値」（G-602）
- NEC QX: 書き方を確かめていません。値があれば G-602

### 確かめていないこと

- 新しい行が running-config に出る順（資料に並びの例が無いものは、近い行の後ろに書いています）
- `login on-failure log`・`login on-success log` の構文の行（Security Command Reference の関連コマンドの表と、Catalyst 9300 の設定例で語だけを見ました）
- `ip ssh server algorithm` などの語の一覧は機種と版で違います。表には機器の語のまま入れ、生成でも確かめずに書きます
## 経路の残り・2 回目（別紙 A 3.36。仕様書 14.34.4。2026-12-02。M32）

出典は開発用の控え（公開していません）の「経路の残りの構文（M32）」。Cisco の公開のコマンドリファレンス（PDF）をテキストにして、構文の行（Syntax）と既定（Command Default）を読みました: IP Routing: BGP・OSPF・EIGRP・Protocol-Independent、Multiprotocol Label Switching、IP SLAs、IP Application Services、First Hop Redundancy Protocols、IP Addressing Services、IPv6、Quality of Service Solutions の各 Command Reference と、Catalyst のコマンドリファレンス（IOS XE 17.12）の IP マルチキャストの章。**実機の出力では確かめていません。** 見本は `tests/import/routing_rest2/`・`tests/import/routing_rest2_named/`、`tests/render/routing_rest2/`・`routing_rest2_named/`・`routing_rest2_failed/` です。マルチキャストと MPLS の残りは、cmdref の「マルチキャストと MPLS の残り（M32）」（IP Multicast のコマンドリファレンスが取れないため、Catalyst 9500 のコマンドリファレンスと IP Multicast の PIM・IGMP の設定ガイド〈IOS XE 16〉）で確かめました。見本は `tests/import/mcast_mpls/`、`tests/render/mcast_mpls/`・`mcast_mpls_failed/` です。

### 読める行と入る表

| 分野 | 読める行 | 入る表・列 |
|---|---|---|
| BGP 全体 | `no bgp default ipv4-unicast`、`bgp scan-time <秒>`、`bgp bestpath as-path ignore` | bgp_processes の default_ipv4_unicast・scan_time・bestpath_as_path_ignore |
| BGP のネイバー | `neighbor … activate`・`no neighbor … activate`、`send-label`、`capability orf prefix-list send\|receive\|both`、`unsuppress-map <名前>`、`transport path-mtu-discovery [disable]`、`soo <値>` | bgp_neighbors の ipv4_unicast・send_label・orf_prefix_list・unsuppress_map・path_mtu_discovery・soo |
| BGP の経路 | `network <クラスの境目のネットワーク> backdoor`、`maximum-paths eibgp <数>`（VRF） | bgp_networks の backdoor、bgp_processes の max_paths_eibgp |
| VPN の経路 | `address-family vpnv4\|vpnv6 [unicast]` の下の `neighbor … activate`・`send-community [standard\|extended\|both]`・`next-hop-self`・`route-reflector-client`・`route-map <名前> in\|out` | bgp_vpn_neighbors |
| OSPF のプロセス | `timers lsa arrival`、`timers pacing flood\|lsa-group\|retransmission`、`nsf ietf restart-interval <秒>`、`nsf cisco helper disable`、`ttl-security all-interfaces [hops <数>]`、`prefix-suppression`、`mpls ldp sync`、`mpls ldp autoconfig` | ospf_processes |
| OSPF の IF | `ip ospf demand-circuit`、`ip ospf flood-reduction`、`ip ospf ttl-security [hops <数> \| disable]` | ospf_interfaces |
| EIGRP | `offset-list <ACL\|0> in\|out <数> [<IF>]`、`neighbor <アドレス> <IF>`、`distribute-list gateway <プレフィックスリスト> in`、`distribute-list <ACL> out connected\|static\|rip`、`metric weights 0 <K1〜K5 [K6]>`、`metric maximum-hops`、`metric rib-scale`（名前付き）、`eigrp log-neighbor-warnings [<秒>]`、`eigrp event-log-size`、`nsf`、`summary-metric <アドレス> <マスク> {<5 つ> [distance <数>] \| distance <数>}`（名前付きの `topology base`） | eigrp_offsets、eigrp_interfaces の neighbors、eigrp_processes、eigrp_redistribute の filter_out_acl、eigrp_summary_metrics |
| 回線監視 | `track … list threshold percentage\|weight` と下の `object <番号> [not] [weight <数>]`・`threshold percentage\|weight [up <数>] [down <数>]`、`ip sla` の下の `tcp-connect`・`udp-echo <アドレス> <ポート> [source-ip …] [control enable\|disable]`、`udp-jitter … [num-packets <数>] [interval <ミリ秒>]`、`http get <URL> [name-server …]`、`dns <名前> name-server <アドレス>` | tracks |
| HSRP | `standby use-bia`、`standby delay minimum <秒> [reload <秒>]`（IF ごと）、`standby <番号> follow <名前>`、`standby <番号> track <番号> shutdown` | interfaces の hsrp_use_bia・hsrp_delay_minimum・hsrp_delay_reload、fhrp の follow・track_shutdown |
| BFD | `bfd slow-timers <ミリ秒>`、`bfd map ipv4 <相手/長さ> [vrf <VRF>] <自分/長さ> <ひな形>` | routing_settings の bfd_slow_timers、bfd_maps |
| VRF | `export map <名前>`、`maximum routes <数> {<割合> \| warning-only}`（`ip vrf` の下、`address-family ipv4` の下） | vrfs |
| 経路制御の方針 | `match extcommunity <リスト>…`、`match local-preference <数>`、`match ip route-source <ACL>…`、`set vrf <VRF>`、`set ip next-hop peer-address`、`set metric <帯域> <遅延> <信頼性> <負荷> <MTU>`、`set ip precedence <値>`、`set ip tos <値>` | route_policies |
| リスト | `ip prefix-list <名前> description <文>`、`ip extcommunity-list <番号> \| standard <名前> \| expanded <名前> …` | prefix_lists の description（リストの最初の行）、extcommunity_lists |
| MPLS | `[no] mpls ip`・`mpls label protocol ldp\|tdp`・`mpls ldp router-id <IF> [force]`（全体）、`mpls ip`・`mpls label protocol ldp\|tdp\|both`・`mpls mtu <数>`（IF） | routing_settings、interfaces |
| MPLS の残り | `mpls ldp explicit-null`、`mpls ldp graceful-restart`、`mpls ldp session protection`、`mpls ldp igp sync holddown <ミリ秒>`、`mpls ldp holdtime <秒>`、`no mpls ip propagate-ttl [forwarded\|local]` | routing_settings の mpls_ldp_*・mpls_ttl_hide |
| マルチキャスト | `ip multicast-routing [vrf <VRF> \| distributed]`、IF の `ip pim sparse-mode\|sparse-dense-mode\|dense-mode`、`ip pim [vrf <VRF>] rp-address <アドレス> [<ACL>] [override]`、`ip pim ssm default \| range <ACL>`、`ip pim autorp listener`、`ip pim bsr-candidate <IF> [<マスク長> [<優先度>]]`、`ip pim rp-candidate <IF> [group-list <ACL>] [priority <数>]`、`ip pim send-rp-announce <IF> scope <TTL> [group-list <ACL>]`、`ip pim send-rp-discovery [<IF>] scope <TTL>` | routing_settings の multicast_routing・multicast_distributed・pim_*、vrfs の multicast_routing、interfaces の pim_mode、pim_rps |
| IGMP（IF） | `ip igmp version 1\|2\|3`、`ip igmp join-group <グループ>`、`ip igmp static-group {* \| <グループ>}`、`ip igmp access-group <ACL>` | interfaces の igmp_version・igmp_join_groups・igmp_static_groups・igmp_access_group |
| マルチキャストの経路・MSDP | `ip mroute <送信元> <マスク> {<アドレス> \| <IF>} [<優先度>]`、`ip msdp peer <アドレス> [connect-source <IF>] [remote-as <AS>]`、`ip msdp description\|mesh-group\|sa-filter in\|out … list <ACL>`、`ip msdp originator-id <IF>` | multicast_routes、msdp_peers、routing_settings の msdp_originator_if |
| そのほか | `ip sla responder`、`ip subnet-zero`（値を入れない） | routing_settings の sla_responder |

### 読み方の決まり

- **`no bgp default ipv4-unicast` の機器**: `neighbor … activate`（ピアグループの `activate` も）の無い全体の経路表のネイバーは、「IPv4 の経路を交換する」が無効になります。VRF のネイバーは変えません
- **VPN のネイバー**は、`activate` の行で行ができます（機器はその行を先に出します）。`activate` の無いネイバーの行は「読めなかった」
- **IP SLA の計測**は、今までの ping と同じく、それを見る `track <番号> ip sla <番号> reachability|state` と `ip sla schedule … life forever start-time now` がそろったものだけを回線監視の行にします。行の番号は track の番号で、書き戻しでは計測も同じ番号になります
- **まとめる監視の重み**は「監視の番号:重み」で持ちます。`weight` の無い `object` は機器の既定（10）で、並びに入れません
- **静的ネイバー**は、その IF が同じ VRF で EIGRP を動かしているとき（`network` が IF のアドレスを含むとき）だけ読みます
- **`distribute-list <ACL> out <元>`** は、同じ元の `redistribute` の行があるときだけ読みます
- **プレフィックスリストの説明**は、リストのいちばん若い順番の行に入ります

### 生成

- 「ネイバーは IPv4 の経路を自動で交換する」が無効の機器では、全体の経路表を 2 つに分けて書きます: セッションの行（`remote-as`・`description`・`password`・`ebgp-multihop`・`update-source`・`shutdown`・`timers`・`ttl-security`・`fall-over`・`local-as`・`transport`・`disable-connected-check`）を `router bgp` の下に、ほかの行（`activate` とフィルタ・`network`・`aggregate-address`・`redistribute`・`maximum-paths` など）を `address-family ipv4` の下に。「IPv4 の経路を交換する」が無効のネイバーは、`address-family ipv4` に何も書きません（その行の IPv4 のフィルタなどは G-602 に出ます）。VRF のネイバーには `activate` を書きます
- 既定の機器（列が空）の文面は、今までと同じです。「IPv4 の経路を交換する」が無効のネイバーがあるときだけ、`address-family ipv4` に `no neighbor … activate` を書きます
- BFD の map・`bfd slow-timers`・`ip multicast-routing`・MPLS の全体の行は `routing_pre.j2`、RP・SSM・`ip sla responder`・Auto-RP・BSR・`ip mroute`・MSDP は `routing.j2`、IF ごとの行は `routing_if.j2`
- RP の「受け持つグループ（範囲）」（NEC IX の書き方）は、Cisco では ACL で言うので、置き換え（adapt.yaml）が permit 1 行の標準 ACL `MC-RP-<RP のアドレスの . を - に>` を作って「受け持つグループ（ACL）」にし、知らせます（G-614。集合点の候補のグループは `MC-RP-CANDIDATE`）。ACL と範囲の両方がある行は、理由を付けて止まります
- 組で書く値・一緒に書けない値・書ける行が決まっている値は、理由を付けて止まります（見本 `tests/render/routing_rest2_failed/`）

### 読まない行（「読めなかった」として画面に出ます）

- 資料で構文を確かめられなかったもの: `bgp bestpath as-path multipath-relax`、マスクを付けた `network … mask … backdoor`、`ispf`、OSPFv2 の `graceful-restart`、ルートマップの `description`・`set global`・`set ip df`・`set ip dscp`・`set as-path prepend last-as`・符号の付いた `set metric`、`match ip next-hop prefix-list`・`match ip route-source prefix-list`、`ip pim dr-priority`（設定ガイドには IPv6 の形しかありません）、`summary-metric <アドレス/長さ> …`
- 列にしていないもの: `ip sla reaction-configuration`・`ip sla enable reaction-alerts`、track の無い `ip sla`（計測だけ）、`standby redirect`、EIGRP の `default-information`・`traffic-share min`・`dampening-change`・`neighbor … remote`、ピアグループに書いた上の BGP の行、`send-label explicit-null`、`maximum routes … reinstall`、`bfd map ipv6`、`mpls ldp router-id vrf`、`ip pim … bidir`、VRF の形の BSR・Auto-RP・SSM と `ip multicast-routing vrf … distributed`、Auto-RP・候補 RP の `interval`、送信元を付けた `ip igmp join-group`・`static-group`、名前で書いた MSDP の相手と `ip msdp` のそのほか（`default-peer`・`redistribute`・`sa-filter … route-map` など）、`ip pim passive`・`bsr-border`、LDP の相手ごとの設定（`mpls ldp neighbor …`）・引数のある `explicit-null`・`session protection`・`discovery`・`label`・TE、`ip extcommunity-list` の中に入って書く形、`set dampening`・`set automatic-tag`・`set level`

### 確かめていないこと

- `no bgp default ipv4-unicast` の機器の running-config が、セッションの行と `address-family ipv4` の行をどう分けて出すか（取り込みは、どちらに書かれていても読みます。書き出しの分け方は、コマンドリファレンスの各コマンドの Command Modes によります）
- VRF のアドレスファミリのネイバーに `activate` が要るかどうか（「自動で交換する」が無効の機器では書きます）
- `address-family vpnv4` で `send-community extended` を機器が自分で足すか（表に無ければ書きません）
- `bfd map` のアドレスの形（例の `<アドレス>/<長さ>` で読み書きします）、`threshold weight` の up・down の並び（up を先に書きます）
- `ip pim sparse-mode` は Catalyst 9500 のコマンドリファレンスに項があります。`sparse-dense-mode`・`dense-mode`・IGMP の行・`ip mroute`・MSDP は、設定ガイドの手順と例の形です（コマンドリファレンスの項は開けていません）
- `ip mroute` の相手をアドレスで書く形は、設定ガイドの例にある形です（構文の行は IF の形だけ）。`ip pim rp-candidate … priority` も例の形です

### マルチキャストの 2 回目（RP の決め方と運用の行。2026-12-03）

出典は開発用の控え（公開していません）の「マルチキャストの残り（2 回目。M32）」。**Cisco IOS IP Multicast Command Reference**（cisco.com では取れず、Internet Archive に残る cisco.com の同じ PDF〈2021-12 の写し〉をテキストにして、構文の行と既定を読みました）と、IP Multicast: PIM Configuration Guide（IOS XE 16）の「Configuring Sparse Mode with Anycast RP」。見本は `tests/import/mcast2/`・`tests/render/mcast2/`。**実機の出力では確かめていません。**

| 分野 | 読める行 | 入る表 |
|---|---|---|
| PIM の全体 | `ip pim spt-threshold {<kbps> \| infinity} [group-list <ACL>]`、`ip pim register-source <IF>`、`ip pim register-rate-limit <数>`、`ip pim accept-register list <ACL>`、`ip pim accept-rp {<RP> \| auto-rp} [<ACL>]` | routing_settings の pim_spt_threshold・pim_spt_group_acl・pim_register_source_if・pim_register_rate_limit・pim_accept_register_acl・pim_accept_rps（「RP:ACL」で並べる） |
| IGMP の全体 | `ip igmp limit <数>` | routing_settings の igmp_limit |
| PIM（IF） | `ip pim dr-priority <数>`、`ip pim query-interval <秒>`、`ip pim neighbor-filter <ACL>`、`ip pim bsr-border`、`ip pim passive`、`ip multicast boundary <ACL> [filter-autorp \| in \| out]` | interfaces の pim_dr_priority・pim_query_interval・pim_neighbor_filter・pim_bsr_border・pim_passive・multicast_boundary・multicast_boundary_option |
| IGMP（IF） | `ip igmp query-interval <秒>`、`ip igmp query-max-response-time <秒>`、`ip igmp limit <数> [except <ACL>]` | interfaces の igmp_query_interval・igmp_query_max_response_time・igmp_limit・igmp_limit_except_acl |

- **Anycast-RP**: IOS XE の IPv4 の Anycast-RP は、同じアドレスをループバックに置き、`ip pim rp-address`・`ip msdp peer … connect-source`・`ip msdp originator-id` でつなぐ形です。どれも前から読める行なので、そのまま往復します。`ip pim anycast-rp`（RFC 4610 の PIM の形）は、Cisco の資料では IPv6（`ipv6 pim anycast-rp`）と NX-OS にだけあり、読みません
- **`register-rate-limit` の数**は、機器の OS の単位のまま持ちます（IOS XE と IOS 15.0(1)M 以降は 1 秒あたりのビット数、それより前はパケット数）
- **ACL の名前を持つマルチキャストの列**（RP・候補 RP・Auto-RP のグループ、IGMP の加われるグループ、MSDP の知らせのフィルタ、今回の列）は、ACL の表への参照です。使っている ACL を V-210 が「どこからも使われていない」と言わなくなりました
- **NEC IX から**: 範囲で書いた RP のグループは上の「生成」のとおり ACL にします。「新しい版の IGMP の端末にすぐ版を知らせる」（NEC IX の `notify`）は Cisco に無いので外して知らせます（G-614）
- **読まない行**: `ip pim anycast-rp`、`ip pim allow-rp`・`ip pim rp-announce-filter`（列にしていない）、`ip multicast boundary block source`、`ip pim query-interval <数> msec`、`ip pim accept-register route-map`、VRF の形（`ip pim vrf … spt-threshold` など）

## PPP・Dialer の残り（M32。別紙 A 3.37。仕様書 14.34.5）

構文は Cisco の公開のコマンドリファレンス（Dial Technologies・Security・Broadband Access Aggregation and DSL）で確かめました。出典は開発用の控え（公開していません）の「PPP・Dialer の残り（M32）」。規則は `import/20_interfaces.yaml`（IF の下。ID が `ppp2.` で始まるもの）・`import/50_services.yaml`（`bba-group pppoe` の下）・`import/79_ppp_rest.yaml`、テンプレートは `templates/ppp_if.j2`（IF の下。`interfaces.j2` が読み込む）・`templates/ppp_global.j2`（機器全体の行。`l2tp.j2` が読み込む）。

### 読める行と入る表

- **PPP の細かい設定（ppp_options。IF ごとに 1 行）**: Dialer・Virtual-Template・シリアル・Multilink などの IF の下の次の行
  - 認証: `ppp authentication <方式…> [callin|optional|<方式リスト>|default]` のうち、PPPoE・L2TP の表で読めない形（`pap chap` の順、`ms-chap`・`eap`、方式リスト、`optional` など。方式の語は chap・pap・ms-chap・eap）、`ppp chap refuse [callin]`、`ppp pap refuse`
  - IPCP: `ppp ipcp dns|wins request [accept]|accept|reject`、`ppp ipcp mask request|reject`、`ppp ipcp route default`（コマンドの項の書き方 `ppp ipcp default route` も読み、`route default` で書きます）、`ppp ipcp address accept|required|unique`
  - LCP と時間: `ppp mtu adaptive [proxy]`、`ppp lcp delay <秒> [<ミリ秒>] [random <秒>] [discard]`、`[no] ppp lcp fast-start`、`ppp lcp predictive`、`ppp timeout authentication|idle|ncp|retry <秒>`、`ppp timeout aaa [inbound]`、`ppp max-bad-auth|max-configure|max-failure|max-terminate <数>`
  - Multilink PPP: `ppp multilink`、`ppp multilink group <番号>`、`ppp multilink links minimum|maximum <数>`、`ppp multilink fragment delay <ミリ秒>`、`ppp multilink interleave`、`ppp multilink endpoint hostname|none|ip <アドレス>|mac <IF>|phone <番号>|string <文字>`、`ppp multilink mrru local|remote <バイト>`、`ppp timeout multilink link add|remove <秒>`
  - Dialer: `dialer persistent`・`dialer persistent delay <秒>`・`dialer persistent delay initial <秒>`・`dialer persistent max-attempts <数>`、`dialer string <番号> [class <クラス>]`、`dialer in-band`、`dialer watch-group <番号>`
  - `encapsulation ppp`: プール（`dialer pool`）の無い IF（シリアル・Multilink など）のものは「PPP でつなぐ」。プールのある Dialer は、今までどおり PPPoE の行
- **回線の見張り（dialer_watch_groups。番号ごとに 1 行）**: `dialer watch-list <番号> ip <アドレス> <マスク> [vrf <VRF>]`（見張る経路）、`dialer watch-list <番号> delay route-check initial <秒>`、`dialer watch-list <番号> delay connect|disconnect <秒>`
- **PPPoE の受け口（pppoe_servers。グループごとに 1 行）**: 名前のある `bba-group pppoe <名前>` と、その下の `virtual-template <番号>`・`ac name <名前>`・`sessions max limit <数> [threshold <数>]`・`sessions per-mac limit <数>`・`sessions per-vlan limit <数> inner <数>`、ポートの `pppoe enable group <名前>`、Virtual-Template の `peer default ip address pool <プール>`・`ppp authentication chap|pap|chap pap|ms-chap-v2`・`ppp ipcp dns <アドレス> [<アドレス>]`、`ip local pool <プール> <先頭> <末尾>`。L2TP の LAC がある機器では、今までどおり L2TP の行の「PPPoE を受ける IF」に入ります
- **前から読める行**（M4・M31。変えていません）: `pppoe-client dial-pool-number <番号> [dial-on-demand] [restart <秒>] [service-name <名前>] [mac-override]`、`pppoe enable group global`、`dialer pool`、`dialer-group`、`dialer-list <番号> protocol ip permit|list <ACL>`、`dialer idle-timeout <秒>`、`ppp authentication chap|pap|chap pap callin`、`ppp chap hostname`、`ppp chap password [0|7]`、`ppp pap sent-username … password [0|7]`、`ip mtu`、`ip tcp adjust-mss`

### 読み方・書き方の決まり

- **`ppp authentication` は IF に 1 行**: PPPoE（`chap`・`pap`・`chap pap` と `callin`）・L2TP・PPPoE の受け口の表で持てる形は、その表の「認証方式」に入ります。それ以外の形だけが、PPP の細かい設定の「相手に求める認証（順）」に入ります。両方に値がある IF は、生成が止まります（G-601）。PPPoE の行の認証方式が空で、PPP の細かい設定の方式に chap と pap の片方だけがあるときは、その方式の接続 ID・パスワードの行だけを書きます
- **後ろの語は 1 つ**: コマンドリファレンスの構文のとおり、方式の後ろの語（`callin`・`optional`・方式リストの名前）は 1 つだけ読み書きします。`one-time`・`if-needed` は読みません
- **`dialer persistent` は 3 つの形のどれか 1 つ**（構文のとおり）。表に 2 つ以上あれば止まります（V-386・G-601）
- **回線の見張りの VRF は番号に 1 つ**: 前の行と VRF が違う `dialer watch-list … vrf …` の行は「読めなかった」です（黙って VRF を変えません）
- **PPPoE の受け口のプールの名前**: 表はアドレスの先頭と末尾で持ち、プールの名前は持ちません。生成では `pppoe-<グループの名前>` と書きます（L2TP の `l2tp-<名前>` と同じ決まり）
- PPP の細かい設定・PPPoE の受け口が指す IF がインタフェースの表に無いと、生成が止まります（行が黙って消えないように）

### 読まない行（「読めなかった」として画面に出ます）

- **携帯の回線（LTE）の古い形**（IOS 15 の `interface Cellular…` の `encapsulation slip`・`async mode interactive`、`chat-script`、`line` の `script dialer`・`modem InOut`）: 読みません。`encapsulation slip` の使い方を公開の資料で確かめられず、接続先（APN）が EXEC のコマンド（`cellular … lte profile create`）でモデムに書かれて設定に出ないので、コンフィグだけからは同じ回線を作り直せません。IOS XE の `controller Cellular` と設定のモードの `profile id …` は読みます（下の「携帯の回線（LTE）・古い NetFlow・DHCP のクラス（M32）」）
- **`bba-group pppoe global`**（グループを指さないポートの既定のプロファイル）: PPPoE のクライアントのポートも `pppoe enable group global` と書くので、受け口のポートと見分けられません（M4 から同じ）
- **PPPoE でない Dialer のプロファイル**（`dialer pool` があり、同じ番号の `pppoe-client` が無い Dialer）の `encapsulation ppp`・`dialer pool`・`dialer-group`・`ppp chap hostname` など、その Dialer が指す `dialer-list`: PPPoE の行にできないので、今までどおり「読めなかった」です
- 列にしていないもの: `dialer idle-timeout <秒> inbound|either`（向き）、`dialer-list … protocol ip deny`・`protocol ipv6` の permit 以外、`dialer watch-list … ipv6 …`、`dialer string` の `:` 付き（ISDN のサブアドレス）、`dialer in-band no-parity|odd-parity`、`ppp authentication … one-time|if-needed`、`ppp ipcp accept-address`・`ppp ipcp mask <マスク>`・`ppp ipcp dns <アドレス> … accept`、`ppp timeout retry <秒> <ミリ秒>`、`ppp timeout multilink lost-fragment`、`ppp multilink bap`・`load-threshold`・`links minimum … mandatory`・`fragment delay <ミリ秒> <マイクロ秒>`・`mrru <バイト>`（`local`・`remote` なし）、`ppp chap wait`、`tag ppp-max-payload`、`sessions per-vc limit`（ATM）、`pppoe-client` の語がコマンドリファレンスと違う順のもの
- 資料で構文を確かめられなかったもの: `ppp authentication ms-chap-v2` にほかの方式や `callin` を並べた形（`ms-chap-v2` は別のコマンドの項で、単独の形だけ）、`sessions per-vlan limit <数>`（`inner` なし。構文の行は `inner` 付きだけ）、`ppp chap password 6 …`・`ppp pap sent-username … password 6 …`（暗号化の形 6）、`ppp lcp echo …`
- プールも受け口も無い IF の `ppp authentication chap`（`callin` なし。Virtual-Template・シリアルに単独で書いたもの）: L2TP・PPPoE の受け口の Virtual-Template のものだけ読みます

### 確かめていないこと

- `ppp ipcp route default` は、Dial Technologies Command Reference の設定例（`dialer pppoe-client-vlan-cos` の項）の書き方です。コマンドの項の見出しと構文は `ppp ipcp default route` です。両方読み、例の形で書きます
- `ppp authentication` の方式の後ろに語を 2 つ以上並べる書き方（`chap callin <方式リスト>` など）が実機で通るか（構文の行は 1 つ）
- `dialer persistent` の 3 つの形を 1 つの IF に重ねて書けるか（構文の行は 1 つ）
- 足した行が running-config に出る順（取り込みは順を問わず読みます）

### 802.1X の新しい形・機器追跡・IPv6 の守り（M32）

- 読む行と入れる所は仕様書 14.34.5・別紙 A 3.37。規則は `import/75_dot1x_new.yaml` と `import/20_interfaces.yaml` の「M32 dx2」、テンプレートは `templates/dot1x_new.j2`・`dot1x_new_if.j2`
- 値を入れない規則（入れ物）: `dx2.policy`・`dx2.policy.event`・`dx2.policy.class`・`dx2.vlancfg`
- **新しい形か古い形か**: ポートに「認証の進め方のポリシー」（`service-policy type control subscriber`）があれば `access-session …`、無ければ `authentication …` で書く。ポリシーの無いポートの `access-session …` の行は「読めなかった」（理由付き）。新しい形は認証の前も通すのが既定なので、`access-session closed` を「認証の前も通す」の「無効」として持つ
- 認証の進め方のきっかけは、表の並び（取り込みでは並べ替えたキーの順）で書く。きっかけどうしの順は動きを変えない
- 読まない行: 仕様書 14.34.5 の「読まない行」

### スイッチの残り（M32）

- 読む行と入れる表は別紙 A 3.37・仕様書 14.34.5。規則は `import/77_switch_rest.yaml`（`sw3.`）と `import/20_interfaces.yaml` の「M32 sw3」、テンプレートは `switch_rest.j2`・`if_switch_rest.j2`
- 値を入れない規則（入れ物の行）: `sw3.arp.acl`（`arp access-list`）・`sw3.macacl`（`mac access-list extended`）。値は下の行が入れる
- 読まない行と理由:
  - 古い Catalyst の QoS は、2026-12-03 から読みます（下の「古い Catalyst の QoS」）
  - `system mtu jumbo|routing`・`spanning-tree logging`・`switchport trunk native vlan tag`・IF の `ip dhcp snooping vlan … information option format-type circuit-id …`: 手元の公開資料で構文を確かめられない
  - `ip verify source port-security`: 古い形（今の資料は `mac-check`）
  - EnergyWise（`energywise …`）: 確かめていない（後継の機能で置き換えられている）
  - マクロ（`macro name … @`・`macro global …`・`macro auto …`・IF の `macro description`）: 本文は字下げの無い行が `@` まで続き、設定の行と見分けられない
  - `switchport host`: 機器がアクセス・PortFast などの行に展開して書く
  - `switchport trunk allowed vlan remove`: 機器は並びをまとめて表示する
  - ミラーの写す元の IF の範囲（`interface Gi1/0/5 - 6`）、ARP の ACL の応答の形で相手を書いたもの

### 携帯の回線（LTE）・古い NetFlow・DHCP のクラス（M32）

- 読む行と入れる所は仕様書 14.34.5・別紙 A 3.37。規則は `import/78_lte.yaml`、`import/20_interfaces.yaml` の「M32 lte」（`pulse-time`）、`import/50_services.yaml` の `sw3.dhcpclass.pool`。テンプレートは `cellular.j2`・`netflow_old.j2`・`dhcp_class.j2`・`dhcp_class_pool.j2`、`ppp_if.j2`・`ppp_global.j2` の M32 の行
- 値を入れない規則（入れ物）: `sw3.dhcpclass.relay`
- **携帯の回線の接続先**: 設定のモードの `profile id …`（Cellular Pluggable Interface Module Configuration Guide。IOS XE）だけを読みます。EXEC のコマンド `cellular … lte profile create` で作った接続先は設定に出ないので、表に入りません（機器で `show cellular … profile` を見て、表に書き足してください）。`authentication chap|pap|pap_chap` と利用者名・パスワードの付いた行は、書き方を資料で確かめられないので「読めなかった」です
- **PPPoE でない回線のつなぐきっかけ**: `dialer-group` の番号は表に持たず、生成で PPPoE の行の後ろに続けて振ります
- **古い NetFlow**: 送り先は 2 つまで。Flexible NetFlow（3.32）とは別の表です
- **DHCP のクラス**: プールの下の `class` は、書いた順に 10・20・30 … と番号を振って読みます（試す順）

## 古い Catalyst の QoS（M32。別紙 A 3.37。仕様書 14.34.5。2026-12-03）

古い Catalyst（IOS の 2960・3560・3750 系）の MLS QoS を、中立の列で読み書きします。コマンドリファレンスは取れなかったので、Catalyst 3750・2960 の Software Configuration Guide（12.2(55)SE）と、2960-X・3750-X／3560-X の Consolidated Platform Configuration Guide の「Configuring QoS」の章で構文を確かめました（開発用の控え（公開していません）の「古い Catalyst の QoS」）。

### 読める行と入る表

| 行 | 入る所 |
|---|---|
| `[no] mls qos`、`[no] mls qos rewrite ip dscp` | L2 の全体設定（スイッチの QoS を使う・受けた DSCP を書き換える） |
| `mls qos map cos-dscp|ip-prec-dscp <8 つ>`、`mls qos map dscp-cos|policed-dscp <値…> to <値>`、`mls qos map dscp-mutation <名前> <値…> to <値>`、`mls qos srr-queue input|output cos-map|dscp-map queue <番号> [threshold <段>] <値…>` | スイッチの QoS の対応表（値 1 つに 1 行） |
| `mls qos srr-queue input bandwidth|buffers|threshold|priority-queue …`、`mls qos queue-set output <組> buffers|threshold …` | スイッチの QoS の待ち行列 |
| IF の `mls qos trust [cos|dscp|ip-precedence]`・`mls qos trust device cisco-phone`・`mls qos cos <CoS>|override`・`mls qos vlan-based`・`mls qos dscp-mutation <名前>`・`queue-set`・`srr-queue bandwidth share|shape|limit`・`priority-queue out` | スイッチの QoS（ポート） |
| `mls qos aggregate-policer …`、`auto qos srnd4`、`auto qos global compact` | 機種固有の設定（書かれたまま） |

### 読み方・書き方の決まり

- 規則は `import/13q_cat_qos.yaml`（機器全体）と `import/20_interfaces.yaml` の「M32 catqos」（IF）。テンプレートは `templates/switch_qos.j2`（節 `switch_qos`）と `templates/if_switch_qos.j2`
- 対応表は、機器と同じに、同じ行き先（と段）の値を小さい順に 8 つずつ 1 行で書きます。`mls qos trust` だけの行は dscp として読み、`mls qos trust dscp` と書き戻します
- 待ち行列の番号は 1 から数えます（Cisco の番号のまま）
- 自動 QoS（IF の `auto qos …`）が作った行は表示に出るので、上の列で読み、書き戻します。`auto qos global compact` のときは作った行が表示に出ないので、IF の `auto qos …` だけが残ります
- 止まるもの（G-601。理由を付けて止まります）: 8 つの表がそろっていない、待ち行列の番号が機器に無い、組で書く値の片方だけ、受信の優先の待ち行列が 2 つ、ポートの IF がインタフェースの表に無い、名前の無い付け替えの表を指す

### 読まない行（「読めなかった」として画面に出ます）

- 確かめた資料に無い形: `mls qos trust device` の `cisco-phone` 以外、`mls qos cos` の範囲の外など

## 古い Catalyst の QoS の 2 回目・PoE の残り（M32。仕様書 14.34.5。別紙 B 12.4.5。2026-12-03）

| 行 | 入れる所 | 出典 |
|---|---|---|
| IF の `power inline consumption <mW>`（4000〜30000） | スイッチポートの「PoE の見込みの電力（mW）」 | Catalyst 2960-X の Consolidated Platform Configuration Guide 15.2(7)E「Budgeting Power to a Specific PoE Port」 |
| `power inline consumption default <mW>`（機器全体） | L2 の全体設定の「PoE の見込みの電力（既定。mW）」 | 同「Budgeting Power to All PoE ports」 |
| IF の `power inline police action errdisable\|log` | 「PoE の使いすぎを止める」と「PoE の使いすぎを記録だけする」（log のとき）。errdisable は語の無い形と同じなので、`power inline police` と書き戻します | Catalyst 9300 Command Reference「power inline police」 |

- **上限の元になる速さ**: 出力の上限（`srr-queue bandwidth limit`）か 0 でない待ち行列の上限（`shape`）のあるポートに、IF の名前の種類から決まる最大の速さ（Ethernet 10・FastEthernet 100・GigabitEthernet 1000・TwoGigabitEthernet 2500・FiveGigabitEthernet 5000・TenGigabitEthernet 10000・TwentyFiveGigE 25000・FortyGigabitEthernet 40000・HundredGigE 100000 Mbps）を「上限の元になる速さ（Mbps）」に入れます（`import/13r_catqos2.yaml`）。Cisco へは書かない列で、別メーカー（NEC QX）が % ・1/値を kbps にするときに使います
- **Cisco に書けない列**: スイッチの QoS（ポート）の「帯域の上限（待ち行列 1〜4。bps）」（NEC QX の `qos gts` から来る値）は、Cisco の上限が速さの比なので書きません（G-602）
- **PoE の再起動の間の給電**: `power inline port perpetual-poe-ha` は「再起動の間も給電を続ける（Perpetual PoE）」、`power inline port poe-ha` は「電源が戻ったらすぐ給電する（Fast PoE）」（Catalyst 9300 Interface and Hardware Components Configuration Guide 17.12「Configuring Perpetual PoE and Fast POE」。2026-12-03 に見出しを直しました）

## 同梱の基本ルール

`rules.yaml` に、Cisco の公開資料の「安全のための推奨設定」から作った行のルールがあります（別紙 C 4.7）。使うのは新規コンフィグのチェックだけで、指摘は N-903・N-904 として出ます。止めるときは `project.yaml` の `checks.disable` に ID か `B-*`、重さは `checks.severity` で変えます。

根拠はどれも Cisco の技術資料「Harden IOS Devices」（Document ID 13608。2024-09-12 更新。https://www.cisco.com/c/en/us/support/docs/ip/access-lists/13608-21.html 。2026-12-03 に読みました）で、右の列はその節の名前です。機器は既定の設定を表示しないので、既定が安全でないもの（ソースルーティングなど）は「`no …` の行があること」で確かめます。

| ID | 題名 | 重さ | 見る行 | 根拠（節） |
|---|---|---|---|---|
| B-101 | enable password を使っている（enable secret を使う） | エラー | `enable password …` があれば | Password Management（「The enable secret command must be used, rather than the older enable password command」） |
| B-102 | enable secret がない | 警告 | `enable secret …` が無ければ | Password Management |
| B-103 | ローカルユーザのパスワードを平文で持っている | エラー | `username … password 0 <値>` と、種類の数の無い `username … password <値>` | Password Management、Enhanced Password Security（`username <name> secret <password>`） |
| B-104 | ローカルユーザのパスワードを元に戻せる形（password 7）で持っている | 警告 | `username … password 7 …` | Password Management（「Avoid the use of Type 7 passwords」）、Enhanced Password Security |
| B-105 | 回線（con・vty・aux）のパスワードを平文で持っている | エラー | `line …` の下の `password 0 <値>`・`password <値>` | Password Management（回線の `password` の形は「must be eliminated」） |
| B-106 | service password-encryption がない | 情報 | `service password-encryption` が無ければ | Password Management（資料は、弱い暗号で、肩越しに見られるのを防ぐためのものとしています） |
| B-107 | vty で SSH だけを受ける設定がない | 警告 | `line vty …` の下に `transport input ssh`（使わない線は `none`）が無ければ | Encrypt Management Sessions、Control vty and tty Lines |
| B-108 | vty で Telnet だけを受けている | エラー | `line vty …` の下の `transport input telnet` | Encrypt Management Sessions、Control vty and tty Lines |
| B-109 | SSH の版 2 を指定していない | 情報 | `ip ssh version 2` が無ければ | Encrypt Management Sessions（SSHv1 は「insecure and not standardized」） |
| B-110 | 無操作で切断しない回線がある | 警告 | `line …` の下の `exec-timeout 0` / `exec-timeout 0 0` | EXEC Timeout |
| B-111 | HTTP のサーバが動いている | 警告 | `ip http server` | Disable Unused Services（Web で管理するなら `ip http secure-server`。Encrypt Management Sessions） |
| B-112 | TCP・UDP の小さなサービスが動いている | 警告 | `service tcp-small-servers`・`service udp-small-servers` | Disable Unused Services |
| B-113 | finger のサービスが動いている | 警告 | `ip finger`・`service finger` | Disable Unused Services |
| B-114 | 起動時にネットワークから設定を取りに行く | 警告 | `service config` | Disable Unused Services |
| B-115 | IP のソースルーティングを止めていない | 情報 | `no ip source-route` が無ければ | Disable IP Source Routing |
| B-116 | 受けた TCP の接続のキープアライブがない | 情報 | `service tcp-keepalives-in` が無ければ | Keepalives for TCP Sessions |
| B-117 | 機器内にログを溜めていない | 情報 | `logging buffered …` が無ければ | 管理プレーンのログの節（「The use of buffered logs is highly recommended」） |
| B-118 | ログの時刻に日時を付けていない | 情報 | `service timestamps log datetime …` が無ければ | 管理プレーンのログの節 |
| B-119 | SNMP のコミュニティに接続元のアクセスリストがない | 情報 | 末尾にリストの無い `snmp-server community <名前> [view <名前>] RO\|RW` | 管理プレーンの SNMP の節（「apply an ACL that further restricts SNMP access」） |
| B-120 | BOOTP のサーバを止めていない | 情報 | `no ip bootp server`・`ip dhcp bootp ignore` のどちらも無ければ | Disable Unused Services |
| B-121 | PAD のサービスを止めていない | 情報 | `no service pad` が無ければ | Disable Unused Services |
| B-122 | 回線のパスワードを元に戻せる形（password 7）で持っている | 警告 | `line …` の下の `password 7 …` | Password Management |

- 入れなかったもの: 機器の役目で変わるもの（IF ごとの `no ip redirects`・`no ip proxy-arp`・`no ip unreachables`・CDP・LLDP、DNS の名前解決、DHCP）は、誤った指摘が多くなるため入れていません。`no service password-recovery` は、元に戻す手段が無くなるため入れていません
