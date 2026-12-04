# NEC QX シリーズ パック（nec_qx）

NEC の QX シリーズ（L2/L3 スイッチ）のコンフィグ（`display current-configuration` の出力、保存した設定ファイル）を読み取り、VLAN・スイッチポート・LAG・スパニングツリー・VLAN の IF・管理系・L3（経路・OSPF・BGP・VRRP・VPN インスタンス・IPv6）・ACL・QoS を生成するための決まりです。

- 版: 0.2.0
- 取り込みも生成も、下の「対応一覧」の全部です
- **生成は、ソフトウェアが「Version 7」を名乗る世代の形**です（下の資料が「Version 7.x.x 以降のソフトウェアに対応」と書いています）。**取り込みは、それより前の世代（販売終了の機種。設定の頭が `version 5.…`）の書き方も読みます**（下の「Version 7 より前の世代」）。読めない行は「読めなかった」として画面に出ます
- **実機の出力では確かめていません**。構文はすべて下の公開資料で確かめたものです。保存した設定に出る語の順番や、どの行が省かれるかは、資料の出力例で見た範囲にとどまります（下の「確かめていないこと」にまとめています）

## 参照した資料

マニュアルはどれも NEC の公開のサポートページ（QX シリーズの製品マニュアル）にある PDF で、2026-11-21 に読みました（2026-12-01 に、下の「2026-12-01 に確かめ直したこと」の行を読み直しました）。

| 資料の名前 | 版 | 使ったところ |
|---|---|---|
| QX-S5600G Series Ethernet Switches Command References（GVT-070107-001-00。英語） | 1.27 | 全部の行の構文・既定値（L3 の機種。この README で「コマンドマニュアル」と書くときは、この資料） |
| QX-S5600G シリーズ Ethernet スイッチ オペレーションマニュアル | 1.27 | コマンドラインのエラーの文の表、バナーの入力の形、PVST の動き、パケットフィルタ、コマンドの省略 |
| QX-S4200G シリーズ Ethernet スイッチ コマンドマニュアル | 1.0 | L2 の機種で同じ行があること（設定ファイルの例、`stp port bpdu-protection`、ACL のポートの比べ方 `lt`・`gt`・`eq`・`neq`・`range`） |
| QX-S4200G シリーズ Ethernet スイッチ オペレーションマニュアル | 1.2 | トランクの VLAN 1 を外す `undo port trunk permit vlan 1` の例、バナーの入力の形 |
| QX-S5300G シリーズ Ethernet スイッチ コマンドマニュアル | 1.10 | 世代の確認（Version 7）、ACL のポートの比べ方、`ipv6 nd ra halt` の既定、`line` の項（「VTY の設定範囲は 0～63 です」、AUX は 0～9） |
| QX-S3400F/S4100G/S4500G シリーズ Ethernet スイッチ コマンドマニュアル | 1.13 | 世代の確認（Version 7）、`stp global enable`・`line vty` があること |
| QX-S3800 シリーズ Ethernet スイッチ コマンドマニュアル（販売終了製品のページ） | 1.7 | Version 7 より前の世代（Version 5.x）の書き方: `user-interface`、`local-user` の `password { cipher \| simple }`・`authorization-attribute level`、`super password [ level ]`、`stp enable`、`stp edged-port { enable \| disable }`、VRRP の時間が秒であること、`voice vlan`、`ntp-service … source-interface`、BGP に IPv4 ユニキャストのアドレスファミリの階層がなく、`default ipv4-unicast`・`peer … enable` が既定で有効なこと |
| QX-S5100G シリーズ Ethernet スイッチ コマンドマニュアル（PoE の機種があるシリーズ） | 1.8 | 「システム管理」の「4 章 PoE」: `poe enable`（既定 有効）、`poe max-power`（1000〜30000 ミリ W、既定 30000）、`poe priority { critical \| high \| low }`（既定 low）、`poe pd-policy priority`（既定 無効）、`poe-profile`・`poe pd-description` ほか（2026-12-03 に読みました。下の「PoE と RADIUS のユーザ名」） |
| QX-S5100G シリーズ Ethernet スイッチ オペレーションマニュアル | 1.7 | 「4 章 PoE」: PI の PoE の有効化（既定 有効）、最大電力（「PD が PI の最大電力より電力を必要とする場合、PI は PD に電力を供給しません」）、PI 電力管理（優先度と、critical の保証）、設定例（2026-12-03） |
| QX-S4200G シリーズ Ethernet スイッチ コマンドマニュアル の「11 章 PoE」 | 1.0 | 同じ構文と既定であること（最大電力は「1000 から 30000 の範囲で、100 刻み」）（2026-12-03） |
| QX-S5600G シリーズ インスタレーションマニュアル | 2.1 | 機種ごとのポートの構成が載っていること（中は読めていません。機種の定義には、まだ使っていません） |
| NEC の公式 Web の、QX シリーズの製品のページ | 2026-11-21 に見たもの | 機種の定義（`models.yaml`）のポートの数（GE が 24 または 48、10GE が 4） |

## 確かめた機種と版

実機では確かめていません。見本のコンフィグの `version 7.1.070, Release 1201` の行は、上のコマンドマニュアルの設定ファイルの例にある文字です。古い世代の見本の `version 5.1.1` も、QX-S3800 シリーズのコマンドマニュアルの例にある文字です。

## 別メーカーと組むとき・書き換えるときに効く、この機種の動き

チェックの指摘と直し方は、メーカーの名前を出さずに書いてあります。メーカーごとの話は、ここにまとめます（資料で確かめたことだけ）。

| 話 | この機種では | 関わるチェック |
|---|---|---|
| 「RA を送る」が空のとき | 何も書きません。**行がない IF は、RA を送りません**（コマンドマニュアルの `ipv6 nd ra halt` の既定「An interface is suppressed from sending RA messages.」。オペレーションマニュアルの例にも「デフォルトでインタフェースは RA メッセージを送信しません」とあります）。send は `undo ipv6 nd ra halt`、off は `ipv6 nd ra halt` と書きます。RA を送っていた別メーカーの機器から書き換えるときは、空のままにせず send と書いてください | V-269 |
| ACL を QoS の条件・ポリシールーティングの条件に使うとき | **ACL の行の permit・deny は区別されません**（コマンドマニュアルの `if-match`（traffic class view）「the permit/deny actions in ACL rules are ignored」、オペレーションマニュアルのポリシーベースルーティングの章）。deny の行に当たる通信も、条件に合ったものとして扱われます。deny の行で通信を条件から外している別メーカーの ACL は、同じ意味になりません（permit の行だけのリストに直してください。パックは直しません。この機種の機器で、条件に使う ACL に deny の行があれば、チェック V-292 が警告で知らせます。`models.yaml` の `traits.acl_condition_ignores_action`） | — |
| VRRP の版（IPv4） | 版は IF に 1 つで、`vrrp version 2\|3` と書きます（グループで違えばエラー）。「版 2 の相手とも話す」に当たる行は、このパックにありません | V-291・X-405 |
| ネイバーの「コミュニティを送る」 | 有効なら `peer <アドレス> advertise-community` を書きます。この行がないときにコミュニティを送るかどうかは、資料で確かめていません | X-362 |
| L2TP・L2 延伸（L2TPv3） | このパックは読み書きしません（スイッチのパックです） | V-241・X-371 |
| EIGRP | この機器にありません（QX-S5600G のオペレーションマニュアルの「5.ルーティングプロトコル」の章立てはスタティック・RIP・OSPF・BGP・ポリシーベースルーティング・RIPng・OSPFv3 などで、オペレーションマニュアルと上の 3 つのコマンドマニュアルに EIGRP の語がありません。2026-12-02 に読みました）。EIGRP の表に行があれば、機種が分かればエラー（G-607。全部の機種の `models.yaml` の `unsupported`）、分からなければ理由を付けて止まります。どちらも「OSPF かスタティックで設計し直してください」と案内します。パックは書き換えません（別の経路制御にするのは設計の判断です） | V-293 |
| ゾーンのファイアウォール・古い検査（Cisco の Zone-Based Policy Firewall と CBAC。別紙 A 3.33） | このパックは読み書きしません。QX-S5600G のコマンドマニュアル（1.27）に、ゾーンを作るコマンドも、通信の状態を見て戻りを通す検査のコマンドもありません（`zone` の語は時刻帯と PIM の範囲だけ。通信を絞るのは ACL を IF に当てるパケットフィルタ `packet-filter` です。2026-12-02 に文字で探しました）。8 つの表（fw_zones ほか）に行があれば、機種が分かればエラー（G-607。全部の機種の `models.yaml` の `unsupported`）、分からなければ理由を付けて止まります（G-601）。どちらも「パケットフィルタで設計し直すか、ファイアウォールをほかの機器に置いてください」と案内します。パックは置き換えません（状態を見ないフィルタへ置き換えると、戻りの通信を ACL に書き足すしかなく、通る通信が広がります）。NEC IX のデータから来た ACL の種類 stateful（動的フィルタ）も、理由を付けて止めます | V-340〜V-345 |

## 対応一覧

取り込みと生成の両方ができます（「取り込みだけ」と書いた行を除きます）。

| 分野 | 行 | 入る表と列 |
|---|---|---|
| 機器 | `sysname`、`version <版>[, Release <番号>]`（「OS 版」。取り込みだけ）、`clock timezone <名前> add\|minus <時[:分]>`、`dns domain`、`dns server <アドレス> [vpn-instance <名前>]`、`header login\|motd\|shell <区切り><文><区切り>`、`super password [role network-admin] hash\|simple <値>`、`snmp-agent sys-info location\|contact` | devices（バナーは、login = 「バナー」、motd = 「バナー（接続したとき）」、shell = 「バナー（ログインの後）」） |
| 機器のログ | `info-center timestamp boot\|date`、`info-center logbuffer`（`undo` も）、`info-center source default logbuffer level <重要度>`、`info-center source <モジュール> logbuffer level <重要度>` | devices の「ログの時刻の付け方」「機器内にログを溜める」「ログに残す重要度」、log_subsystems |
| コンソール | `line aux 0 [<終わり>]` の下の `idle-timeout <分> [<秒>]`。スタックは、メンバーごとに AUX の線があります（コマンドマニュアルの `line` の項: AUX は 0〜9）。0 番から始まらない範囲（`line aux 1` など）は、下の行が 0 番からの範囲と同じなら同じ設定として読み、違えば「読めなかった」に残します（規則 `con`・`con.more`。表は機器に 1 つの値なので、2 つの範囲の値を混ぜません） | devices の「コンソールの無操作切断」 |
| ユーザ | `local-user <名前> [class manage]` と、その下の `password hash\|simple <値>`、`service-type ssh\|telnet\|terminal …`・`service-type ftp`、`authorization-attribute user-role <ロール>` | users |
| 遠隔ログイン | `telnet server enable`、`ssh server enable`、`telnet\|ssh server acl <番号>`（番号が違えば「SSH だけ」「Telnet だけ」の列）、`line vty <始め> [<終わり>]` と、その下の `authentication-mode scheme\|password`、`protocol inbound all\|ssh\|telnet`、`idle-timeout <分> [<秒>]`、`set authentication password simple\|hash <値>` | remote_access |
| NTP | `ntp-service enable`、`ntp-service unicast-server <サーバ> [vpn-instance <名前>] [priority] [source <IF>] [authentication-keyid <番号>]`、`ntp-service source <IF>`、`ntp-service authentication enable`、`ntp-service authentication-keyid <番号> authentication-mode md5 cipher\|simple <鍵>`、`ntp-service reliable authentication-keyid <番号>` | ntp_servers（認証は「認証の鍵番号」「認証の鍵」） |
| syslog | `info-center loghost [vpn-instance <名前>] <転送先> [facility local0〜7]`、`info-center loghost source <IF>`、`info-center source default loghost level <重要度>` | syslog_servers |
| SNMP | `snmp-agent`、`snmp-agent community read\|write [simple\|cipher] <名前> [acl <番号>\|name <名前>]`、`snmp-agent sys-info version …`、`snmp-agent target-host trap address udp-domain <アドレス> params securityname <名前> [v1\|v2c\|v3 [authentication\|privacy]]`、`snmp-agent trap source <IF>`、`snmp-agent group v3 <グループ> [authentication\|privacy] [read-view …] [write-view …] [notify-view …] [acl …]`、`snmp-agent usm-user v3 <ユーザ> <グループ> [cipher\|simple authentication-mode md5\|sha <パスワード> [privacy-mode 3des\|aes128\|des56 <パスワード>]] [acl …]` | snmp_communities、snmp_hosts、snmp_users |
| VLAN | `vlan <番号>` と、その下の `name`・`description`。`vlan 10 to 20`・`vlan 2 4 10 to 20`（番号を並べた行。1 つずつの行になります。生成は 1 つずつ） | vlans |
| インタフェース | `interface <名前>` と、その下の `description`、`shutdown`、`speed 10\|100\|1000\|10000\|auto`、`duplex auto\|full\|half`、`ip address <アドレス> <マスク\|長さ> [sub]`、`ip address dhcp-alloc`、`ip binding vpn-instance <名前>`。IF の行は、下の「IF 名」にない名前（`Route-Aggregation<番号>` など）でも作ります | interfaces |
| スイッチポート | `port link-mode bridge\|route`、`port link-type access\|trunk\|hybrid`、`port access vlan <番号>`、`port trunk permit vlan <並び>\|all`、`undo port trunk permit vlan 1`、`port trunk pvid vlan <番号>`、`port hybrid vlan <並び> tagged\|untagged`、`undo port hybrid vlan 1`、`port hybrid pvid vlan <番号>`、`voice-vlan <番号> enable` | switchports |
| スパニングツリー（ポート） | `stp edged-port`、`stp port bpdu-protection enable\|disable`、`stp enable`（`undo` も）、`stp root-protection`、`stp loop-protection`、`stp cost <数>`、`stp port priority <数>` | switchports |
| ストーム制御 | `broadcast-suppression\|multicast-suppression\|unicast-suppression <%>`・`… pps <数>`・`… kbps <数>` | switchports（速さは `500pps`・`64kbps` の形） |
| ループ検出・DHCP スヌーピング | `loopback-detection global enable vlan <並び>\|all`、`loopback-detection global action shutdown`、`loopback-detection interval-time <秒>`、ポートの下の `loopback-detection enable vlan <並び>\|all`・`loopback-detection action block\|no-learning\|shutdown`、`dhcp snooping enable`、ポートの下の `dhcp snooping trust` | l2_settings、switchports |
| ポートセキュリティ | `port-security enable`、ポートの下の `port-security port-mode autolearn`・`port-security max-mac-count <数>`・`port-security intrusion-mode blockmac\|disableport` | l2_settings の「ポートセキュリティを使う」、switchports |
| LAG | `interface Bridge-Aggregation<番号>` と、その下の `link-aggregation mode dynamic`、ポートの下の `port link-aggregation group <番号> [force]`・`lacp period short`、`lacp system-priority <数>` | interfaces、switchports、lags、l2_settings |
| スパニングツリー（全体） | `stp global enable`（`undo` も）、`stp mode mstp\|pvst\|rstp\|stp`、`stp bpdu-protection`、`stp priority <数>`、`stp root primary\|secondary`、`stp timer hello\|forward-delay\|max-age <センチ秒>`、`stp vlan <並び> priority <数>`・`… timer …`・`… root primary\|secondary`・`… enable`（`undo` も） | l2_settings、stp_vlans |
| MSTP | `stp region-configuration` と、その下の `region-name`・`revision-level`・`instance <番号> vlan <並び>`・`active region-configuration`、`stp instance <番号> priority <数>`、`stp instance <番号> root primary\|secondary` | l2_settings の「MST リージョン名」「MST リビジョン」、stp_instances |
| スタック（IRF） | `irf member <番号> priority <数>`、`irf member <番号> description <文>` | stack_members |
| ポートミラー | `mirroring-group <番号> local`、`mirroring-group <番号> mirroring-port <IF> both\|inbound\|outbound`、`mirroring-group <番号> monitor-port <IF>`（IF の下に書く形も読みます。生成は機器全体の形） | mirror_sessions |
| VLAN の IF | `interface Vlan-interface<番号>`。番号を「VLAN 番号（VLAN の IF）」に入れます | interfaces |
| VPN インスタンス | `ip vpn-instance <名前>` と、その下の `route-distinguisher`・`description`・`vpn-target <並び> [import-extcommunity\|export-extcommunity\|both]`（向きの語がない行は both と同じ。コマンドマニュアルの `vpn-target`） | vrfs |
| スタティック経路 | `ip route-static [vpn-instance <名前>] <宛先> <マスク\|長さ> <ネクストホップ>\|<IF> [<ネクストホップ>] [permanent\|track <番号>] [preference <数>] [tag <数>] [description <文>]` | static_routes |
| 回線監視 | `nqa entry <名前> <タグ>` と、その下の `type icmp-echo`（`destination ip`・`frequency`・`probe timeout`・`source ip`・`source interface`・`next-hop ip`・`vpn-instance`・`reaction <番号> checked-element probe-fail threshold-type consecutive <回数> action-type trigger-only`）、`nqa schedule <名前> <タグ> start-time now lifetime forever`、`track <番号> nqa entry <名前> <タグ> reaction <番号>`、`track <番号> interface <IF> [delay negative <秒> positive <秒>]` | tracks |
| ACL | `acl basic\|advanced <番号>\|name <名前>`、`acl number <番号> [match-order config]`、その下の `description`・`rule <番号> permit\|deny …`（送信元・宛先・ポート・`established`・TCP のフラグ `ack 1` など・`icmp-type <種類> [<コード>]`・`dscp`・`precedence`・`tos <数>`・`time-range <名前>`・`fragment`・`logging`。並ぶ順は問いません）・`rule <番号> comment <文>`（その番号の行の「行の注記」に入れます）、IF の下の `packet-filter <番号>\|name <名前> inbound\|outbound` | acls、acl_entries、interfaces の「入力 ACL」「出力 ACL」 |
| 時間帯 | `time-range <名前> <時刻> to <時刻> <曜日…>`、`time-range <名前> [from <時刻> <日>] [to <時刻> <日>]` | time_ranges |
| プレフィックスリストなど | `ip prefix-list <名前> [index <番号>] permit\|deny <アドレス> <長さ> [greater-equal <数>] [less-equal <数>]`、`ipv6 prefix-list …`、`ip as-path <番号> permit\|deny <正規表現>`、`ip community-list <1〜99>\|basic <名前> permit\|deny <コミュニティ…>`、`ip community-list <100〜199>\|advanced <名前> permit\|deny <正規表現>`（番号の範囲で basic・advanced を決めます。コマンドマニュアルの `ip community-list`） | prefix_lists、ipv6_prefix_lists、as_path_lists、community_lists |
| 経路制御の方針 | `route-policy <名前> permit\|deny node <番号>` と、その下の `if-match ip address prefix-list <名前>`・`if-match ip address acl <番号>`（ACL は番号 2000〜3999 だけ。コマンドマニュアルの `if-match ip`）・`if-match ip next-hop prefix-list`・`if-match as-path`・`if-match community [name] <リスト> [whole-match]`・`if-match interface`・`if-match cost`・`if-match tag`、`apply local-preference`・`apply cost [+\|-]<数>`・`apply cost-type`・`apply as-path`・`apply community … [additive]`・`apply preferred-value`・`apply origin igp\|incomplete`・`apply tag`・`apply ip-address next-hop` | route_policies |
| ポリシールーティング | `policy-based-route <名前> permit\|deny node <番号>` と、その下の `if-match acl`・`apply next-hop <アドレス> [<アドレス>]`、IF の下の `ip policy-based-route <名前>`、`ip local policy-based-route <名前>` | route_policies、interfaces の「ポリシールーティング」、devices の「機器自身の通信のポリシールーティング」 |
| OSPF | `ospf [<番号>] [router-id <ID>] [vpn-instance <名前>]` と、その下の `bandwidth-reference`、`import-route direct\|static\|bgp\|rip [cost] [tag] [type] [route-policy <名前>]`、`default-route-advertise [always] [cost]`、`silent-interface <IF>\|all`、`area <エリア>`（その下の `network <アドレス> <ワイルドカード>`、`stub [no-summary]`、`nssa [no-summary]`、`abr-summary <アドレス> <マスク\|長さ> [advertise\|not-advertise]`）。IF の下の `ospf cost`・`ospf dr-priority`・`ospf timer hello\|dead`・`ospf network-type`・`ospf authentication-mode simple cipher\|plain <鍵>`・`… md5\|hmac-md5 <番号> cipher\|plain <鍵>` | ospf_processes、ospf_interfaces、ospf_areas、ospf_ranges、ospf_redistribute |
| BGP | `bgp <AS 番号>` と、その下の `router-id`・`timer keepalive <秒> hold <秒>`・`peer <アドレス> as-number\|description\|connect-interface\|ebgp-max-hop <数>\|password cipher\|simple <値>\|timer keepalive … hold …\|ignore`、`address-family ipv4 [unicast]`（`network <アドレス> <マスク\|長さ>`、`import-route direct\|static\|ospf [<番号>]\|rip [med] [route-policy]`、`peer <アドレス> enable\|next-hop-local\|default-route-advertise\|keep-all-routes\|advertise-community\|prefix-list <名前> import\|export\|route-policy <名前> import\|export`）、`address-family ipv6 [unicast]`（`network <プレフィックス> <長さ>`、`import-route direct\|static\|ospfv3`、`peer …`） | bgp_processes、bgp_neighbors、bgp_networks、bgp_redistribute、bgp_ipv6_neighbors |
| VRRP | IF の下の `vrrp version 2\|3`、`vrrp vrid <番号> virtual-ip <アドレス>`、`… priority <数>`、`… preempt-mode [delay <センチ秒>]`（`undo` も）、`… timer advertise <センチ秒>`、`… authentication-mode simple\|md5 cipher\|plain <鍵>`、`… track <番号> priority reduced <数>` | fhrp |
| IPv6 | IF の下の `ipv6 address <アドレス>/<長さ> [eui-64\|anycast]`・`ipv6 address <アドレス> link-local`・`ipv6 address auto [link-local]`・`ipv6 mtu`・`ipv6 nd ra halt`（`undo` も）・`ipv6 nd ra interval <最大> <最小>`・`ipv6 nd ra router-lifetime`・`ipv6 nd autoconfig managed-address-flag\|other-flag`・`ipv6 nd ra prefix <プレフィックス> <有効> <推奨> [no-autoconfig] [off-link]`・`packet-filter ipv6 <番号>\|name <名前> inbound\|outbound`、`ipv6 route-static [vpn-instance <名前>] <宛先> <長さ> <ネクストホップ>\|<IF> [<ネクストホップ>] [preference] [description]`、`acl ipv6 basic\|advanced <番号>\|name <名前>` と `rule …` | interfaces の「IPv6 アドレス」、ipv6_interfaces、ipv6_ra_prefixes、ipv6_routes、ipv6_acl_entries |
| OSPFv3 | `ospfv3 [<番号>]` と、その下の `router-id`・`import-route direct\|static\|bgp4+\|ripng`・`silent-interface <IF>\|all`・`area <エリア>`（`stub [no-summary]`）、IF の下の `ospfv3 <番号> area <エリア>`・`ospfv3 cost\|dr-priority\|timer hello\|timer dead\|network-type` | ospfv3_processes、ospfv3_interfaces、ospfv3_areas |
| QoS | `traffic classifier <名前> [operator and\|or]` と、その下の `if-match any\|acl [name] <リスト>\|acl ipv6 …\|dscp <値…>\|service-dot1p <値…>\|protocol ip\|ipv6`、`traffic behavior <名前>` と、その下の `car cir <kbps> [cbs <バイト>] [ebs <バイト>] [red discard\|pass\|remark-dscp-pass <値>]`・`remark dscp`・`remark dot1p`、`qos policy <名前>` と `classifier <クラス> behavior <動作>`、IF の下の `qos apply policy <名前> inbound\|outbound`・`qos lr outbound cir <kbps>` | qos_classes、qos_class_matches、qos_policies、qos_bindings |
| DHCP | `dhcp enable`、`dhcp server forbidden-ip <始め> [<終わり>]`、`dhcp server ip-pool <名前>` と、その下の `network <アドレス> mask <マスク>`（長さも）、`address range`、`gateway-list`（2 つ目以降は「デフォルトゲートウェイ（2 つ目以降）」）、`dns-list`、`domain-name`、`expired day <日> [hour <時> [minute <分> [second <秒>]]]`・`expired unlimited`。IF の下の `dhcp select relay`、`dhcp relay server-address <アドレス>` | dhcp_pools、interfaces の「DHCP 中継先」 |

## Version 7 より前の世代（取り込みだけ）

設定の頭の `version <版>` を「OS 版」に入れ、`5.` で始まるときは、次の書き方を古い世代のものとして読みます（QX-S3800 シリーズのコマンドマニュアルで確かめた範囲）。生成は Version 7 の形だけです。

| 行 | 読み方 |
|---|---|
| `user-interface vty\|aux <番号> …` | `line vty`・`line aux` と同じ |
| `local-user <名前>`（`class` なし）、`password cipher <値>`、`authorization-attribute level 0〜3` | `cipher` は「パスワードの形」が encrypted。level 3 は admin、0〜2 は数のまま |
| `super password [level 3] simple\|cipher <値>` | 特権パスワード（level 1・2 の行は「読めなかった」）。`cipher` は encrypted |
| `set authentication password cipher <値>` | 回線パスワードが `cipher <値>` |
| `stp enable`（機器全体。`undo` も）、ポートの下の `stp edged-port enable\|disable` | `stp global enable`、`stp edged-port`（`disable` は値を入れません） |
| `bgp <AS 番号>` の下の `peer <アドレス> as-number <番号>`（`address-family` の階層がない） | IPv4 のネイバーは、`peer … enable` がなくても有効（`ignore` があれば無効）。生成は Version 7 の形（`address-family ipv4 unicast` の下に `peer … enable`）です |
| `vrrp vrid <番号> timer advertise <秒>`、`… preempt-mode timer delay <秒>`、`… authentication-mode simple\|md5 [cipher] <鍵>` | **時間は秒**（Version 7 はセンチ秒）。`version` の行がない文面は、Version 7 として読みます |
| `ospf authentication-mode … [cipher\|plain] <鍵>`（`cipher`・`plain` を省いた形） | 鍵は平文として読みます |
| `ntp-service unicast-server <サーバ> source-interface <IF>` | 送信元 IF |
| `info-center timestamp log\|debugging boot\|date` | 「ログの時刻の付け方」「デバッグの時刻の付け方」 |
| `voice vlan <番号> enable`、IF 名 `Ethernet<番号>` | 音声 VLAN、100 Mbps のポート |

encrypted のユーザ・特権パスワード、`cipher` の回線パスワードは、Version 7 の形では書けません（生成は理由を付けて止まります。平文を入れ直します）。

## このメーカーならではの読み方

| 項目 | 読み方 |
|---|---|
| 文面の形 | 設定の部分ごとに `#` の行で区切られ、機器全体の 1 行の設定は 1 字下がっています（` sysname sw-a01`）。`#` の行で、開いている階層をすべて閉じて読みます（`pack.yaml` の `comment_closes`。別紙 B 2.2）。終わりの印は `return` |
| IF 名 | `GigabitEthernet`・`Ethernet`・`Ten-GigabitEthernet`・`FortyGigE`・`M-GigabitEthernet`・`Bridge-Aggregation`・`Vlan-interface`・`LoopBack`・`Tunnel`・`NULL`。表示コマンドに出る短い名前 `GE`・`XGE`・`BAGG` も正式な名前に直します。捨てる経路の出力 IF `NULL0` は、表では `Null0` です。ここにない名前の IF（`Route-Aggregation<番号>` など）も、IF の行として読みますが、種別は付きません（生成では止まります。下の「コンフィグの生成」の「IF 名」） |
| IF に当てた ACL（`packet-filter`） | **QX のパケットフィルタは、どの `rule` にも当たらない通信を通します**（コマンドマニュアルからの読み取りです。根拠と、機器で確かめてほしいことは、下の「確かめていないこと」）。表の決まりは「どの行にも当たらない通信は捨てる」なので、IF に当てているリストが「すべての通信」の行で終わっていなければ、取り込みが最後に「残りをすべて通す」行（最後の番号 + 5）を足します。IF のほかにも使っているリスト（遠隔ログイン・SNMP の接続元の制限、QoS の条件 `if-match acl`、ポリシールーティングの条件、経路制御の方針の `if-match ip address acl`）は、足す行でそちらの意味が変わるので足さず、`packet-filter` の行を「読めなかった」にします（QoS とポリシールーティングは ACL の行の permit・deny を区別しないので、足した行で「すべての通信」が条件に合ってしまいます）。IPv6 のリスト（`packet-filter ipv6`）には、この行を足しません（下の「確かめていないこと」）。**機器で既定を止める設定にしている場合**（この資料にない行は「読めなかった」として出ます）は、足された行を消してください |
| スイッチポートの行 | Ethernet のポートと `Bridge-Aggregation` の IF は、下に行がなくてもスイッチポートです。1 行ずつ行を作り、「モード」がなければ access を入れます（`port link-type` の既定。`defaults.yaml`）。`port link-mode route` のポートはモード routed です |
| トランク・hybrid の VLAN 1 | トランクは、何も書かなくても VLAN 1 を通します（`port trunk permit vlan` の既定）。hybrid のポートも同じで、`undo port hybrid vlan 1` がなければ「タグなしで通す VLAN」に 1 を足します。`undo port trunk permit vlan 1` がないトランクは、「許可 VLAN」に 1 を足します（並びの最後に付きます）。`undo …` だけで `permit` の行がないトランクは none です |
| 許可 VLAN の並び | `2 4 50 to 100` を `2,4,50-100` として持ちます。複数の行は足し合わせます |
| LAG の束ね方 | 固定か LACP かは、LAG の IF（`Bridge-Aggregation<番号>`）の `link-aggregation mode dynamic` で決まります。メンバーの「束ね方」は、その行があれば active、なければ on です |
| スパニングツリー | `stp global enable` がない機器は「スパニングツリーを使う」が無効です（既定。スイッチポートがある機器だけ行を作ります）。`stp mode pvst` は rapid_pvst として持ちます（QX の PVST は VLAN ごとに RSTP を動かします）。時間はセンチ秒を秒に直します（100 の倍数でない行は「読めなかった」） |
| VRRP | `timer advertise`・`preempt-mode delay` はセンチ秒です。秒に直します（100 の倍数でない行は「読めなかった」）。回線監視は、`vrrp vrid … track <番号> priority reduced <数>` の形だけです（`switchover` は「読めなかった」） |
| 遠隔ログイン | 「許可する方式」は、`telnet server enable`・`ssh server enable` のあるものから、`protocol inbound` が外したものを除いて決めます。`authentication-mode scheme` は local として持ちます（AAA の既定がローカルユーザであることを前提にしています。M32 から、ISP ドメイン `system` の RADIUS の方式は AAA の方式の表に入ります。ほかのドメインの行は「読めなかった」として出ます）。`telnet server acl` と `ssh server acl` の番号が同じ（か、動いているサーバが片方だけ）なら「接続元の制限」、違えば「SSH だけの接続元の制限」「Telnet だけの接続元の制限」に入れます |
| ユーザの権限 | `network-admin` は admin、`network-operator` は operator、ほかのロールは名前のまま。ロールが複数あるユーザは、`network-admin` があれば admin、なければ最初の 1 つです |
| ACL の名前と番号 | 番号の ACL は番号を名前として持ちます（basic 2000〜2999 = standard、advanced 3000〜3999 = extended）。`rule` の番号を「順番」にそのまま入れます（0 から始まります） |
| ACL のアドレス | `source`・`destination` がない側は any。ワイルドカード `0` はホスト。ポートの名前（`www`・`dns` など、コマンドマニュアルの表の名前）は番号に直します。プロトコル 50・51 は esp・ah |
| OSPF | エリアの下の `network <アドレス> <ワイルドカード>` に入る IF を、そのエリアの OSPF の IF として行にします（ほかのパックと同じ） |
| DHCP の除外 | `dhcp server forbidden-ip` は、アドレスが入るプールの「除外範囲」に入れます |
| パスワード・鍵 | 平文で入れた値を、機器はハッシュ（`hash`）や暗号化した形（`cipher`）で保存します。ユーザと特権パスワードの `hash` は、値を入れて「パスワードの形」を hashed にします。ほかの秘密の値は、機器が出したとおりに「種別 値」でセルに入れます（別紙 A 3.26）: `cipher <値>`（SNMP のコミュニティ・SNMPv3 のパスワード・VRRP と OSPF の鍵・NTP の鍵・BGP のパスワード）、`hash <値>`（回線のパスワード）。QX へはそのまま書き戻し、別メーカーへは引き継げません（チェック V-283 が知らせ、生成は止まります） |
| ログの重要度 | `info-center source default logbuffer level` は機器の「ログに残す重要度」、`… loghost level` はログ転送先の全部の行の「重要度」、モジュールごとの `logbuffer level` は log_subsystems。コンソールなどほかの出力先と `deny` は「読めなかった」です |
| SNMPv3 | ユーザの行に、グループの段・ビュー・グループの接続元の制限を写します（グループの行だけがあってユーザがいないものは「読めなかった」） |
| NTP の認証 | 認証の有効化・鍵・信頼する鍵の 3 つがそろったサーバに、鍵を入れます。そろわない行は「読めなかった」です |
| 時間帯 | 曜日は語（`Mon`・`working-day`・`off-day`・`daily` など）で読みます。数字の曜日、くり返しと日時の両方を持つ行は「読めなかった」です。時刻は `8:00` の形にそろえます |
| 回線監視 | ping の NQA・その予定（`start-time now lifetime forever`）・`track` の 3 つで 1 行です。間隔はミリ秒を秒に直します（1000 の倍数でなければ「読めなかった」）。NQA の名前とタグは持ちません |
| 経路制御の方針 | 1 つの項目の `if-match` は「すべてに合う」の意味です（コマンドマニュアル）。表の 1 つのセルに並べた名前は「どれかに合う」なので、同じ種類の `if-match` は 1 つ目だけを読み、2 つ目は「読めなかった」です。`apply preferred-value` は「付ける値: weight」に入れます |
| ポリシールーティング | `policy-based-route` の項目は、経路制御の方針と同じ表に入ります（IF の「ポリシールーティング」・機器の「機器自身の通信のポリシールーティング」が名前で指します）。機器では `route-policy` と `policy-based-route` は別の名前の世界ですが、表では 1 つなので、**同じ名前の 2 つ目（後ろに出てくるほう）は、下の行ごと「読めなかった」にします**（2 つを 1 行に混ぜません。理由に相手の名前が出ます）。どの IF からも機器からも指されていない `policy-based-route` は、生成では `route-policy` として書かれます（表に「どちらの種類か」の列がありません。下の「確かめていないこと」） |
| BGP のネイバー | アドレスファミリの下の `peer <アドレス> enable` がないネイバーと、`peer <アドレス> ignore` のあるネイバーは、「有効」を無効として読みます（Version 7 は、`enable` がないと経路を交換しません。コマンドマニュアルの `peer enable` の既定）。Version 7 より前の世代（`version 5.…`）の IPv4 のネイバーは、`enable` がなくても有効として読みます（その世代は `peer … as-number` だけで IPv4 の経路を交換します） |
| DNS サーバの VPN インスタンス | 表の「DNS サーバの VRF」は機器に 1 つです。前のサーバと違う VPN インスタンスのサーバ（VPN インスタンスの外と中が混ざる場合も）は、前のサーバの VPN インスタンスに入れて書き戻さないため、表には入れず、機種固有の設定にそのまま入れます（2026-12-04 から。前は「読めなかった」） |
| QoS | クラスに何をするか（`traffic behavior`）は、ポリシーの行に入れます（動作の名前は持ちません）。`car cir` は kbps を bps に直して「上限・捨てる」、`red …` は「超えたとき」。`service-dot1p` は CoS。`qos lr outbound cir` は「IF 全体を絞る速さ」に入れます |
| ポートセキュリティ | `port-security port-mode autolearn` を「ポートセキュリティ」の有効として読み、「覚えた MAC を設定に残す」も有効にします（このモードが覚えたアドレスは、設定に残る secure MAC になります）。`intrusion-mode blockmac` は protect、`disableport` は shutdown |
| DHCP のリース | いちばん大きい単位で持ちます（`expired day 0 hour 1 minute 30` は `90m`、`expired unlimited` は `infinite`） |

この表で「読めなかった」と書いた行のうち、Version 7 の機器の行で、コマンドマニュアルのその場所（ビュー）のコマンドのものは、2026-12-04 から表「機種固有の設定」にそのまま入ります（下の「機種固有の行として読む行」。仕様書 14.44.3）。

## 変更の投入の書き方（`change`。「ひな形から作る」の今との差）

`pack.yaml` の `change`（別紙 B 2.5）。設定のビューへは `system-view`（コマンドマニュアル 1.1.14）、ユーザビューへ戻るのは `return`（1.1.12）、1 段抜けるのは `quit`（1.1.11）、行を消すのは `undo` の形。`undo` は多くの命令で先頭の語だけを取るので、`description` は `undo description` で消す。`undo shutdown` ⇄ `shutdown`。

- **確かめていないこと**: `undo` に行の全部を付けた形が通らない命令（引数を取らない `undo` の命令）が、`description` のほかにどれだけあるか。実機で弾かれた行は検証機のログのチェックで分かるので、`forms` に足していく。保存（`save`）は付けない

## 端末ログの読み方

| 項目 | 読み方 |
|---|---|
| プロンプト | `<名前>`（user view）と `[名前]`・`[名前-view]`（設定を変える view）。機器の名前にハイフンがあると view との境目が分からないので、名前は `<名前>` の形からだけ取ります。検証機のログのチェックでは、`[…]` のプロンプトの後ろに打った行を「設定のコマンド」として見ます（レポートの「モード」には、角かっこの中の全部が出ます） |
| 設定を出すコマンド | `display current-configuration`、`display saved-configuration`。語は省略できます（`dis cu`）。`display this`・`display current-configuration interface …` は、設定の全体として拾いません。1 つのログに両方があるときは、`display current-configuration`（動いている設定）のうち最後のものを読みます（後ろに `display saved-configuration` があっても。`pack.yaml` の `saved: true` が、保存された設定のコマンドの印です）。`display saved-configuration` しかないログは、それを読み、注意を出します |
| ページ送りの跡 | `---- More ----` |

## 値を入れない規則

| 規則 | 行 | 理由 |
|---|---|---|
| `sys.sysname` | `sysname <名前>` | 機器の行を開くだけです（名前は行のキー） |
| `if.sw.bridge` | `port link-mode bridge` | スイッチポートの行を開くだけです（モードは `port link-type` か既定で決まります） |
| `if.sw.edge.disable` | `stp edged-port disable`（古い世代） | 「すぐ転送にする」が空であることと同じ行です |
| `ospf.area`・`ospfv3.area` | `area <エリア>` | 子の行を持つ入れ物です |
| `bgp.af4`・`bgp.af6` | `address-family ipv4\|ipv6 [unicast]` | 子の行を持つ入れ物です |
| `acl6.basic`・`acl6.advanced` | `acl ipv6 basic\|advanced …` | 子の行（rule）がリストの名前を持ちます（IPv6 のリストそのものの行は、表にありません） |
| `qos.policy` | `qos policy <名前>` | 子の行を持つ入れ物です |
| `stp.region.active` | `active region-configuration` | リージョンの設定を働かせる合図で、値を持ちません（生成では、リージョンの設定の最後にいつも書きます） |
| `con`・`mirror.group`・`sw.hybrid.no1` ほか | `line aux …`、`mirroring-group <番号> local`、`undo port hybrid vlan 1` | 行を開くだけ、または「VLAN 1 を足さない」ことを表す行です |

## 読んで、表には入れない語

| 行 | 入れない語 | 生成では |
|---|---|---|
| `port link-aggregation group <番号> force` | `force`（入るときに LAG の IF の設定を写す指定） | 付けません |
| `line vty 0 <終わり>`、`line aux <番号>` | 行の番号（`line vty` の範囲は「線の範囲」に入ります） | `line vty 0 63`・`line aux 0` と書きます |
| 0 番から始まらない `line vty <始め> <終わり>`（線が 2 つ以上の範囲に分かれて出るとき） | 範囲そのもの（同じ設定と読めたときは「線の範囲」に入ります） | 下の行が 0 番からの範囲と同じなら、同じ設定として読みます（規則 `vty.more`）。1 行でも違えば、その範囲は、かたまりごと機種固有の設定（`line vty <始め> <終わり>`）にそのまま入れます（2026-12-04。規則 `vty.more` の `if_different: next`。表は機器に 1 行なので、2 つの範囲の値を混ぜません）。`line aux` も同じです。生成するのは、そういう範囲が無ければ `line vty 0 63` の 1 つ、あれば表の「線の範囲」のとおりの範囲と、機種固有の設定のかたまりです |
| `version <版>, Release <番号>` | Release の番号 | 書きません（「OS 版」は生成に使わない列です） |
| `nqa entry <名前> <タグ>`、`traffic behavior <名前>` | NQA の名前とタグ、動作の名前 | `nqa entry track <番号>`、`traffic behavior <ポリシー名>-<クラス名>` と書きます |
| `acl number <番号> match-order config` | `match-order config`（機器の既定と同じ） | 書きません |
| `ip prefix-list <名前> …`（`index` なし） | — | 10 刻みで振った番号を `index` として書きます |
| `authorization-attribute user-role …` が複数 | 2 つ目以降のロール（`network-admin` があればそれを残します） | 1 つだけ書きます |
| `snmp-agent`、`snmp-agent sys-info version …` | エージェントの有効化と、話す版 | コミュニティか通知先があれば `snmp-agent` と `snmp-agent sys-info version v2c`（版 1 か、版が空の通知先があれば `v1 v2c`）を書きます |
| `ntp-service enable`、`dhcp enable` | 機能の有効化 | NTP サーバ・DHCP プール・DHCP 中継があれば書きます |
| `idle-timeout <分> 0` | 秒の 0 | 分だけを書きます |
| `car cir … green pass` | `green pass`（機器の既定と同じ） | 書きません |

## 「無視」にする行

| 行 | 理由 |
|---|---|
| `return` | 終わりの印 |

## 機種固有の行として読む行（仕様書 14.44.3。2026-12-04）

前は「読まない行」にしていた行（入れる列がない行）を、表「機種固有の設定」（platform_lines。別紙 A 3.35）に**機器の書き方のまま**入れます（「書き方のメーカー」は nec_qx）。NEC QX へ生成するときは、そのまま書き戻します。別メーカーへ書き換えるときは、今までどおり外して、機器ごとに 1 件知らせます（G-614。`adapt.yaml` の `plt.adapt.tell`・`plt.adapt.drop`。Cisco・NEC IX のパックも、自分のメーカーでない行を外して知らせます）。

**行を確かめる決まり**: 入れるのは、**コマンドマニュアルで、その場所（ビュー）のコマンドと確かめられた行**だけです。資料は QX-S5600G Series Ethernet Switches Command References 1.27（上の「参照した資料」）で、各コマンドの項の「Views」の欄でビューごとのコマンドを集め、その「Syntax」の欄から規則の式を作りました（2026-12-04）。PDF の字体で、太字の語はキーワード（その語のまま）、斜体の語は引数（何かの 1 語。一覧・範囲や、IF の種類と番号のように引数が並ぶところは 1 語以上、行の終わりの文・説明は行の残り）として読み、`[ ]` は省いてよい、`{ a | b }` はどれか 1 つ、`{ … } *` は 1 つ以上としました。`undo` の形の Syntax も入れます。Syntax をこの形で読めなかったコマンド（使う 1157 のうち 15。`parity-error monitor …`・`lldp admin-status`・`igmp static-group`・`if-match ipv6`（経路制御の方針）など。字体の区切りが資料の中で崩れているもの）だけは、名前の語が順に並ぶ行として受けます。引数の値（数の範囲・アドレスの形）までは確かめません（機器が保存した行を、そのまま書き戻すためのものです）。キーワードが Syntax に合わない行（打ち間違い、ほかの機種だけのコマンド・語）は、今までどおり「読めなかった」に出ます。**Version 7 の機器だけ**です（`version 5.…` の機器の行は、古い世代の書き方のまま Version 7 へ書き戻さないため、読みません）。

| 場所 | 入れ方（規則） | 確かめた資料（QX-S5600G Command References 1.27。頁は「巻-章-頁」） | 生成（テンプレート） |
|---|---|---|---|
| 機器全体の行 | 前の規則が読まない行で、「Views」に System view とあるコマンド（519。`interface` は除く: IF はいつも「インタフェース」の表の行です。`header` も除く: 下のバナー）。その行の下の行（そのコマンドが開くビュー: `irf-port`・`rip`・`pim`・`igmp-snooping`・`role`・`domain <system のほか>`・`local-user … class network`・`line class`・`acl mac`・`acl ipv6 number`・`acl number … match-order auto`・`public-key peer` など）は、8 段までそのまま「かたまり」に入れます（`import/99_platform.yaml` の `plt.top`） | 全巻の System view のコマンド | `templates/platform.j2`（下の行の無い行は 1 字下げ、かたまりは左から書いて下の行を 1 字ずつ下げ、最後に `#`。節 `platform` は DHCP の後ろ、IF の前） |
| IF の下 | 前の規則が読まない行で、IF のビュー（Interface view、Layer 2／Layer 3 Ethernet interface view、Layer 2 aggregate interface view、VLAN interface view ほか）のコマンド（387）。「インタフェース」に IF 名（`import/20_interfaces.yaml` の `plt.if`）。例: `jumboframe enable`、`combo enable`、`mdix-mode`、`speed auto 10 100`、`stp instance … cost`、`voice-vlan mode …`、`port-security port-mode …`、`igmp-snooping …`、`pim sm`、`igmp enable`、`ospf network-type p2mp unicast`、`ipv6 address dhcp-alloc`、`ipv6 nd ra prefix …`、`vrrp ipv6 …`、`vrrp vrid … track … switchover`、`packet-filter mac …`、`qos lr inbound …`、`qos wrr <4〜7> …` | 3 巻・4 巻・5 巻・6 巻・8 巻・9 巻・10 巻の IF のビューのコマンド | `templates/if_platform.j2`（IF の最後） |
| PoE | ポートの `apply poe-profile index\|name …`・`poe high-inrush enable`・`poe pd-description <説明>`・`poe standard at\|bt`・`poe track <番号> action alarm\|alarm-reboot-pd`（`plt.if.poe`）、機器の `poe-profile <名前> [<番号>]`（下の `poe …` の行と一緒に）・`apply poe-profile … interface …`・`poe utilization-threshold <値> pse <番号>`・`poe high-inrush enable pse <番号>`（`plt.poe`）。`poe pd-policy priority` の無い機器のポートの `poe priority …` も、そのまま入れます（`m32.poe.priority.plt`） | QX-S5600G に PoE はありません。QX-S5100G シリーズ コマンドマニュアル 1.8 の「4 章 PoE」（11-4-1〜11-4-29）、QX-S4200G シリーズ コマンドマニュアル 1.0 の 11 章 | 上の 2 つ |
| 表のかたまりの中 | 表の行を作るかたまりの下で、規則が読まない行（そのビューのコマンド。その下の行も 7 段まで）を、「かたまり」の名前を付けて入れます。かたまりの名前は次のとおり（生成が書く最初の行と同じ形） | 下の表 | そのかたまりを書くテンプレートが、かたまりの最後に書きます（`templates/blk_platform.j2` を読む） |
| バナー | `header legal <区切り><文><区切り>`（複数行も）と、区切りを最初の行に書かず、次の行から文を書いて `%` で終える形（`header legal` だけの行。`login`・`motd`・`shell` も、この形を表の列に読みます。`pack.yaml` の `blocks` の `header_bare`）。`incoming` は Version 7 の Syntax に無いので読みません。文に無い区切りの文字（`%`・`@`・`~`・`\|`・`^` の順）で囲み直して 1 行に入れます（`plt.header`） | Fundamentals 10 章 `header` | `platform.j2` |

かたまりの名前（「かたまり」の列の値）:

| かたまり | 「かたまり」の値 | ビュー（コマンドの数） | 書くテンプレート |
|---|---|---|---|
| VTY の線 | `line vty`（どの範囲の線にも同じに書きます） | User line view・VTY line view（15。`user-role network-admin`・`authentication-mode none`・`screen-length`・`history-command max-size`・`shell` など） | `lines.j2` |
| AUX の線 | `line aux` | 同じ（`authentication-mode`・`set authentication password` も。AUX の線の認証には列がありません） | `lines.j2`（行があれば `line aux 0` を書きます） |
| 管理のユーザ | `local-user <名前> class manage` | Local user view・Device management user view（12。`service-type web` などを含む `service-type`、`password-control …` など） | `system.j2` |
| RADIUS のスキーム | `radius scheme <名前>` | RADIUS scheme view（19。`retry`、`timer quiet` など）。鍵を比べられない記録のサーバの行（`m32.radius.accounting.keep`）も | `mgmt_m32.j2` |
| ISP ドメイン system | `domain system` | ISP domain view（13。`authentication default …` など） | `mgmt_m32.j2`（行があれば `domain system` を書きます） |
| VLAN | `vlan <番号>` | VLAN view（47） | `switch.j2` |
| MST のリージョン | `stp region-configuration` | MST region view（6） | `switch.j2`（`active region-configuration` の前） |
| VPN インスタンス | `ip vpn-instance <名前>`（その下の `address-family ipv4` などは 2 段目） | VPN instance view（9） | `vrfs.j2` |
| DHCP のプール | `dhcp server ip-pool <名前>` | DHCP address pool view（17。`network … secondary`・`forbidden-ip`・2 つ目の `static-bind` など） | `dhcp.j2` |
| スケジュール | `scheduler schedule <名前>` | Schedule view（5。`user-role`、表に形の無い `time …`） | `kron.j2`（`time` の行があれば、「時刻の決まり」が空でも書きます） |
| PKI ドメイン | `pki domain <名前>` | PKI domain view（12。`ca identifier`・`certificate request from\|mode\|polling`・`crl url`・`public-key rsa signature\|encryption …` など） | `pki.j2` |
| OSPF | `ospf <番号>`、エリアは `ospf <番号> / area <エリア>` | OSPF view（34）、OSPF area view（10）。行だけのエリアも書きます | `routing.j2` |
| OSPFv3 | `ospfv3 <番号>`、`ospfv3 <番号> / area <エリア>` | OSPFv3 view（19）、OSPFv3 area view（5） | `routing.j2` |
| BGP | `bgp <AS 番号>`、`bgp <AS 番号> / address-family ipv4 unicast`（ipv6 も） | BGP instance view（37。`group`・`peer … fake-as` など。`ip vpn-instance <名前>` のかたまりは、その下の `address-family` とネイバーごと）、BGP IPv4／IPv6 unicast address family view（36・35） | `routing.j2`（下の行の無い行は `peer` の後ろ、かたまりはアドレスファミリの後ろに ` #` を置いて） |
| 経路制御の方針 | `route-policy <名前> <動作> node <番号>` | Routing policy node view（22） | `policy.j2` |
| ポリシールーティング | `policy-based-route <名前> <動作> node <番号>` | Policy node view（2） | `policy.j2`（この形の行がある名前は、ポリシールーティングとして書きます） |
| ACL | `acl <名前>`（IPv4）、`acl ipv6 <名前>` | IPv4／IPv6 basic・advanced ACL view（4。`rule … counting`、IPv6 の ICMPv6 の名前の行、`step` など） | `policy.j2` |
| QoS の見分け方 | `traffic classifier <名前>` | Traffic class view（1。`if-match` のほかの形） | `qos.j2` |
| QoS の動作 | `traffic behavior <ポリシー>-<クラス>`（パックが書く名前。動作を使うクラスごと） | Traffic behavior view（11。`filter`・`accounting`・`redirect`・`mirror-to`・`nest`・`remark local-precedence` など・`car … pir …`） | `qos.j2` |
| NQA（回線監視の ping） | `nqa entry track <番号> / type icmp-echo`（回線監視の行になる操作） | ICMP echo operation view（21。`probe count`・`ttl`・`history-record …` など） | `track.j2` |

**ほかの行と組で効く行**: 組の相手が表に無く、今まで「読めなかった」に戻っていた行も、機器の書き方に組み立て直して入れます（`import/10_system.yaml`・`70_switch.yaml`・`40_policy.yaml`・`60_l3more.yaml` の derive）。

| 行 | 入れるとき |
|---|---|
| `ntp-service enable`・`ntp-service source <IF>` | NTP サーバが表に無いとき |
| `ntp-service authentication enable`・`ntp-service authentication-keyid …`・`ntp-service reliable authentication-keyid …` | その鍵をサーバが使っていないとき |
| `info-center loghost source <IF>`・`info-center source default loghost level <重要度>` | ログの転送先が表に無いとき |
| `snmp-agent`・`snmp-agent sys-info version …`・`snmp-agent trap source <IF>` | コミュニティ・通知先・ユーザ（`snmp-agent` は場所・連絡先も）が無いとき |
| `snmp-agent group v3 …` | そのグループのユーザがいないとき |
| ポートの `dot1x port-control\|port-method\|max-user 1\|re-authenticate\|timer reauth-period …` | そのポートに `dot1x` が無いとき |
| ポートの `mac-authentication` | 機器で MAC 認証が有効でないとき |
| ポートの `link-aggregation port-priority <数>` | そのポートが LAG のメンバーでないとき |
| IF の `packet-filter <ACL> inbound\|outbound` | その ACL がほかにも使われていて、最後が「すべて」の行でないとき（上の「IF に当てた ACL」） |
| `nqa entry <名前> <タグ>` のかたまり（下の行ごと）・その `nqa schedule …`・`track … nqa entry …` | 回線監視の行にならない操作（ping のほかの種類、表に列の無い行がある、予定が無い など）。そのまま書き戻します |
| ドメインが指さない `pki entity <名前>` | いつも（属性の行と一緒に） |
| どのポリシーも使わない `traffic behavior <名前>` | いつも（下の行と一緒に。読んだ順に） |
| 前のサーバと VPN インスタンスが違う `dns server …` | いつも（前は「読めなかった」） |

- **行の中の秘密**（2026-12-04。別紙 A 3.35 の列「行の中の秘密」）: 機種固有の設定に入れる行の中で、`cipher`・`simple`・`plain`・`hash` の後ろの語（鍵・パスワード）は `<secret-1>`、`<secret-2>` … に置き換え、値は「行の中の秘密」の列に空白で区切って持ちます（`password simple <secret-1>`、`authentication-mode md5 1 plain <secret-1>`、`snmp-agent community read cipher <secret-1> mib-view …` など）。生成は値を行に戻して書きます（テンプレートの `secrets`）。下の行の「かたまり」の値は、上の行を秘密を戻した元の文字のまま持ちます（かたまりを開く行に秘密がある例は、読んだ資料に見当たりません）
- ACL の行を機種固有の設定に入れたとき、IF に当てた ACL の最後に足す「残りをすべて通す」行（上の「IF に当てた ACL」）は、その行の番号より後ろに足します（`acl.filter.default`）
- 生成で、かたまりを作る表の行が無いと書けないときは、理由を付けて止まります（G-601。`platform.j2`）

## 読まない行（「読めなかった」として画面に出ます）

| 行 | 理由 |
|---|---|
| コマンドマニュアルで、その場所（ビュー）のコマンドでない行 | 公開資料で確かめられないため（下の「公開資料で確かめられず、読まないもの」） |
| `version 5.…` の機器の、上の「対応一覧」と「Version 7 より前の世代」にない行 | 生成は Version 7 の形だけで、古い世代の書き方のまま書き戻すと、機器が受け付けないことがあるため |
| 機種固有の行として読んだ行の、9 段目より下の行 | 規則の段の数の上限（読んだマニュアルの例に、そこまで深いかたまりはありません） |

## 公開資料で確かめられず、読まないもの

| 行 | 理由 |
|---|---|
| キーワードが Syntax に合わない行（例: `telnet server ipv6 acl 2001`〈Syntax は `ipv6 <番号>`〉、`service-type … web`〈`web` の語が無い〉） | その場所のコマンドとして確かめられません |
| `mpls …` | 読んだコマンドマニュアル（QX-S5600G・QX-S5300G）に MPLS の章がありません（機器に機能がないものと見ます） |
| 読んだコマンドマニュアルに無いコマンド（例: `ssh server port …`、IF の `rip <番号> enable`、`voice-vlan mode manual`〈機器は `undo voice-vlan mode auto` と書きます〉） | その場所のコマンドとして確かめられません |
| PoE の `poe update …` | 設定ではなく、その時に打つ操作です（設定ファイルに残りません） |

## コンフィグの生成

機器が保存する形に合わせて、部分ごとに `#` の行で区切り、機器全体の 1 行の設定は 1 字下げて書きます。

| 項目 | 書き方 |
|---|---|
| 順番 | 機器・ログ・ユーザ → VPN インスタンス → スパニングツリーと VLAN → 時間帯・ACL・プレフィックスリスト・経路制御の方針 → 回線監視（NQA と track）→ QoS → DHCP → インタフェース（LAG の IF が先。ポートは、ある LAG にしか入れないため）→ ポートミラー → スタティック経路・OSPF・IPv6 の経路・OSPFv3・BGP → syslog・SNMP・NTP → 追加コンフィグ → バナー・コンソール・遠隔ログイン → `return` |
| 時刻帯 | `clock timezone JST add 9`（分があれば `add 5:30`）。名前のない値はエラーです |
| パスワード | 平文は `password simple <値>`、ハッシュは `password hash <値>`。ハッシュは `$h$` で始まる値だけを書きます（別メーカーのハッシュはエラー）。形が encrypted（古い世代の `cipher`、別メーカーの暗号化した形）はエラーです |
| 機器が保存した形の値 | `cipher <値>`・`hash <値>`（回線パスワード）は、そのまま書き戻します。空白のあるほかの値（別メーカーの形）は、置き換えの手順がエラーにします |
| 特権パスワード | `super password role network-admin simple\|hash <値>` |
| ユーザ | `local-user <名前> class manage`。`service-type` は「使える接続方式」のとおり（ftp は別の行）。権限は admin・operator か、QX のロールの名前（数だけの値はエラー。0〜15 は置き換えで `level-<数>` になります） |
| スイッチポート | access は `port link-type access` と `port access vlan`。hybrid は `port link-type hybrid`、VLAN 1 を通さないなら `undo port hybrid vlan 1`、`port hybrid vlan <並び> tagged\|untagged`、`port hybrid pvid vlan`。trunk は `port link-type trunk`、VLAN 1 を通さないなら `undo port trunk permit vlan 1`、`port trunk permit vlan <並び>`（10 個ずつの行）、`port trunk pvid vlan`。モードが routed のポートは `port link-mode route` |
| LAG | LAG の IF に、メンバーの束ね方が active なら `link-aggregation mode dynamic`。メンバーに `port link-aggregation group <番号>`。同じ LAG で on と active が混ざるとエラーです。LAG の IF の行がなければ、置き換えで足します |
| スパニングツリー | `stp global enable`（無効なら `undo stp global enable`）、`stp mode`、`stp bpdu-protection`、`stp priority`、`stp vlan <並び> priority`・`timer …`（秒をセンチ秒に）。優先度は 4096 の倍数（0〜61440）でなければエラーです |
| IF 名 | 書けるのは `GigabitEthernet`・`Ethernet`・`Ten-GigabitEthernet`・`FortyGigE`・`M-GigabitEthernet`・`Bridge-Aggregation`・`Vlan-interface`・`LoopBack`・`NULL` で始まる名前です。ほかの名前（`Tunnel<番号>`・`Route-Aggregation<番号>`、別メーカーの IF 名）と、サブ IF（名前に `.` がある IF）はエラーです。QX から取り込んだデータでも、`Tunnel`・`Route-Aggregation` の IF があれば止まります（行を消すか、追加コンフィグに書きます） |
| VLAN の IF | IF 名は `Vlan-interface<番号>`。「VLAN 番号（VLAN の IF）」が IF 名の番号と違う行、ほかの名前の IF にこの番号がある行はエラーです（別メーカーから書き換えたときに、新旧対照表（ポート）の名前の付け間違いに気づくため） |
| IF のアドレス | `ip address <アドレス> <マスク>`（セカンダリは `sub`）。L2 のポートにアドレスがあるとエラーです |
| MSTP | `stp region-configuration` の下に、リージョン名・リビジョン・インスタンスの VLAN を書き、最後に `active region-configuration` を書きます |
| 回線監視 | ping の行は `nqa entry track <番号>`（`type icmp-echo`）と `nqa schedule track <番号> start-time now lifetime forever`、`track <番号> nqa entry track <番号> reaction 1`。間隔と「断と判断する回数」が要ります。方法が route・list の行はエラーです |
| 経路制御の方針 | IF の「ポリシールーティング」か機器の「機器自身の通信のポリシールーティング」が指す名前の方針は `policy-based-route`、ほかは `route-policy`。同じ種類の条件が 2 つ以上ある項目はエラーです（QX では「すべてに合う」の意味になるため）。`route-policy` の「条件: ACL」は番号（2000〜3999）の ACL だけです（名前の ACL はエラー）。コミュニティのリストを番号で書くときは、種類 standard が 1〜99、expanded が 100〜199 です（外はエラー） |
| QoS | クラスごとに `traffic behavior <ポリシー名>-<クラス名>` を作ります。条件の行は、条件（ACL・IPv6 の ACL・DSCP・CoS・プロトコル）を 1 行に 1 つだけ書きます（2 つ以上はエラー。どれも空の行は `if-match any`）。クラス default・local・dynamic、帯域・優先・シェーピングの列は書けません（エラーか G-602） |
| BGP | ネイバーは `peer … as-number` と、アドレスファミリの下の `peer … enable`。「有効」が無効のネイバーは `peer … ignore` を書き、`enable` を書きません。アドレスファミリの前に ` #` を書きます |
| IPv6 の ACL | 番号が 2000〜2999 か、名前のリストで送信元だけを見るものは `acl ipv6 basic`、ほかは `acl ipv6 advanced` |
| ACL | 名前が番号なら `acl basic\|advanced <番号>`（basic 2000〜2999、advanced 3000〜3999 の外はエラー）、ほかは `acl basic\|advanced name <名前>`（英字で始まる名前）。行は `rule <順番> …`。プロトコル esp・ah は 50・51。ポートは番号で書きます。ICMP の種類は、番号（コードも）か、コマンドマニュアルの表で確かめた名前だけ。行の注記は `rule <番号> comment <文>` |
| スタティック経路 | `ip route-static [vpn-instance <名前>] <宛先> <長さ> [<IF>] [<ネクストホップ>] [permanent\|track <番号>] [preference] [tag] [description]`。出力 IF の `Null0` は `NULL0` |
| OSPF | `ospf <番号> [router-id <ID>]`。エリアの下に、OSPF の IF のアドレスを `network <アドレス> 0.0.0.0` と書きます（IF に固定のアドレスがなければエラー）。受動は `silent-interface` |
| VRRP | 版は IF に 1 つ（`vrrp version`。グループで違えばエラー、1 はエラー）。時間は秒をセンチ秒にします |
| DHCP | プールか中継があれば `dhcp enable`。除外範囲は `dhcp server forbidden-ip`。リースは `expired day <日> [hour <時> [minute <分> [second <秒>]]]`、infinite は `expired unlimited` |
| 遠隔ログイン | 「許可する方式」にある `telnet server enable`・`ssh server enable`、`接続元の制限` は番号だけ（`telnet\|ssh server acl <番号>`）。`line vty 0 63` に `authentication-mode scheme\|password`（「線の範囲」に何が入っていても、この機器の全部の線 0〜63 に 1 つのまとまりで書きます。置き換えの手順 `adapt.ra.lines`。線の本数は機器の性質なので、知らせは出しません）、方式が 1 つなら `protocol inbound ssh\|telnet`。認証 aaa と SSH の版 1 はエラーです。「コンソールの無操作切断」は `line aux 0` の `idle-timeout` |
| バナー | `header motd\|login\|shell <区切り><文><区切り>`。区切りは、文にない 1 文字（`%` `@` `~` `\|` `^` の順に探します） |
| 書かない列（値があれば G-602） | インタフェースのサブ IF・MTU・帯域・NAT・代理 ARP・ブリッジグループ・「入力／出力 ACL（2 つ目以降）」、スイッチポートのストームのときの動作、スタティック経路の「メトリック」ほか、OSPF の「隣接の変化の記録」、回線監視のしきい値・復旧の回数など、QoS の帯域・優先・シェーピングの列、ipv6_interfaces の DHCPv6・ND プロキシ・RA の DNS、L2 の全体設定の「ブリッジと L3 の併用」、そのほかこのパックが読まない表（NAT・トンネル・PPPoE・IPsec・L2TP・ブリッジグループ） |

## 書き換えで置き換えること（adapt.yaml）

別メーカーのデータを QX で書くとき、QX に同じ行がないものを、パックが置き換えて書きます。置き換えたことは G-614 で知らせます（パラメータブックの値は変えません）。

| 元のデータ | QX での書き方 |
|---|---|
| 「スパニングツリーを使う」が空で、スイッチポートがある | 有効にして `stp global enable` を書きます（QX は、書かなければスパニングツリーが働きません） |
| 方式 pvst | rapid_pvst（`stp mode pvst`） |
| 「アクセスポートをすぐ転送にする」（全体の既定） | アクセスポートごとに `stp edged-port`。ポートの off は、その行を書かないだけです |
| 「すぐ転送にする」の trunk | on（`stp edged-port` は 1 つ） |
| 拡張システム ID、VTP、「L3 の転送」 | 書きません（当たる行がコマンドマニュアルにありません） |
| デフォルトゲートウェイ | デフォルト経路（`ip route-static 0.0.0.0 0 <アドレス>`）。0.0.0.0/0 の経路がすでにあればエラーです |
| スイッチポートの行がないポート・LAG の IF、モードが空の行 | access として書きます（QX の既定） |
| トランクの「許可 VLAN」が空 | all（`port trunk permit vlan all`。QX は、書かなければ VLAN 1 だけです） |
| 「モードの自動交渉を止める」、タグ方式 dot1q、ポートのスパニングツリーのガード none | 書きません（知らせません。QX は交渉せず、タグは 802.1Q だけです。ガードを機器全体の既定にする行は、QX にありません） |
| ストーム制御 `5.00` | `5`（整数の %。小数のある値はエラー） |
| LAG の IF の行がない | `interface Bridge-Aggregation<番号>` を足し、最初のメンバーのモード・VLAN を写します |
| LAG の束ね方 passive・auto・desirable・空 | passive は active（passive を選ぶ行がコマンドマニュアルにありません）、auto・desirable（PAgP）は active（相手も LACP に変える必要があります）、空は on |
| ユーザの「使える接続方式」が空 | terminal・ssh・telnet |
| ユーザの権限が 0〜15 の数 | `level-<数>` |
| SSH の版 2 | 書きません（知らせません。QX の SSH サーバは、`ssh server compatible-ssh1x enable` を書かなければ SSH2 だけです） |
| 番号の ACL（Cisco の番号） | QX の番号に付け替えます: 標準 1〜99 → 2001〜2099（2000 を足す）、標準 1300〜1999 → 2100〜2799、拡張 100〜199 → 3000〜3099、拡張 2000〜2699 → 3100〜3799。リスト・その行と、リストを指す列（IF の入力／出力 ACL、遠隔ログイン・SNMP の接続元の制限、QoS の条件）を読み替えます。付け替えた先の番号がすでにあるとき、経路制御の方針がそのリストを指しているときは、エラーです（別紙 A 3.24） |
| ACL の注記の行 | 次の行の「行の注記」にして書きます（`rule <番号> comment`）。後ろに行がない注記は書きません |
| IF に当てた ACL の最後が「すべて」の行でない | 最後に「残りをすべて止める」行（`rule <最後の番号 + 5> deny`）を足します（QX のパケットフィルタは、どの行にも当たらない通信を通すため）。同じ ACL を QoS の条件か、ポリシールーティングの方針の条件にも使っているときは、エラーです（そちらは ACL の行の permit・deny を区別しないので、足した行で「すべての通信」が条件に合ってしまいます。ACL を 2 つに分けます） |
| 経路制御の方針の、じかに書いたコミュニティの条件 | コミュニティのリスト `CL-<方針名>-<順番>` を作って、それを指します |
| 回線監視（ping）の「断と判断する回数」が空 | 1 回 |
| ポートセキュリティの「覚えた MAC を設定に残す」が有効でない | 有効として書きます（QX の autolearn は、覚えたアドレスを残します）。違反のときの動作 restrict は protect。ポートセキュリティを使うポートがあれば `port-security enable` を足します |
| スタックのメンバーの「機種の種別」、ユーザの「元に戻せる形で持つ」 | 書きません |
| 「パスワードを暗号化して保存」、ログの時刻に足すもの・デバッグの時刻、機器内ログの大きさ（バイト）・いっぱいのとき、「NTP サーバとして動く」「転送のキャッシュ」 | 書きません（当たる行がありません）。ログの時刻の付け方 time は datetime |
| 別メーカーの機器が暗号化した形の値（`7 <値>`・`secret <値>` など） | エラーです（平文を入れ直します） |

書けないものはエラー（G-601）で止め、直し方を知らせます: モード dynamic_auto・dynamic_desirable、タグ方式 isl・negotiate、名前の ACL を遠隔ログインの「接続元の制限」に使う、HSRP、サブ IF、QoS のクラス default・local、ほかのメーカーの IF 名（新旧対照表（ポート）で名前を決めます）。

QX のデータを Cisco・NEC IX で書くときの置き換えは、その 2 つのパックの `adapt.yaml` にあります（それぞれの README の、NEC QX のデータを書くときの節）。主なものは次のとおりです。

| QX のデータ | Cisco・NEC IX での書き方 |
|---|---|
| 「スパニングツリーを使う」の有効 | 書かずに知らせます（どちらのパックにも、スパニングツリーを有効にする行がありません。NEC IX は「優先度（機器全体）」も書きません） |
| 方式 rstp・stp | Cisco では mst として書きます。「優先度（機器全体）」は、MST のインスタンス 0 の優先度になります |
| VLAN の説明、ユーザの「使える接続方式」 | 書かずに知らせます（VLAN の説明は Cisco） |
| ユーザのロール `level-<数>` | Cisco では、特権レベルの数にします |
| 0 から始まる ACL の順番 | Cisco では、同じ並びのまま 10・20・30 … に振り直します（ICMP のコード・ToS・時間帯・行の注記も写します） |
| Cisco の番号でない番号の ACL（QX の 2000〜3999 など） | Cisco では、名前 `ACL-<番号>` に付け替えます（リストを指す列も読み替えます。経路制御の方針が指しているときはエラー） |
| hybrid のポート | Cisco では、タグなしで通す VLAN がネイティブ VLAN の 1 つだけのときに trunk に置き換えます。ほかはエラーです。NEC IX はエラーです |
| 機器が保存した形の値（`cipher …`・`hash …`）、encrypted の特権パスワード、OSPF の認証 hmac_md5 | エラーです（平文を入れ直します。hmac_md5 は、両端の機器で確かめたうえで md5 に書き直します） |
| 速さで書いたストーム制御（`500pps`・`64kbps`） | Cisco では、そのまま書けます |

### インタフェースの細かい設定（別紙 A 3.30。M31）

別メーカー（Cisco）の IF の細かい設定を、QX でどう書くかです。構文はコマンドマニュアルで確かめました（`secretary/m0/cmdref.md`「インタフェースの細かい設定（M31）」）。試験は `tests/render/if_more`。

| 列 | QX での扱い |
|---|---|
| 負荷の集計間隔 | `flow-interval <秒>`（取り込みも）。5〜300 の 5 の倍数でなければ、上の倍数（300 まで）にして知らせます（G-614）。イーサネットのポート以外は書かずに知らせます |
| フロー制御の 2 つ | 両方 on なら `flow-control`（取り込みは両方 on）。両方 off は既定と同じなので黙って外します。片方だけは書けないので止まります（G-601。QX のフロー制御は送受の両方を一度に有効にする形だけ） |
| ダイレクトブロードキャストを転送する | 有効は `ip forward-broadcast`（取り込みも）。無効は黙って外します |
| リンクの上下を SNMP で知らせる | `enable snmp trap updown`・`undo enable snmp trap updown`（取り込みも） |
| ICMP リダイレクト・到達不能の無効 | QX は機器全体の設定で、既定は送らないので、黙って外します。有効は G-602 |
| 自動交渉・結線の自動の有効、アプリケーションの統計の無効 | 既定と同じなので黙って外します |
| 遅延・アプリケーションの統計・IP アカウンティング、高速転送の 5 つ・断片の組み立て・待ち行列、リンク断の待ち・キープアライブ・リンクのログ | 書きません（G-614）。`link-delay` は版で書き方が違うので置き換えません |
| uRPF（QX は機器全体の `ip urpf`）、ARP の生存時間（機器全体・分）、マスク応答、NetFlow、使うコネクタ、結線の自動・自動交渉の無効、autostate、DHCP 中継先の VRF、DHCP で名乗る ID、ローカル代理 ARP、ICMPv6 の 2 つ | 使われなかった値（G-602） |

### 管理の設定の残り（別紙 A 3.29。2026-12-02）

**M32 で、夏時間・ログの残り・SSH の残り・SCP・FTP と TFTP の送信元・NTP の親と接続元の制限・RADIUS の AAA を書くようにしました（下の「M32 で書くようにした行」）。** 次の文は M31 のときのもので、残りの列（DNS・Web の管理・ログの上限・設定の控え・起動するソフトウェア・SNMP の通知の種類）と TACACS+ に当たります。Cisco のパックが読むようにした管理の設定（AAA・DNS・Web の管理・SSH の残り・ログの残り・SNMP の通知・NTP の残り・夏時間・設定の控え・起動するソフトウェア）は、NEC QX での書き方を資料で確かめていません（読んでいません）。AAA（表のどれかに行がある・「AAA を使う」が有効・AAA の列に値がある）、Web の管理と NTP の接続元の制限、夏時間は、外すと動きが変わるので止めます（G-601）。ほかは外して知らせます（G-614）。「AAA を使う」の無効は空にします。要るものは、NEC QX の行を追加コンフィグに書いてください

## 検証機のログの読み方

| 機器の返事 | 扱い |
|---|---|
| `% Unrecognized command found at '^' position.`、`% Incomplete command found at '^' position.`、`% Ambiguous command found at '^' position.`、`% Too many parameters.`、`% Wrong parameter found at '^' position.` | 弾かれた（オペレーションマニュアルの「コマンドラインのエラーメッセージ」の表の全部） |
| ほかの `% ` で始まる行 | 分からない返事として人に見せます |
| `%Feb 24 15:04:29:663 2013 …` の形の行（機器のログ） | 指摘にしません（`%` の後ろに空白がありません） |

## 確かめていないこと

- **実機の出力の全部**。特に、保存した設定での語の順番（`rule` の中の語は、どの順でも読みます。生成は資料の例の順）、既定値の行が省かれること、`interface` の下の行の並び
- **IF に当てた ACL（`packet-filter`）で、どの `rule` にも当たらない通信を通すこと**は、コマンドマニュアルの `display packet-filter` の表示項目の説明から読み取ったものです（既定の動作は Permit か Deny で、Deny を適用できなかったときは「permit のまま働く」。既定を Deny に変える行は、この資料にありません。既定の動作を言い切る文は、コマンドマニュアルにもオペレーションマニュアルにも見つけていません）。取り込みが足す「残りをすべて通す」行と、生成が足す「残りをすべて止める」行は、この読み方によります。**機器で 1 度確かめてください**（`display packet-filter interface …` の default action）
- `acl` を遠隔ログイン・SNMP の接続元の制限に使ったときに、どの rule にも当たらない接続元がどうなるか（資料に見つけていません。このパックは何も足しません）
- Version 7 より前の世代は、1 つの機種（販売終了の L3 の機種）のコマンドマニュアルで確かめた行だけです。その世代の VRRP の版（資料に版を選ぶ行がなく、取り込みでは Version 7 の既定の 3 が入ります）、`stp` の時間の単位（資料ではセンチ秒）のほかの違いは見ていません
- ACL のポートの比べ方。L3 の機種のコマンドマニュアルは `eq` だけを挙げ、ほかの 3 つの資料は `lt`・`gt`・`eq`・`neq`・`range` を挙げています。5 つとも読み書きします。機種が受け付けない比べ方は、投入のときに機器が弾きます
- `super password` をロールなしで書いた行が、`network-admin` のためのものであること（`super default role` を変えていれば別のロールです）
- `undo vrrp vrid <番号> preempt-mode`・`undo stp global enable`・`info-center logbuffer`（既定と同じ行）が、保存した設定に出ること
- `header` の、保存した設定での形（入力の形 `header login %文%` と、区切りを最初の行に書く複数行の形で読み書きします）
- `port link-aggregation group` を書く位置、`port-security max-mac-count` と `port-mode autolearn` の順（数を先に書いています）、`ip binding vpn-instance` の位置（アドレスの前に書いています）
- `bgp` の下の区切り（` #`）と `address-family ipv4 unicast` の形は、コマンドマニュアルの入力例から。保存した設定で `unicast` が付くかは、どちらでも読みます
- `apply cost + 10` の、符号と数の間の空白（空白ありで書き、どちらでも読みます）
- `mirroring-group` の行が、保存した設定で機器全体の形か IF の下の形か（どちらも読み、機器全体の形で書きます）
- QX の `hmac-md5`（OSPF）が、別メーカーの MD5 認証と同じ動きか（別メーカーへは止めています）、`apply preferred-value` と Cisco の weight が同じ扱いであること（どちらも、その機器の中だけで効く、いちばん先に比べる値として対応させました）
- 短い IF 名（`GE`・`XGE`・`BAGG`）が、表示コマンドのどこに出るか。端末ログで省略したコマンド（`dis cu` など）が、どこまで短くできるか
- QX シリーズの中の、機種ごとの違い（L2 だけの機種にない行、ポートの数、`port link-mode` の有無）。機種の定義（`models.yaml`）は、下の「機種の定義」の 2 つの形だけです
- 機種の定義の、**ポートの番号の付け方（GE の続きの番号が 10GE に付くこと）**。資料の文では確かめていません（インスタレーションマニュアルを読めていません。コマンドマニュアルの例の `Ten-GigabitEthernet1/0/49` からの読み取りです）。ポートの数は、製品のページで確かめています
- L3 の LAG（`Route-Aggregation`）の書き方（読んだコマンドマニュアルに、この IF を作る行がありません）
- **IPv6 のリストを IF に当てたとき（`packet-filter ipv6`）は、「残りをすべて通す」「残りをすべて止める」行を足しません**（IPv4 のリストだけです）。どの `rule` にも当たらない IPv6 の通信の扱いは、表の決まり（捨てる）と機器（上の読み方では通す）で違ったままになります。IPv6 のリストを IF に当てている機器は、リストの最後の行を見てください
- `ntp-service enable`・`dhcp enable`・`dhcp select relay` がない機器の NTP サーバ・DHCP プール・DHCP 中継先も、表に入ります（表に「機能そのものの入り切り」の列がありません）。生成では、サーバ・プール・中継先があればこの 3 つの行を書くので、**機器で止めてあった機能が、生成したコンフィグでは働きます**。止めたままにするなら、表の行を消してください
- どの IF からも機器からも指されていない `policy-based-route` は、生成で `route-policy` になります（表に、方針の種類の列がありません）。条件の ACL は `if-match ip address acl`、ネクストホップは `apply ip-address next-hop` として書かれます
- ACL の deny の行が、QoS の条件・ポリシールーティングの条件でも「条件に合う」と扱われること（上の「別メーカーと組むとき」の表）について、パックは取り込み・生成のどちらでも ACL の中身を変えません（IF のフィルタと兼ねるリストを止めるだけです）

## 2026-12-01 に確かめ直したこと

公開のコマンドマニュアル（QX-S5600G の英語の Command References 1.27 版、QX-S5300G のコマンドマニュアル 1.10 版、QX-S3800 のコマンドマニュアル 1.7 版）とオペレーションマニュアル（QX-S5600G 1.27 版）、マニュアル訂正資料（QX-S5600G 10.0 版。コマンドマニュアル・オペレーションマニュアルへの訂正はなし）で読んだ行です。

| 行 | 資料の文 | パックで変えたこと |
|---|---|---|
| `ipv6 nd ra halt` | 既定「An interface is suppressed from sending RA messages.」 | 上の表の「RA を送る」が空のとき、を書き直しました（読み方・書き方は同じ） |
| `ip community-list` | basic の番号は 1〜99、advanced の番号は 100〜199 | 番号で basic・advanced を決めます（前は、値の形で見分けていました） |
| `if-match ip { address \| next-hop \| route-source } { acl ipv4-acl-number \| prefix-list prefix-list-name }` | ACL は番号だけ（address は 2000〜3999） | 番号でない行は読まず、生成は名前の ACL で止まります |
| `if-match`（traffic class view）の `acl` | 「The ACL is used for classification only and the permit/deny actions in ACL rules are ignored.」 | IF のフィルタと兼ねる ACL に「残り」の行を足しません |
| ポリシーベースルーティングの `if-match acl` | オペレーションマニュアル「permitあるいはdenyアクションと、ACLのタイムレンジは適用されません」 | 同上 |
| `vpn-target` | 「The both keyword is also used when you do not specify any of the following keywords」 | 向きの語がない行を both として読みます |
| `peer enable`（BGP） | Version 7 の既定「BGP cannot exchange routing information with a peer or peer group.」。前の世代（QX-S3800）は `default ipv4-unicast`・`peer enable` とも既定で有効 | 前の世代の IPv4 のネイバーを、`enable` がなくても有効として読みます |
| `packet-filter` | 既定の動作（どの rule にも当たらない通信）を言い切る文と、既定を deny に変える行は、今回も見つかりませんでした | 変えていません（上の「IF に当てた ACL」のとおり、機器で 1 度確かめてください） |

## 機種の定義（`models.yaml`。別紙 B 6 章）

「新旧対照表（機器）」の「新機種」に下の ID を書くと、新旧対照表（ポート）の新 IF 名の案を、機種のポートの並びから作ります（旧機器のポートと同じ名前のポートがあれば、その名前のまま。なければ、空いているポートに名前の順に。止めてあるポートは `-`。VLAN の IF は `Vlan-interface<VLAN 番号>`、LAG の IF は `Bridge-Aggregation<番号>`、ループバックは `LoopBack<番号>`）。ID は製品の名前ではなく、ポートの並びを言う名前です（数字はポートの数）。

| ID | ポート |
|---|---|
| `qx-24ge-4xge` | `GigabitEthernet1/0/1`〜`24`、`Ten-GigabitEthernet1/0/25`〜`28` |
| `qx-48ge-4xge` | `GigabitEthernet1/0/1`〜`48`、`Ten-GigabitEthernet1/0/49`〜`52` |

- 根拠: ポートの数は、製品のページ（上の「参照した資料」）。**ポートの番号の付け方は、資料の文では確かめていません**（上の「確かめていないこと」）。案は人が見て直す前提のものです
- 同じ名前のポートがない旧機器のポート（`TenGigabitEthernet1/1/1` など）は、空いているポートに名前の順に割り当てます（GE のポートから）。アップリンク（10GE）へつなぐポートは、案を直してください
- 光のポートを別に持つ形、40GE を持つ形、スタックの 2 台目（`GigabitEthernet2/0/…`）は定義していません（案件フォルダのパックに `models.yaml` を置けば足せます）
- 対応していない機能（`unsupported`。G-607）: どちらの機種にも、EIGRP の 3 つの表を書いています（上の「別メーカーと組むとき」の EIGRP の行）。指摘に「OSPF かスタティックで設計し直してください」と付けます（`hint`）。ゾーンのファイアウォール・古い検査（CBAC）の 8 つの表も、どちらの機種の `unsupported` にも書いています（M32）

## シリーズ（`models.yaml` の `series`。仕様書 14.34.8。別紙 B 6.1。2026-12-03）

上の機種の ID はポートの数の形で、シリーズを分けていません。シリーズによって無い機能は、機器の表の「生成先のシリーズ」にシリーズ（`QX-S5600G`・`QX-S5300G`・`QX-S5100G`・`QX-S4200G`。大文字小文字は見ません。「QX-S4200G シリーズ」とも書けます）を書くと止まります（G-607。「どうすればよいか」を添えます）。空のときは止めず、シリーズによっては無い機能を書いたことを機器に 1 件知らせます（G-617。情報）。ほかの名前を書くと「シリーズにありません」で止まります（G-607）。

下の表は、**このパックが書く機能のうち、そのシリーズのコマンドマニュアルに章もコマンドの項も無いもの**だけです（パックが書かない機能〈RIP・PIM など〉は並べていません）。資料は QX-S5600G Series Ethernet Switches Command References 1.27（英語）、QX-S5300G シリーズ コマンドマニュアル 1.10、QX-S5100G シリーズ コマンドマニュアル 1.8、QX-S4200G シリーズ コマンドマニュアル 1.0 です。

| 機能（パックの行） | QX-S5600G | QX-S5300G | QX-S5100G | QX-S4200G | 止める表（列） |
|---|---|---|---|---|---|
| PoE（`poe enable`・`poe max-power`・`poe priority`・`poe pd-policy priority`） | 無い | 無い | ある | ある | スイッチポートの PoE の 3 列 |
| IF 全体の出力の帯域の上限（`qos lr outbound`） | ある | ある | ある | **無い**（`qos lr inbound` だけ） | QoS の適用の「IF 全体を絞る速さ」 |
| NTP の親（`ntp-service refclock-master`） | ある | ある | ある | 無い | 機器の「NTP の親として動く階層」 |
| OSPF・OSPFv3 | ある | 無い | ある | 無い | OSPF・OSPFv3 の表 |
| BGP | ある | 無い | 無い | 無い | BGP の表 |
| VRRP | ある | 無い | ある | 無い | 冗長化（VRRP・HSRP）、IPv6 の冗長化 |
| ポリシールーティング（`policy-based-route`） | ある | 無い | ある | 無い | IF の「ポリシールーティング」、機器の「機器自身の通信のポリシールーティング」 |
| 経路の方針（`route-policy`）・プレフィックスリスト | ある | 無い | ある | ある | 経路制御の方針・プレフィックスリストの表 |
| 経路の方針の BGP の条件・値（AS パス・コミュニティ・ローカルプリファレンス・オリジン・重み）、AS パス・コミュニティのリスト | ある | 無い | 無い | 無い | 経路制御の方針の該当の列、AS パス・コミュニティのリストの表 |
| VPN インスタンス（VRF） | ある | 無い | ある | 無い | VRF の表 |
| L3 のポート（`port link-mode route`） | ある | 無い | ある | 無い | スイッチポートのモード routed |

- **4 冊ともあったもの**: 待ち行列ごとの上限 `qos gts queue`・`qos wrr`（待ち行列は 0〜7）、802.1X・MAC アドレス認証・ARP 検査・IP ソースガード、DHCP（サーバ・リレー・スヌーピング）、IPv6 の基本とスタティック経路、BFD、NQA・Track、LLDP・ループ検出・ポートの分離・ミラーリング、`scheduler`
- **確かめていないもの**: PKI（QX-S5100G の PKI の章は「別紙の共通マニュアル（Web 認証コマンドマニュアル）を参照」とだけ書き、QX-S4200G には章が無いが SSL の章が同じ別紙を指します。別紙を読んでいないので、止めていません）。同じシリーズの中の機種の違い（QX-S5100G・QX-S4200G にも PoE の無い機種があります。機種はポートの形で分けているので、PoE の無い機種に PoE の行を書くと、機器が受け付けません）。ここに無いシリーズ（QX-S3800 は Version 7 より前の世代で、生成しません）
- 語だけ出るもの（「無い」と数えた）: QX-S4200G の `ospf` は RBAC の機能の一覧と経路表の表示の例、`if-match as-path` は表示の例、`ntp-service refclock-master` は `display ntp-service status` の説明（「…使用したときに表示されます」）だけ。QX-S5300G の `ip prefix-list` は `display ip routing-table prefix-list` だけ。`bgp` は表示の例とポート番号の名前だけ
- 出典の細目は、開発用の控え（`secretary/m0/cmdref.md`「NEC QX のシリーズ」）にあります


## スイッチ・セキュリティ・サービスの残り（M31。別紙 A 3.32）

仕様書 14.33.5。**M32 で、IP ソースガード・ARP の上限・802.1X・MAC アドレスの認証・L2 の全体設定の残り・固定の MAC アドレス・DHCP のオプションと残りの列を書くようにしました（下の「M32 で書くようにした行」）。** 次の文は M31 のときのものです。この作業では、上の「参照した資料」のコマンドマニュアル（PDF）の置き場所を見つけられず、QX での書き方（PoE・ポートセキュリティの残り・DHCP スヌーピングの残り・ARP 検査・802.1X・NetFlow・オブジェクトグループなど）を確かめていません。そのため次のようにしています。

| 設定 | このパックでは |
|---|---|
| オブジェクトグループを使う ACL の行 | 理由を付けて止まります（グループを外すと許可が広がるため）。グループを行に分けて書いてください |
| ほかの M31 の列・表（スイッチポートの PoE・IP ソースガード・ARP の上限・802.1X、L2 の全体設定の残り、固定の MAC アドレス、DHCP のオプションと残りの列、IP サービス、フローの表） | 書きません（値があれば G-602）。資料で確かめてから、QX の書き方への置き換えを足します |


## 経路・ポリシーの残り（別紙 A 3.31。仕様書 14.33.4。2026-12-02）

Cisco の読める行を増やしたときに足した列（OSPF・BGP の残り、キーチェーン、BFD、冗長化の残り、ポリシールーティングの残りなど）は、今回はコマンドマニュアルで確かめていないので、このパックは書きません（値があれば G-602）。**M32 で、OSPF・BGP・BFD・VRRP・ポリシールーティング・VPN インスタンスの列の多くを書くようにしました（下の「M32 で書くようにした行」）。キーチェーンは今も書きません。**

- **置き換え（adapt.yaml。G-614 で知らせます）**: 回線監視の「正常とみなす条件」ip_routing（Cisco の `track … interface … ip routing`）は、IF の監視（`track … interface …`）として書きます。アドレスのある IF では同じ動きです。見本は `tests/render/routing_rest/`
- **止まるもの（G-601）**: OSPF の IF の認証 key_chain（QX は IF に鍵を書く形だけです。md5 にして鍵番号と鍵を書いてください）


## 機種固有の設定（M32。別紙 A 3.35。仕様書 14.34.3）

表「機種固有の設定」（platform_lines）は、旧機種の書き方のままの行（Cisco のライセンス・冗長・Call Home・スタック・機器あての通信の既定のポリシーなど）です。別メーカーの行は、NEC QX に同じ行が無いので書きません。「書き方のメーカー」が nec_qx の行は、そのまま書きます（2026-12-04。上の「機種固有の行として読む行」）。

- 別メーカーの行はすべて外し、機器ごとに 1 件、行の数と、いちばん上の行のはじめの 10 個を知らせます（G-614。`adapt.yaml` の `plt.adapt.tell`・`plt.adapt.drop`）。同じ働きが要るものは、NEC QX の設定を追加コンフィグに書いてください
- 「機器あての通信の QoS ポリシー（受信）」が `system-cpp-policy`（Catalyst が初めから持つポリシー）のときは、外して知らせます（`plt.adapt.copp`。前は「使われなかった値」（G-602）でした）
- インタフェースの「MOP を使う」「MOP の識別の通知を送る」: NEC QX に MOP はありません。無効は黙って外し、有効は外して知らせます（`plt.adapt.mop`・`plt.adapt.mop.off`）
- 取り込みは、入れる列の無い行を、この表に入れます（上の「機種固有の行として読む行」。前は「読めなかった」でした）

## 経路の残り（2 回目。別紙 A 3.36。仕様書 14.34.4。2026-12-02）

Cisco の読める行を増やしたときに足した表・列（マルチキャスト・IGMP・MSDP・MPLS の残りを含む）は、今回はコマンドマニュアルで確かめていないので、このパックは書きません（値があれば G-602）。見本は `tests/render/routing_rest2_failed/`。

- **止まるもの（G-601。外すと動きが変わるため）**: 回線監視の新しい方法（tcp・udp_echo・udp_jitter・http・dns）とまとめ方（percentage・weight）、「IPv4 の経路を交換する」が無効の BGP ネイバー、backdoor の広告経路
- **置き換え（G-614 で知らせます）**: プレフィックスリストの説明は外します（動きは変わりません）
- **対応していない機能（`unsupported`。G-607）**: EIGRP メトリックの上乗せ、EIGRP 集約経路のメトリック（ほかの EIGRP の表と同じ）

## M32 で書くようにした行（仕様書 14.34.6。別紙 B 12.4.6。2026-12-02）

M31 で Cisco のパックが読めるようにした列のうち、上の 3 つの節（「管理の設定の残り」「スイッチ・セキュリティ・サービスの残り」「経路・ポリシーの残り」）で書かなかったものを、コマンドマニュアル（QX-S5600G の英語の Command References 1.27 版。PDF をテキストにした原文）の構文の行・既定・値の範囲で 1 つずつ確かめ、同じことが書けるものをテンプレートで書き、取り込みでも読むようにしました。出典（章とコマンドの項）は `secretary/m0/cmdref.md` の「NEC QX の書き方（M32）」です。試験は `tests/render/m32_mgmt`・`m32_l2`・`m32_l3`（QX → 表 → QX の往復）、`tests/render/m32_adapt`（別メーカーの値の置き換え）、`tests/import/m32`（取り込み）、`internal/ops/testdata/qx/sw-c61.txt`（Cisco → QX の書き換え）。

### 書く（テンプレート `mgmt_m32.j2`・`l2_more.j2`・`if_m32.j2`・`ospf_m32.j2`・`ospf_area_m32.j2`・`bgp_m32.j2`・`bgp_af_m32.j2` と、今のテンプレートに足した行）

| 列 | QX の行 |
|---|---|
| 夏時間の名前・決まり | `clock summer-time <名前> <時刻> <月> <週> <曜日> <時刻> <月> <週> <曜日> <足す時間>`（毎年の決まりの形だけ。表の決まりは別メーカーの書き方 `recurring 週 曜日 月 時:分 …` のまま持ち、置き換えで「第 1 週」を 1 に、足す 60 分を省く形にそろえます。その年だけの日付の形は止まります） |
| コンソール・遠隔ログインの端末に出すログ | `info-center source default console\|monitor level <重要度>`、`off` は `… deny` |
| コンソールでログと入力を分ける | `info-center synchronous`（機器に 1 つ。遠隔ログインの「ログと入力を分ける」も、この行にまとめて知らせます〈G-614〉） |
| SSH の応答を待つ時間・認証をやり直せる回数 | `ssh server authentication-timeout <秒>`・`ssh server authentication-retries <回>`（0 回は書けないので止まります） |
| SCP でファイルを受ける、FTP・TFTP の送信元 IF | `scp server enable`、`ftp client source interface <IF>`、`tftp client source interface <IF>` |
| NTP の親として動く階層 | `ntp-service refclock-master <階層>` |
| NTP の接続元の制限（4 つ） | `ntp-service peer\|server\|synchronization\|query acl <番号>`（別メーカーの番号の ACL は、ACL と一緒に QX の番号へ付け替えます。名前の ACL は止まります） |
| RADIUS の送信元 IF | `radius nas-ip <アドレス>`（IF の固定の IPv4 アドレス。取り込みは、そのアドレスを持つ IF に戻します） |
| AAA のサーバ（RADIUS）・サーバグループ | `radius scheme <グループ>` と、その下の `primary\|secondary authentication\|accounting <アドレス> [<ポート>] [key simple\|cipher <鍵>] [vpn-instance <VRF>]`、`timer response-timeout <秒>`（グループに 1 つ）、`nas-ip <アドレス>`（グループの送信元 IF）。ポート 0 の側は書きません |
| AAA の方式 | ISP ドメイン `domain system` の下の `authentication\|authorization\|accounting login\|lan-access <方式>`（方式は `radius-scheme <グループ> [local] [none]`・`local [none]`・`none`）。表の対象は、ログインの認証 = login、許可 = exec、記録 = exec、LAN の利用者の認証・記録 = dot1x、許可 = network |
| AAA を使う | QX は AAA がいつも働くので、行はありません（取り込みは、方式の行があれば有効にします） |
| スイッチポート: リンクの種類、保護ポート | `stp point-to-point force-true\|force-false`、`port-isolate enable group 1`（機器に `port-isolate group 1`） |
| ARP 検査 | VLAN の下の `arp detection enable`（範囲は 1 つずつに広げ、VLAN の表に無い VLAN は行を足して知らせます）、`arp detection validate …`、ポートの `arp detection trust`・`arp rate-limit <毎秒>`・`undo arp rate-limit`（上限なし） |
| IP ソースガード | `ip verify source ip-address [mac-address]`（ポートだけ） |
| 802.1X | 機器の `dot1x`、ポートの `dot1x`・`dot1x port-control authorized-force\|unauthorized-force`・`dot1x port-method portbased\|macbased`（single_host は `macbased` と `dot1x max-user 1`。multi_domain は止まります）・`dot1x re-authenticate`・`dot1x timer reauth-period <秒>`。要求を送り直す間隔と回数は機器に 1 つ（`dot1x timer tx-period <秒>`・`dot1x retry <回>`。ポートで違えば止まります） |
| MAC アドレスの認証 | 機器とポートの `mac-authentication`（`eap` は止まります） |
| LLDP | `lldp global enable`、`lldp timer tx-interval`・`lldp timer reinit-delay`、保持時間は `lldp hold-multiplier <倍>`（送信間隔の 2〜10 倍で割り切れないときは止まります）、IF の `lldp admin-status txrx\|tx\|rx\|disable` |
| LAG | `link-aggregation global load-sharing mode …`、ポートの `link-aggregation port-priority <数>` |
| MAC アドレスの表 | `mac-address static <MAC> interface <ポート> vlan <VLAN>`・`mac-address blackhole <MAC> vlan <VLAN>`、`mac-address timer aging <秒>`・`no-aging`、`mac-address notification mac-move`、スパニングツリーの `stp pathcost-standard dot1t\|dot1d-1998` |
| DHCP | `dhcp server ping packets\|timeout`、プールの `static-bind ip-address <アドレス> mask <マスク> hardware-address\|client-identifier <値>`・`nbns-list`・`netbios-type`・`next-server`（1 つ）・`bootfile-name`・`option <番号> ip-address\|ascii\|hex <値>` |
| OSPF のプロセス | `default cost`、`[undo] rfc1583 compatible`、`stub-router`、`graceful-restart ietf`、`[undo] graceful-restart helper enable`、`vpn-instance-capability simple`、`spf-schedule-interval`・`lsa-generation-interval`（上限は 1〜60 の整数の秒。合わない値は置き換えて知らせます〈G-614〉）、`preference`・`preference ase`、`asbr-summary <アドレス> <長さ> [not-advertise] [tag <数>]` |
| OSPF のエリア | `nssa [default-route-advertise] [no-import-route] [no-summary]`、`default-cost`、`filter prefix-list <名前> import\|export`、`abr-summary … cost <数>`。エリアの認証は、エリアの IF ごとの `ospf authentication-mode` に置き換えます（鍵の無い IF は止まります） |
| OSPF の IF | `ospf bfd enable`（プロセスの「全部の IF で BFD」もこれに置き換え）、`ospf mtu-enable`（MTU を見ないのが QX の既定）、`ospf timer retransmit`、`ospf trans-delay` |
| BFD の IF | `bfd min-transmit-interval`・`bfd min-receive-interval`・`bfd detect-multiplier`・`bfd echo enable`（ひな形は止まります） |
| VRRP | 2 つ目からの仮想アドレス（`vrrp vrid … virtual-ip`）、ミリ秒の広告間隔（`timer advertise <センチ秒>`。版 2 と 10 ミリ秒きざみでない値は止まります） |
| BGP | `compare-different-as-med`、`bestroute compare-med`・`med-confederation`、`graceful-restart`・`graceful-restart timer restart`、`confederation id`・`peer-as`、`peer … bfd`・`substitute-as`・`route-update-interval`、アドレスファミリの `balance ebgp\|ibgp`、`dampening`、`default local-preference`・`default med`、`default-route imported`、`preference <eBGP> <iBGP> <自分>`、`reflector cluster-id`、`aggregate … [as-set] [attribute-policy] [detail-suppressed] [origin-policy] [suppress-policy]`、`peer … allow-as-loop`・`public-as-only`・`reflect-client`・`preferred-value`・`advertise-ext-community`・`as-path-acl`・`route-limit` |
| そのほか | VPN インスタンスの `import route-policy`、IPv6 のスタティック経路の `tag`、ポリシーベースルーティングの `apply next-hop <アドレス> track <番号>` |

### 置き換えて知らせる・外して知らせる（G-614）

- Cisco の、名前のある AAA のサーバは、アドレスを名前にします（QX の RADIUS サーバには名前がありません）。方式の `radius`（全部の RADIUS サーバ）は、サーバグループ `RADIUS-ALL` を作って指します
- 線ごとの AAA のリスト（QX は ISP ドメインに 1 つ）: default と同じか、どの線も使っていないリストは外します。特権への切り替えの方式（`enable`。QX は `super password`）、方式 `if_authenticated`、サーバの「送り直す回数」、コンソールの AAA のリスト・記録の番号の付け方・設定とコンソールの許可は外して知らせます
- 802.1X で EAP を機器が終わらせること（`dot1x authentication-method` の既定は CHAP）を、別メーカーから来たデータに 1 度知らせます（要るなら追加コンフィグに書いてください）。RADIUS のユーザ名は、下の「PoE と RADIUS のユーザ名（2026-12-03）」で書くようにしました
- DHCP スヌーピングの VLAN（QX は全部の VLAN で働きます）、ARP の上限を見る長さ、認証を試す順・優先順（QX は順を決めずに両方を受けます）、認証し直す間隔の server、OSPF のグレースフルリスタートの cisco、BGP の経路の抑制の数（QX は数の組が違います）は外して知らせます
- 既定と同じ値（LLDP の無効、MAC の移動を知らせないこと、BFD のエコーの無効、OSPF の「MTU を見ない」、VRRP の「有効」、802.1X の役 authenticator、「定期的に認証し直す」の無効、「ログと入力を分ける」の無効）は黙って外します

### 止まるもの（G-601。理由を付けて止まります）

- TACACS+（サーバ・グループ・方式・鍵・送信元 IF）: コマンドマニュアルの AAA の章にあるサーバの方式は RADIUS だけです（`display domain` の表示例に HWTACACS の語はありますが、設定するコマンドの項がありません）
- Web の管理の接続元の制限（コマンドマニュアルに Web の管理を開く行が見つかりません）、別メーカーが暗号化した RADIUS の鍵、遠隔ログインが使っていて default と違う AAA のリスト
- 802.1X の役 supplicant、認証の順の webauth、VRRP のグループを止める「有効」の無効、BFD のひな形、そのほか値の範囲が QX と合わないもの（各テンプレートの文）

### まだ書かない列（G-602。値があれば「使われなかった値」として出ます）

| 列 | 理由 |
|---|---|
| 宛先の分からないユニキャスト・マルチキャストを流さない | QX の `unicast-suppression`・`multicast-suppression` は量の上限（ストーム制御）で、流さない設定ではありません |
| VTP で刈り込む VLAN、認証の前も通す（オープン）、認証の数を超えたときの動作 | コマンドマニュアルに当たる行がありません |
| MAC アドレスの変化を知らせる（間隔・控えの数） | QX の `mac-address information` は、ポートごとの有効化と送る前に溜める数で決まり、Cisco の「控えの数」と意味が違います。同じ動きを確かめていないので書きません |
| DHCP スヌーピングの option 82・控えの置き場所、LAG の設定違いを見張る、ポートを止めない原因、IP サービスの残り（DHCP の中継の option 82・NAT の時間・ログの間隔・CoPP など）、フローの 3 表、OSPF・BGP・VRRP・回線監視・トンネルの残りの列（起動のときの最大メトリック、`local-as`、`ttl-security`、キーチェーンなど）、DNS・Web の管理・ログの上限・設定の控え・起動するソフトウェア・SNMP の通知の種類 | この作業では QX の書き方を確かめていません（`peer fake-as` など似た行はあっても、同じ動きかを確かめていないものを含みます） |

## PoE と RADIUS のユーザ名（仕様書 14.34.6 の 2026-12-03 の追加。別紙 B 12.4.6）

PoE の機種へ書き換える場合と、RADIUS サーバが「名前@system」の形を受け付けない場合に備えて足しました。構文は上の「参照した資料」の、PoE の機種があるシリーズ（QX-S5100G・QX-S4200G）のマニュアルの PoE の章と、QX-S5600G のコマンドマニュアルの `user-name-format` です。

### PoE（スイッチポート）

| 列 | QX の行 | 取り込み |
|---|---|---|
| PoE の給電 auto / never | `poe enable` / `undo poe enable`（ポートの既定は有効。auto でも行を書きます。空なら書きません） | 同じ行を読みます。行の無いポートは空（機器の既定） |
| PoE の給電 static | `poe enable` と `poe priority critical`（critical は、保証の電力を取っておき、電力が足りなくても止めない優先度です。Cisco の static〈先に電力を取っておく〉に当たります） | 機器に `poe pd-policy priority` があるときの critical を static として読みます |
| PoE の上限（mW） | `poe max-power <mW>`（1000〜30000 の 100 きざみ。外れたら止まります。給電しないポートでも止まります） | 読みます |
| PoE の優先度 high・low | `poe priority high\|low` | 機器に `poe pd-policy priority` があるときだけ読みます |
| （機器） | 優先度か static のポートがあれば `poe pd-policy priority`（QX の優先度は、この行があるときだけ働きます。既定は無効） | 上の 2 つの読み方に使います |

- **機器に `poe pd-policy priority` が無いとき**、ポートの `poe priority` は働かないので、表の列には入れず、機種固有の設定にそのまま入れます（2026-12-04 から。前は「読めなかった」）。給電しないポート（`undo poe enable`）の critical は、表に入りません
- **外して知らせるもの（G-614）**: 「PoE の使いすぎを止める」「使いすぎを記録だけする」（QX は、上限より多くの電力を求める機器に給電しません。使っている間の超過を見て止める・記録する行は、資料にありません）、「電源が戻ったらすぐ給電する（Fast PoE）」「4 対で給電する」「PoE の見込みの電力」（ポート・機器全体。PoE の章に当たる行がありません。30000 mW を超える給電も資料にありません）。「再起動の間も給電を続ける（Perpetual PoE）」は、QX-S5100G のオペレーションマニュアル 1.7「4.10 無停止給電」のとおり行が無くても `reboot` の間は給電を続けるので、書かずに機器ごとに 1 件知らせます（電源の抜き差し・瞬断、BootMenu でのソフトウェアの更新、PoE のファームウェアの更新のときは止まります。QX-S4200G のオペレーションマニュアル 1.2 の 11.9 にも同じ形の節がありますが、日本語をテキストにできず英字の語だけで確かめました）。static のポートの「PoE の優先度」は critical に含まれるので外して知らせます。無効（false）は黙って外します
- **機種固有の設定に入れる行**（2026-12-04 から。前は「読まない行」）: `poe pd-description`、`poe-profile`・`apply poe-profile`、`poe high-inrush enable`・`poe standard`・`poe track`・`poe utilization-threshold`（上の「機種固有の行として読む行」の PoE）。`poe update` は設定ではないので読みません
- **PoE の無い機種**: `models.yaml` の機種は、ポートの数の形（GE×24・GE×48 など）で分けていて、同じ形に PoE のある機種と無い機種があるため、PoE を `unsupported`（G-607）にしていません。PoE の無い機種や、PoE の無いポート（資料では 10/100/1000BASE-T のポートだけ）に PoE の行を書くと、機器が受け付けません。PoE の列は、PoE のポートにだけ入れてください。PoE の章の無いシリーズ（QX-S5600G・QX-S5300G）は、機器の表の「生成先のシリーズ」に書けば止まります（2026-12-03。「シリーズ」の節）
- 実機では確かめていません。`display current-configuration` に、既定の `poe enable` が出るかどうかも確かめていません（出なければ、そのポートは空として読みます）

### RADIUS のユーザ名

- 列「サーバへ送るユーザ名」（aaa_server_groups.user_name_format）を、`radius scheme` の下の `user-name-format keep-original`（as_entered）・`without-domain`（without_domain）で書きます。with_domain は QX の既定なので書きません
- 取り込みは、`user-name-format` の行があればその値、無いスキームは with_domain（「@ドメイン名」を付ける。QX の既定）にします
- **別メーカーから来たデータで空のときは、as_entered（`keep-original`）にして書き、知らせます（G-614）**。Cisco は入力したとおりの名前を送るので、元の機器と同じ名前がサーバに届きます（NEC IX にも、名前の形を変える行はありません）。`without-domain` にしなかったのは、利用者が「名前@…」と打ったときも元の機器と同じ名前を送るためです（`without-domain` は「@」から後ろを外します）。なお、資料には「EAP で認証する 802.1X の利用者には効かない（名前を変えずに渡す）」とあります


## 古い Catalyst の QoS（M32。別紙 A 3.37。仕様書 14.34.5。2026-12-03）

古い Catalyst の MLS QoS を中立の列にしたもの（スイッチの QoS の対応表・待ち行列・ポート、L2 の全体設定の 2 列）のうち、QX-S5600G のコマンドマニュアル（ACL and QoS の「3. Priority mapping commands」「5. Congestion management commands」）とオペレーションマニュアル（ACL and QoS「4 章 プライオリティマッピング」）で同じことが書けると確かめたものを書き、QX の取り込みでも読みます。QX-S5300G・QX-S3800 のコマンドマニュアルにも同じ行があります。

### 書く（テンプレート `switch_qos.j2`・`if_switch_qos.j2`。規則 `import/69_switch_qos.yaml`・`import/20_interfaces.yaml` の `if.cq.*`）

| 列 | QX の行 |
|---|---|
| 信頼する印 cos・dscp | `qos trust dot1p`・`qos trust dscp` |
| 印の無いフレームの CoS | `qos priority <0〜7>`（信頼しないポートの通信と、印の無い通信に使うポートの優先度） |
| 帯域の比（待ち行列 1〜4） | `qos wrr weight` と `qos wrr <0〜3> group 1 weight <1〜15>`（待ち行列 1〜4 が QX の 0〜3） |
| 待ち行列 1 を優先して送る | `qos wrr 0 group sp` |
| 対応表の out_cos_queue | `qos map-table dot1p-lp` の `import <CoS…> export <待ち行列 - 1>`（ローカル優先度が出力の待ち行列） |
| 対応表の dscp_cos | `qos map-table dscp-dot1p` の `import <DSCP…> export <CoS>` |

- 取り込みは、待ち行列を番号でも名前（be・af1・af2・af3）でも読みます。`qos wrr weight` は値を入れない規則（WRR は QX の既定）

### 置き換えて知らせる（G-614）

- precedence を信頼 → DSCP を信頼（precedence は DSCP の上の 3 ビット）
- すべてのフレームを既定の CoS にする → 信頼を外し、ポートの優先度だけを書く（同じ動き）
- 16 以上の帯域の比 → いちばん大きい比を 15 にした近い比（QX の重みは 1〜15）
- 待ち行列 1 を優先して送るポートの、待ち行列 1 の比 → 外す（元の機器でも使われない）
- 機器ごとに 1 件: QX に当たる設定の無いものを外す — 受信の待ち行列、出力の待ち行列の組（バッファ・捨て始める段）、待ち行列の対応の段、CoS・precedence から DSCP、DSCP の待ち行列の対応（QX は DSCP を信頼するポートでも DSCP → 802.1p → ローカル優先度で待ち行列を選ぶので、dscp_cos と out_cos_queue で同じ待ち行列になるようにする）、上限を超えた DSCP、DSCP の付け替え、受けた DSCP を書き換える、電話がつながっているときだけ信頼する（QX は電話の有無にかかわらず信頼する）、VLAN の IF の QoS を使う
- CoS の待ち行列が 8 つそろっていないとき、足りない CoS は QX の既定になると知らせる
- 「スイッチの QoS を使う」: 有効は黙って外す（QX はいつも働く）。無効は外して知らせる

### 止まるもの（G-601）

- 帯域の比が 16 以上のまま（置き換えの後）、CoS の待ち行列の範囲の外（CoS 0〜7・待ち行列 1〜8）、DSCP → CoS の CoS が 8 以上

### 機種固有の設定に入れる行（2026-12-04 から。前は「読まない行」）

- `qos map-table dscp-dscp`（Cisco の付け替えの表と違い機器に 1 つで、使われ方を確かめていない。下の行ごと）、`qos sp`、待ち行列 4〜7 の `qos wrr`、0 以外の待ち行列の `group sp`、`cbs` の付いた `qos gts`、待ち行列 4〜7 の `qos gts`、`qos lr inbound`。列には入れず、機器の書き方のまま入れて書き戻します（上の「機種固有の行として読む行」）


## kron・EEM・証明書の置き場所（別紙 B 12.4.2。2026-12-03）

QX-S5600G のコマンドマニュアル（1.27）の Fundamentals 10 章（`scheduler job`・`command`・`scheduler schedule`・`job`・`time at`・`time once`・`time repeating`・`user-role`）と Security 8 章（PKI）で、2026-12-03 に確かめました。読んだコマンドマニュアル（QX-S5600G・S5300G・S4200G・S5100G）に、Cisco の EEM に当たる仕組み（出来事でコマンドを打つポリシー）はありません。取り込みは `import/72_kron_pki.yaml`、生成は `templates/kron.j2`（節 `kron`）・`pki.j2`（節 `pki`。どちらも `mgmt_m32` の後ろ）、置き換えは `adapt.yaml` の `mg3.*`（計画は `templates/eem_plan.j2`・`kron_plan.j2`・`pki_subject.j2`）。見本は `tests/import/kron_pki`・`tests/render/kron_adapt`・`tests/render/kron_failed`（架空の値）。

| 行 | 表・列 |
|---|---|
| `scheduler job <名前>` の下の `command <番号> <コマンド>` | kron_policies（番号の順に 1・2・3…。書き方のメーカーは nec_qx） |
| `scheduler schedule <名前>` の下の `job <名前>`（並べられる） | kron_occurrences の名前・打つコマンドの名前 |
| `time repeating at <時>:<分> [month-date <日> \| week-day <曜日>]` / `time once at …` | 時刻の決まり `at <時>:<分 2 桁>[ <日> \| <曜日>]`、recurring / oneshot |
| `time repeating interval <[時:]分>` / `time once delay <[時:]分>` | 時刻の決まり `in <時>:<分 2 桁>`、recurring / oneshot |
| `pki domain <名前>` の下の `certificate request url <URL>`・`certificate request entity <名前>`・`public-key rsa general name <鍵> [length <長さ>]`・`undo crl check enable`（`crl check enable`） | pki_trustpoints（取り方 url と URL・RSA 鍵の名前と長さ・失効の確かめ方。行が無ければ crl〈既定〉） |
| `pki entity <名前>` の下の `common-name`・`organization-unit`・`organization`・`locality`・`state`・`country`・`ip <アドレス>` | ドメインが指すエンティティを、pki_trustpoints の持ち主の名前（`cn=…,ou=…,o=…,l=…,st=…,c=…`）と入れる IP アドレスに |

- **打つコマンド**: Cisco の行は、コマンドマニュアルで同じ表示・操作を確かめたものだけを直します（`write memory`・`write`・`copy running-config startup-config` → `save force`、`show running-config` → `display current-configuration`、`show startup-config` → `display saved-configuration`、`show version` → `display version`、`show clock` → `display clock`、`show interfaces` → `display interface`、`show ip interface brief` → `display ip interface brief`、`show ip interface` → `display ip interface`、`show ip route` → `display ip routing-table`、`show tech-support` → `display diagnostic-information`、`clear counters` → `reset counters interface`）。ジョブはユーザビューで動き、確かめの問いには Y と答えます（`command` の項）。`reload` は止めます（`reboot` が保存の問いに Y と答えることがあり、Cisco と動きが違う）。ほかのコマンドも止めます
- **予定**: 毎日・毎月の日・曜日・間隔・1 回だけ（`time once`）を書きます。年に 1 回（月と日）・起動のとき・日と曜日の両方は止めます。間隔の予定は、NEC QX では書いた時に 1 回目を動かすので知らせます（Cisco は間隔だけ待ってから）。動かすユーザは、スケジュールが持つのが役割（`user-role`）なので外して知らせます。「誤りが出たら止める」も外して知らせます
- **EEM**: NEC IX と同じに、時刻で動く手順と手で動かす手順（`event none`。予定の無いジョブにし、すぐに動かすコマンドが見当たらないので、動かすときはスケジュールを作るよう知らせる）だけを置き換え、ほかの出来事は止めます。`reload` の動作は、上のとおり止まります
- **証明書の置き場所**: 取り方 url は `certificate request url` で書き、認証局の名前（`ca identifier`）を足して取り直すよう知らせます。terminal（貼り付け）は書く行が無いので外して知らせ（`pki import domain <名前> pem ca`）、自分で署名する置き場所は行を外して知らせます。持ち主の名前は cn・ou・o・l・st・c の順にそろえ、並びが変わるときは知らせます（ほかの属性は止めます）。失効の確かめ方: 空・crl は書かず（既定で確かめる）、none は `undo crl check enable`、crl none は crl にして知らせ、ocsp は止めます。シリアル番号を入れる・自動の取り直しは外して知らせ、送信元 IF・VRF・ハッシュ・使い道は G-602 です。鍵の名前は英数字と「-」、長さは 512〜2048 です
- **機種固有の設定に入れる行**（2026-12-04 から。前は「読まない行」）: 曜日を 2 つ以上並べた `week-day`、`month-date last`、`time at <時刻> <日付>`、`time repeating at … interval …`、スケジュールの `user-role`（かたまり `scheduler schedule <名前>`。`time` の行があれば「時刻の決まり」は空のまま）、PKI ドメインの `ca identifier`・`certificate request from`・`certificate request mode`・`certificate request polling`・`crl url`・`public-key rsa` の signature・encryption の形（かたまり `pki domain <名前>`）、ドメインが指さないエンティティ（`pki entity <名前>` のかたまり）
- **確かめていないこと**: `display current-configuration` に出る行の形（時刻の 0 の付け方、`week-day` の大文字小文字、`user-role` が自動で出るか）。実機の出力では確かめていません

## ポートの上限（古い Catalyst の QoS の 2 回目。仕様書 14.34.5。別紙 B 12.4.5。2026-12-03）

古い Catalyst のポートの上限は「ポートの速さの割合」（`srr-queue bandwidth limit <%>`、`srr-queue bandwidth shape <4 つ>` の 1/値）ですが、QX は kbps で書きます（ACL and QoS「4. GTS and rate limit commands」）。書き換えるときに、ポートの速さから kbps にします。

| 表の列 | QX の行 | 取り込み |
|---|---|---|
| QoS の適用（出力）の「IF 全体を絞る速さ（bps）」 | `qos lr outbound cir <kbps>`（前から） | 読みます |
| スイッチの QoS（ポート）の「帯域の上限（待ち行列 1〜4。bps）」 | `qos gts queue <0〜3> cir <kbps>`（データの待ち行列 1〜4 が QX の 0〜3） | 読みます（`cbs` の付いた行と待ち行列 4〜7 は読みません） |

- **ポートの速さの決め方**（この順）: 新しいポートの「速度」が数ならその値 → 「自動交渉で名乗る速度」の最大 → 「上限の元になる速さ（Mbps）」（Cisco の取り込みが、元のポートの種類の最大の速さを入れます。FastEthernet なら 100） → 新しいポートの種類の最大の速さ（GigabitEthernet 1000・Ten-GigabitEthernet 10000・Ethernet 100）。LAG の IF・FortyGigE などは分からないので、書かずに知らせます（kbps を列に直接書けば書けます）
- **換算**: 出力の上限 = 速さ × %、待ち行列の上限 = 速さ ÷ 値（0 は上限なし）。**8 kbps きざみに切り下げます**（上限が元より大きくならない向き。どの機種の範囲にも入る形）。ポートごとに 1 件、値と速さの決め方を知らせます（G-614）。速度が相手と決める（auto）ときは、遅い速さでつながると元より多く通ることも知らせます
- **止まるもの（G-601）**: 換算した値が 1000 kbps より小さいとき（QX-S5600G・QX-S5300G の下限。1000 にすると元より多く通ります）。QX-S5100G・QX-S4200G・QX-S3800（8 kbps から）なら、bps を列に直接書き、元の % ・1/値のセルを空にしてください
- **書かずに知らせるもの**: 新しいポートの速さ以上になる上限（働きません）、待ち行列 1 を優先して送るポートの待ち行列 1 の上限（元の機器でも使われません）。「IF 全体を絞る速さ」に前から値があれば小さい方を書きます
- **機種の違い**: CIR の範囲は QX-S5600G・QX-S5300G が 1000〜、QX-S5100G・QX-S4200G・QX-S3800 が 8〜（8 の倍数）。上は GE 1048576（QX-S3800 は 1000000）、10GE 10485760。**QX-S4200G は `qos lr` が受信の向きしか無い**ので、出力の上限は書けません。機器の表の「生成先のシリーズ」に QX-S4200G と書くと止まります（G-607。上の「シリーズ」）
- **Cisco と動きが違うところ**: Cisco の上限のある待ち行列（shaped mode）は、上限までの帯域が保証され、比（share）を使いません。QX の `qos gts` は上限だけで、その待ち行列の WRR の比はそのまま働くので、混んでいるときは上限まで出ないことがあります。また、Cisco は何も書かないポートで待ち行列 1 を速さの 1/25 に絞りますが（既定）、表には書かれた値しか無いので持っていきません

## 同梱の基本ルール

`rules.yaml` に、NEC の公開のマニュアルにある安全のための記述から作った行のルールがあります（別紙 C 4.7）。使うのは新規コンフィグのチェックだけで、指摘は N-903・N-904 として出ます。止めるときは `project.yaml` の `checks.disable` に ID か `B-*`、重さは `checks.severity` で変えます。

根拠にした資料（NEC のサポートページの QX シリーズの製品マニュアル。2026-12-03 に入手して読みました）:

| 略号 | 資料 |
|---|---|
| CMD | QX-S5600G Series Ethernet Switches Command References（1.28。英語） |
| OPR | QX-S5600G シリーズ Ethernet スイッチ オペレーションマニュアル（1.28） |

| ID | 題名 | 重さ | 見る行 | 根拠 |
|---|---|---|---|---|
| B-301 | コンソール・遠隔ログインの回線に認証がない | 警告 | `line aux …`・`line vty …` の下に `authentication-mode password\|scheme` が無ければ（既定は none で、表示されません） | CMD Fundamentals 3.1.1 `authentication-mode`（「To improve device security, use the password or scheme authentication mode」）、OPR はじめに 3 章・5.1.2 |
| B-302 | 回線の認証を止めている | エラー | `line …` の下の `authentication-mode none` | OPR はじめに 5.1.2（「None — 認証なし。このモードはセキュリティの保護がありません」） |
| B-303 | ISP ドメインのログインの認証が「認証なし」 | エラー | `domain …` の下の `authentication login none`・`authentication default none` | OPR セキュリティ 1 章 AAA の「AAA 認証方式」（「セキュリティのため、この方式を使用しないでください」）、CMD Security 1.1.9 `authentication login` |
| B-304 | ISP ドメインのログインの認証の控えに「認証なし」がある | 警告 | `domain …` の下の `authentication login\|default … none`（最後が none） | 同上（控えの none は、前の方式が使えないとき認証しない） |
| B-305 | SSH の版 1 の相手を受け入れている | 警告 | `ssh server compatible-ssh1x enable` | OPR セキュリティ 11.1（「SSH2 は SSH1 よりも性能とセキュリティを向上しています」）、CMD Security 9 章 |
| B-306 | Telnet のサーバが動いている（SSH を使う） | 情報 | `telnet server enable` | OPR セキュリティ 11.1.1（SSH はプレーンテキストのパスワードの乗っ取りなどから守る）、CMD Fundamentals 3.1.28（既定は無効） |

- B-301 は `line class vty` の設定を見ません。回線ごとの設定を書かず、`line class vty` で認証を決めているときは、指摘を確かめて承認するか、止めてください
- B-306 は、資料に「Telnet を使わない」とまでは書かれていないため、情報にしています
- 入れなかったもの: 平文のパスワード（`password simple`）は、資料に「For security purposes, the password specified in plaintext form will be stored in hashed form」とあり、機器が平文のまま持たないため入れていません。Web の管理（`ip http enable`）は、資料に推奨の記述が見つからなかったため入れていません
