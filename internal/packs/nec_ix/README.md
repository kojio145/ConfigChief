# NEC UNIVERGE IX パック（nec_ix）

NEC UNIVERGE IX2000 / IX3000 シリーズの running-config を読み取り、設計データからコンフィグを生成するための決まりです。

- 版: 0.2.0
- 読む行と書く行は、下の「対応一覧」のとおりです。対応一覧にある表は、どれも取り込みと生成の両方ができます。生成した文面は、同じパックで取り込み直して設計データと比べます（往復の確認）
- この機種に機能がなくて書けないもの（L2TPv3、BGP の IPv6、AS パスのリスト、スパニングツリー、LACP など）は、理由を付けて止まるか、外して知らせます（分野ごとの節と「読まない行」）
- **実機の出力では確かめていません**。構文はすべて下の公開資料で確かめたものです。画面に出る順番や字下げの桁数は、資料に決まりが書かれていないため、どの形でも読めるように書いてあります
- **一部を実機で確かめました**（2026-12-03。NEC IX シリーズの 1 機種。資料より古い版のソフトウェア）: 生成の試験の見本（`tests/render/`）を設定モードに流し、機器が弾く行と、機器が保存した文面（`show running-config`）を取り込めるかを調べました。分かったことは下の「実機で確かめたこと」です。ユーザ・SSH・AAA などの管理の行と、この機種に無いポートを使う設定は、まだ確かめていません

この文書の並び: 参照した資料 → 対応一覧（読める行と入る表）→ 取り込みと生成の共通の決まり → 分野ごとの節（読み方の決まり・生成・別メーカーのデータの置き換え）→ 読まない行 → 確かめていないこと → 検証機のログの読み方。

## 参照した資料

NEC の公開ページから 2026-11-14 に入手し、2026-11-20〜21 に同じ版を入手し直して読みました。2026-12-01 に CRM と FD をもう一度入手し（同じ版）、IPsec・QoS・BGP・OSPF・IPv6・内蔵スイッチの取り込み規則とテンプレートを、CRM の構文の行と 1 行ずつ比べました。2026-12-03 にも新しい版を探しましたが、公開されている最新は ver.10.11 対応のままでした（マルチキャストを読み直しました。「経路の残り（2 回目）」の「マルチキャストの 2 回目」）。

| 略号 | 資料の名前 | 版 |
|---|---|---|
| CRM | IX2000/IX3000 シリーズ コマンドリファレンスマニュアル | ソフトウェア ver.10.11 対応、第1.1版（2026年4月） |
| FD | IX2000/IX3000 シリーズ 機能説明書 | ver.10.11 対応、第1.1版（2026年5月） |
| EX | IX2000/IX3000 シリーズ 設定事例集 | ver.10.11 対応、10.11a版（2026年5月） |
| UM | IX2000 シリーズ・IX3000 シリーズ 取扱説明書（2 章・9 章のポートの数と名前）と、NEC 公式 Web のハードウェア仕様のページ。機種の定義（`models.yaml`）に使いました | ver.10.11 対応 |
| WEB | NEC 公式 Web「コンソールでの初期設定」「FAQ」 | 版の表記なし |
| FAQ | NEC 公式 Web の FAQ「VLAN」「ブリッジ」「Ethernet」 | 版の表記なし |

構文は CRM で確かめ、`defaults.yaml` の各行に CRM のページ番号を書いてあります。分野ごとに読んだ所は次のとおりです。

| 分野 | 読んだ所 |
|---|---|
| 機器の基本 | CRM の 2 章（`banner`・`service password-encryption`・`terminal timeout`・`username`）、25 章（`ip name-server`）、26 章（`ntp ip enable`）、32 章（`logging buffered`・`logging subsystem`・`logging timestamp`・`syslog ip source`） |
| インタフェース・VLAN・内蔵スイッチ・ブリッジ | CRM の 2 章（`system interfaces`・`system subinterfaces`）、3 章（デバイスコンフィグモードの全部: `mdi-mdix`・`port … mirror-port`・`port … qos default-priority`・`router-port`・`qos scheduler`、`dot1q min-frame-size`、`encapsulation dot1q`、`bandwidth`、`auto-connect`・`idle-time`・`device` の下の `description`）、6 章（ブリッジの全部）、8 章（`ip tcp adjust-mss`・`ip ufs-cache enable`）、20 章（ループ検出）。FD の 1 章の上限の表、2.6（SW-HUB: ミラー・リンクアグリゲーション）、2.8（ループ検出）、2.9（ブリッジ: タグ VLAN の透過、ポート VLAN どうしのブリッジ）、VLAN の節。EX の VLAN・ブリッジ・内蔵スイッチの章。FAQ「VLAN」「ブリッジ」「Ethernet」 |
| スタティックルート・OSPF・BGP・VRF | CRM の 8 章（`ip route`。p.8-11〜8-14）、10 章（OSPF の `area … virtual-link`・`distance`・`distribute-list`・`originate-default`、BGP の `aggregate-address`・`default-local-preference`・`distance`・`timers`・`neighbor … advertisement-interval`・`route-reflector-client`、p.10-34、p.10-55〜10-66、ピアグループの節 p.10-68〜10-72）。FD の 2.17（VRF-Lite の設定）、2.22（ルーティングの設定: BGP・ポリシールーティング、「ピアグループ設定」の節 = グループを使った設定と、ネイバーごとに書いた設定を「同等」として並べた例） |
| 経路制御の方針（ルートマップ・ポリシールーティング） | CRM の 9 章（`ipv6 policy route-map`・`ipv6 local policy route-map`）、23 章「高度な経路制御編」（`ip prefix-list … any`、`match ipv6 address`・`set ipv6 next-hop`・`set community … delete`） |
| アクセスリスト・NAT・回線監視・DHCP | CRM の 8 章（NAT・NAPT・DHCP）、13 章（`ip filter`）、17 章（ネットワークモニタ）、24 章（アクセスリスト。`ip access-list` の SEQUENCE）。FD の 2.28（ネットワークモニタ: 複数のイベントの動き）、2.30（パケットフィルタ: 複数のリストの評価の順）。EX（GRE・ESP のプロトコル番号の記述） |
| QoS・PPPoE | CRM の 7 章（PPP・PPPoE。`authentication request`・`pppoe server`）、14 章（QoS）。FD の 2.12.3（PPPoE サーバの設定） |
| トンネル・EtherIP | CRM の 12 章（`tunnel mode`・`tunnel df-bit`）。FD の 2.10（Ether over IP。2.10.1 EtherIP 機能）。EX の EtherIP の例（IKEv1・IKEv2） |
| IPsec・IKE | CRM の 13 章（p.13-24〜13-33 の `ipsec autokey-map`・`ipsec dynamic-map`・`ipsec local-id`・`ipsec policy`・`ipsec remote-id`、`ipsec anti-replay`、p.13-42 の `ike policy`、`ike local-id`、p.13-56〜13-66 の IKEv2 のプロファイルの行、`ikev2 authentication`）と NHRP の章。FD の 2.17（VRF-Lite: 対応する機能の表と多対地 IPsec 構成）、2.35（IPsec の設定。2.35.1 の「不定アドレス宛フェーズ 2 開始機構」、2.35.2 の「(b) 物理インタフェースを使用する場合」、2.35.6「トランスポートモード」）、2.38（IKEv2）、2.39（ダイナミック VPN）。EX の IPsec の章（トランスポートモードの例、`ipsec dynamic-map … ike <ポリシー>`・`ike-binding` の例） |
| L2TP | CRM の 7 章（PPP・PPPoE）、12 章（トンネル・L2TP。`l2tp password`）、13 章（`url-list`）。FD の 2.36（L2TP LNS 機能。2.36.4 L2TP LNS/IPsec の基本設定）、2.37（L2TP LAC 機能。2.37.3 L2TP LAC および PPPoE サーバ機能の基本設定）、対応していない機能の一覧（「L2TPv3 は対応しておりません」） |
| IPv6 | 「IPv6」の節に書いてあります |
| IPv6 の宛先・回線監視・RIP | CRM の 10 章（RIP・RIPng、OSPFv3 のコマンド一覧）、16 章（`vrrp <番号> ipv6`）、17 章（`event … ipv6 unreach-host`・`ipv6 unreach-route`）、22 章（`snmp-agent ipv6 …`）、23 章（`match ipv6 next-hop prefix-list`）、25 章（`ipv6 name-server`）、26 章（`ntp server`）、32 章（`syslog ipv6 host`・`syslog ipv6 source`）、12 章（`tunnel mode map-e`）。FD の 2.33.10（MAP-E の設定） |
| VRRP の版 3（IPv6 の VRRP） | CRM の 16 章（p.16-3〜16-5: `vrrp <番号> ipv6`（リンクローカルが 1 つ以上要る・複数書ける）、`vrrp <番号> timers advertisement [csec] <間隔>`（版 3 は 30 秒まで）、`vrrp <番号> authentication`（版 2 のときだけ有効））、17 章（p.17-4 の `action … ip decrement-vrrp-priority`）。FD の 2.27（2.27.1 基本設定: 「IPv4、IPv6 を含め、装置内で同じ VRID を使用することはできません」、「IPv4 と IPv6 の動作差分」の表: IPv4 は版 2（RFC 2338）・IPv6 は版 3（RFC 5798）・「VRRPv3 の IPv4 には対応していません」・IPv6 に認証はない、設定例、2.27.6 タイマ設定）。2026-11-21 に読みました |

端末ログの形（プロンプトとページ送りの跡）だけは、資料の本文を読めていません。NEC の公式 Web の FAQ とトラブルシューティングのページを開こうとしましたが取得できず（2026-11-14）、検索結果に出た要約で見ただけです（「確かめていないこと」）。

## 確かめた機種と版

- 実機: NEC IX シリーズの 1 機種（資料より古い版。2026-12-03 に、生成の見本が受け付けられるかだけを確かめた）
- 資料: ソフトウェア ver.10.11 のマニュアル。これより古い版で書き方が違うコマンドは、確かめていません

## 別メーカーと組むとき・書き換えるときに効く、この機種の動き

チェックの指摘と直し方は、メーカーの名前を出さずに書いてあります。メーカーごとの話は、ここにまとめます（資料で確かめたことだけ。くわしくは各節）。

| 話 | この機種では | 関わるチェック |
|---|---|---|
| 「RA を送る」が空のとき | 何も書きません。この機種は、`ipv6 nd ra enable` を書いた IF だけが RA を送ります（CRM p.9-12 の `ipv6 nd ra enable` の「デフォルト値」は「無効」。2026-12-01 に読みました）。空のままだと RA を送りません。何も書かなくても RA を送るメーカーから書き換えると RA が止まるので、空のままにせず send か off を書いてください | V-269 |
| L2TP（LNS）の「受け口の IF」 | 同時につなぐ数だけトンネル IF を書きます（同じ PPP プロファイルを指すトンネル IF の並び。FD 2.36、「L2TP」の節） | V-241 |
| VRRP の版（IPv4） | IPv4 の VRRP は版 2、IPv6 の VRRP は版 3 です（FD 2.27 の「IPv4 と IPv6 の動作差分」: 「VRRPv3 の IPv4 には対応していません」）。機器の「VRRP の版（IPv4）」が 3 でも、IPv4 のグループは版 2 で書いて知らせます（G-614）。同じグループの相手が版 3 の機器なら、相手の側で版 2 とも話す設定にします | V-291・X-405 |
| ネイバーの「コミュニティを送る」 | 当たる行がないので書きません（コミュニティが相手に届くかどうかは、機器で確かめてください。「経路制御の方針」の節） | X-362 |
| L2 延伸（L2TPv3） | この機器にありません（FD の対応していない機能の一覧）。行があれば、理由を付けて止まります。L2 をつなぐのは EtherIP です | X-371 |
| IPv6 の BGP | 書けません（BGP のアドレスファミリは IPv4 だけです。「IPv6」の節の「書けないもの」）。行があれば、理由を付けて止まります | X-398 |
| EIGRP | この機器にありません（FD 1 章の「ルーティングプロトコル」の一覧はスタティック・RIP/RIPv2・RIPng・OSPFv2・OSPFv3・BGP4・ポリシールーティングだけで、CRM・FD に EIGRP の語がありません。2026-12-02 に読みました）。EIGRP の表に行があれば、機種が分かればエラー（G-607。全部の機種の `models.yaml` の `unsupported`）、分からなければ理由を付けて止まります。どちらも「OSPF かスタティックで設計し直してください」と案内します。パックは書き換えません（別の経路制御にするのは設計の判断です） | V-293 |
| ゾーンのファイアウォール・古い検査（Cisco の Zone-Based Policy Firewall と CBAC。別紙 A 3.33） | この機器にありません（CRM に、ゾーンを作る・IF をゾーンに入れる・ゾーンの組にポリシーを当てるコマンドがありません）。パックが、IF のフィルタ（`ip filter`）・ACL・動的フィルタ（`ip access-list dynamic <名前> access <ACL>`）・動的フィルタの時間（`ip access-list dynamic timer`）に**置き換えて書きます**。通る通信が Cisco より広がる所は作りません。狭くなる所・確かめられない所は知らせ（G-614）、書けない形は理由を付けて止まります（G-601）。詳しくは「ゾーンのファイアウォール（置き換え）」の節 | V-340〜V-345 |

## 対応一覧

このパックが読む行と、その値が入る表です。ここにある表は、生成もできます（書き方は分野ごとの節）。VLAN・内蔵スイッチ・ブリッジの行は「VLAN とスイッチ」の節、IPv6 の行は「IPv6」の節、ルートマップ・BGP・OSPF の細かい行は「経路制御・BGP・OSPF の残り」の節に表があります。

### 機器の基本

| 分野 | 読める行 | 入る表 |
|---|---|---|
| 機器全体 | `hostname`、`timezone`、`ip name-server <アドレス>`、`ip name-server vrf <VRF> <アドレス>`（CRM 25 章）、`snmp-agent location` / `contact` | devices（DNS サーバの VRF は「DNS サーバの VRF」） |
| 機器内のログ | `logging buffered [<バイト>] [cyclic\|one-time]`（CRM p.32-17） | devices の「機器内にログを溜める」「機器内ログの大きさ」「機器内ログがいっぱいのとき」 |
| ログの重要度 | `logging subsystem all <重要度>`、`logging subsystem <対象> <重要度>`（重要度は debug・info・notice・warn・error。CRM 32 章） | devices の「ログに残す重要度」、log_subsystems |
| 時刻の付け方 | `logging timestamp timeofday\|uptime\|datetime`（CRM p.32-20。timeofday は `time`） | devices の「ログの時刻の付け方」 |
| パスワードの暗号化 | `service password-encryption`（CRM p.2-5） | devices の「パスワードを暗号化して保存」 |
| 機能の入り切り | `ip ufs-cache enable`（CRM p.8-17）、`ipv6 ufs-cache enable`（CRM p.9-19）、`ntp ip enable`（CRM p.26-3） | devices の「転送のキャッシュ」「転送のキャッシュ（IPv6）」「NTP サーバとして動く」 |
| ユーザ | `username <名前> password hash <値> [administrator\|operator\|monitor]`、`username <名前> password plain [0\|1] <値> [administrator\|operator\|monitor]`（入力の形。CRM p.2-12。生成した文面を読み直すためのものです） | users |
| リモート接続 | `telnet-server ip enable`、`ssh-server ip enable`、`telnet-server ip access-list <名前>`・`ssh-server ip access-list <名前>`（別々のリストでも）、`terminal timeout <分>` | remote_access（リストは acl。Telnet と SSH で違えば acl_telnet・acl_ssh） |
| NTP | `ntp [vrf <VRF>] server <アドレス> [retry <回数>] [version <版>] [timeout <秒>] [source <IF>] [priority <数>]`（CRM p.26-5。IPv6 のアドレスは VRF なしの形だけ）、`ntp source <IF>` | ntp_servers（retry・version・timeout・priority は「問い合わせのやり直し回数」「NTP の版」「応答を待つ時間（秒）」「優先度」） |
| IF の下の UFS キャッシュ（仕様書 14.43） | IF の下の `ip ufs-cache hash｜timeout …`・`ipv6 ufs-cache …`（CRM の実行モードはインタフェースコンフィグモード） | platform_lines（IF 名付き） |
| 機種固有の行（仕様書 14.41） | `ntp server dhcpv6 […]`・`ntp retry <回数>`（CRM p.26-4〜26-5）、`ip ufs-cache hash｜max-entries <数>`・`ip ufs-cache timeout tcp｜udp｜others <秒>`（CRM p.8-16〜8-17）と `ipv6 ufs-cache …` の同じ 3 つ（CRM p.9-20）、`ip max-route <数>｜unlimited`（CRM p.8-11）・`ipv6 max-route …`（CRM p.9-7〜9-8）、`[no] ipsec ike-passthru`（CRM p.13-27）。IF の下の `ikev2 ipsec pre-fragment`（CRM p.13-67） | platform_lines（機器の書き方のまま。「機種固有の設定」の節） |
| AAA（別紙 A 3.29） | `aaa enable`、`aaa authentication login\|ppp\|dot1x <リスト> <方式>…`、`aaa authorization exec\|network <リスト> <方式>…`、`aaa accounting exec\|network\|system <リスト> start-stop\|stop-only <方式>…`（方式は `group radius`・`group <名前>`・`local`・`local-case`・`none`。CRM 21 章）、`terminal authentication <リスト>`（CRM p.2-9）、`ssh-server`／`telnet-server authentication <リスト>`（CRM 32 章。default は空のまま） | aaa_methods、devices の「AAA を使う」「コンソールの AAA のリスト」、remote_access の「AAA のリスト」 |
| RADIUS | `radius host ip <アドレス> [acct-port] [auth-port] [retransmit] [source <IF>] [timeout] key 0\|1 <鍵>`（CRM p.21-19。鍵 1 は暗号化した形で `1 <値>` のまま）、`aaa group server radius <名前> ip <アドレス>`（CRM p.21-14） | aaa_servers（名前はアドレス）、aaa_server_groups、devices の「RADIUS の送信元 IF」 |
| 管理の残り | `ntp master [<階層>]`（CRM 26 章）、`syslog id hostname`（CRM 32 章）、`http-server ip enable`（CRM 27 章） | devices の「NTP の親として動く階層」「ログに付ける送り元の名前」「Web の管理（HTTP）」 |
| syslog | `syslog [vrf <VRF>] ip host <アドレス>`、`syslog facility <名前>`、`syslog [vrf <VRF>] ip source <アドレス>`（CRM p.32-26） | syslog_servers（送信元は、そのアドレスを持つ IF の名前を「送信元 IF」に） |
| IPv6 の宛先 | `ipv6 name-server <アドレス>`、`syslog ipv6 host <アドレス>`・`syslog ipv6 source <アドレス>`、`snmp-agent ipv6 enable`・`snmp-agent ipv6 community <名前> [ro\|rw]`・`snmp-agent ipv6 host <アドレス> <コミュニティ> [version 1\|2]`・`snmp-agent ipv6 trap-source <IF>` | devices（DNS サーバ）、syslog_servers、snmp_communities、snmp_hosts |
| SNMP | `snmp-agent ip enable`、`snmp-agent ip community <名前> [<リスト>] [ro\|rw]`、`snmp-agent ip host <アドレス> <コミュニティ> [version <1\|2>]`、`snmp-agent ip trap-source <IF>` | snmp_communities、snmp_hosts |

### インタフェースと L2

| 分野 | 読める行 | 入る表 |
|---|---|---|
| ポート | `device <名前>` の下の `speed`、`duplex`、`description <文>`、`shutdown`（CRM 3 章） | interfaces（ポートの行 `<名前>`。説明は「ポートの説明」、`shutdown` は「有効」の無効。「ポートと基本 IF」の節） |
| インタフェース | `description`、`ip address <アドレス>/<長さ> [secondary]`、`ip address dhcp` / `ipcp`、`ip unnumbered <IF>`、`no ip address`、`ipv6 address`、`shutdown` / `no shutdown`、`ip vrf forwarding`、`encapsulation dot1q <番号>`、`ip mtu`、`ip tcp adjust-mss <数>\|auto`（CRM p.8-16）、`bandwidth <kbps>`、`ip filter <リスト> <番号> in\|out`（同じ向きに並べた 2 つ目以降も）、`ip proxy-arp`、`ip dhcp-relay server <アドレス>` | interfaces、vrfs |
| VLAN・内蔵スイッチ・LAG・ブリッジ・ポートミラー・ループ検出 | 「VLAN とスイッチ」の節 | switchports、lags、l2_settings、bridge_groups、mirror_sessions、interfaces |

### 経路

| 分野 | 読める行 | 入る表 |
|---|---|---|
| スタティックルート | `ip route [vrf <VRF>] <宛先>/<長さ>\|default <次ホップ>\|<IF> [connected] [metric <数>] [distance <数>] [tag <数>]`、`ip route <宛先> <IF> dhcp`（DHCP でもらったゲートウェイ。next_hop が `dhcp`） | static_routes |
| OSPF | `ip router ospf <番号>` の下の `router-id`、`network <アドレス>/<長さ>\|<IF> area <エリア>`、`area <エリア> stub\|nssa [no-summary]`、`area <エリア> range … advertise\|not-advertise`、`redistribute connected\|static\|rip\|bgp [metric <数>] [metric-type 1\|2] [tag <数>] [route-map <名前>]`、`originate-default [always] [metric <数>]`、`passive-interface <IF>`、`area <エリア>` だけの行（エリアの登録。値はありません）。インタフェースの下の `ip ospf cost` / `priority` / `hello-interval` / `dead-interval` / `network` / `authentication` / `authentication-key` / `message-digest-key`。`distance`・`distribute-list`・`area … virtual-link` などは「経路制御・BGP・OSPF の残り」の節 | ospf_processes、ospf_interfaces、ospf_areas、ospf_ranges、ospf_redistribute、ospf_virtual_links |
| RIP・RIPng | 「RIP と RIPng」の節 | rip_processes、rip_interfaces、rip_redistribute |
| BGP | `router bgp <AS>` の下の `router-id`、`neighbor <アドレス> remote-as` / `update-source` / `description` / `password` / `ebgp-multihop` / `timers` / `shutdown`。`address-family ipv4 unicast` の下の `network`、`redistribute`（`redistribute ospf <番号>` も）、`neighbor <アドレス> distribute-list <名前> in\|out` / `route-map <名前> in\|out` / `next-hop-self` / `send-default`。`router bgp` の下の `vrf <VRF>` のブロック（ネイバーと `address-family ipv4 unicast`）。ピアグループ・`aggregate-address`・`distance` などは「経路制御・BGP・OSPF の残り」の節 | bgp_processes、bgp_neighbors、bgp_networks、bgp_redistribute、bgp_aggregates（VRF のブロックは、それぞれの表の VRF の行） |
| VRRP | `vrrp enable`、インタフェースの下の `vrrp <番号> ip` / `priority` / `preempt` / `timers advertisement <秒>` / `authentication` | fhrp |
| VRRP の版 3（IPv6） | インタフェースの下の `vrrp <番号> ipv6 <アドレス>`（1 つ目のリンクローカルと、グローバルのアドレス）と、同じ番号の `priority` / `preempt` / `no … preempt` / `timers advertisement <秒>` / `timers advertisement csec <センチ秒>` | ipv6_fhrp |
| 経路制御の方針（ルートマップ） | `route-map <名前> permit\|deny <番号>` の下の `match ip address prefix-list <名前>`、`match ip address access-list <名前>`、`match ip next-hop prefix-list <名前>`、`match community <値> … [exact-match]`、`match interface <IF>`、`match metric <数>`、`match tag <数>`、`set local-preference`、`set metric [+\|-]<数>`、`set metric-type type-1\|type-2\|internal`、`set as-path prepend <AS> …`、`set community <値> … [additive]`、`set community none`、`set origin igp\|incomplete`、`set tag`、`set ip next-hop <アドレス>\|self`、`set ip default next-hop <アドレス>`、`set interface <IF>`、`set default interface <IF>`。インタフェースの下の `ip policy route-map <名前>`、`ip local policy route-map <名前>`。IPv6 の条件と動作・`set community … delete` は「経路制御・BGP・OSPF の残り」の節 | route_policies、interfaces の policy_route 列、devices の local_policy_route 列 |

### リスト・NAT・回線監視

| 分野 | 読める行 | 入る表 |
|---|---|---|
| アクセスリスト | `ip access-list <名前> [<番号>] permit\|deny ip\|tcp\|udp\|icmp\|<プロトコルの番号> src … [sport …] dest … [dport …]`。ポートは `eq` / `lt` / `gt` / `neq` と数字 1 つ、`range <開始> <終了>`、`any`。TCP のフラグ（`tcp` の後ろの `established`・`ack`・`fin`・`psh`・`rst`・`syn`・`urg` のどれか 1 つ）、ICMP の `type <番号> [code <番号>]` とメッセージの名前（`echo`・`echo-reply`・`unreachable`・`port-unreachable`・`time-exceeded` など 39 語）、末尾の `tos`・`precedence`・`dscp`・`fragments` | acls、acl_entries（flags・icmp_type・icmp_code・tos・precedence・dscp・src_port・dst_port・protocol） |
| アクセスリストの番号 | `ip access-list <名前> sequence-mode [<間隔>]` と、番号付きの行 | acls（seq_step）、acl_entries（seq） |
| フィルタ | 同じ向きに並べた `ip filter <リスト> <番号> in\|out`、`ipv6 filter …` | interfaces・ipv6_interfaces（acl_in・acl_in_more、acl_out・acl_out_more） |
| 動的フィルタ | `ip access-list dynamic <名前> access <ACL>`（IF の `ip filter` が指す名前）、`ip access-list dynamic timer tcp-syn-timeout\|tcp-fin-timeout\|tcp-idle-time\|udp-idle-time\|dns-timeout\|icmp-timeout <秒>`（1 以上） | acls（種類 stateful・状態を見る通信の ACL）、fw_parameters（種類 device の 6 つの時間） |
| プレフィックスリスト | `ip prefix-list <名前> <番号> permit\|deny <アドレス>/<長さ> [min <数>] [max <数>]`、`ip prefix-list <名前> <番号> permit\|deny any` | prefix_lists |
| NAT | インタフェースの下の `ip napt enable`、`ip napt inside list <リスト>`、`ip napt inside list <リスト> outside <アドレス>`、`ip napt address <アドレス>`、`ip napt static <内側アドレス> <プロトコル> <ポート>`、`ip napt service <名前> <サーバ> <変換後のポート\|none> tcp\|udp <ポート>`、予約されたサービス名だけの形（`ip napt service dns\|http\|https\|snmp\|ssh\|telnet <サーバ>`）、`ip nat enable`、`ip nat static <内側アドレス> <外側アドレス>`、`ip nat static network <内側>/<長さ> <外側>/<長さ>`、`ip nat dynamic list <リスト> pool <名前>` と `ip nat pool <名前> <先頭> <末尾>` | nat_rules（種類 pat_interface・pat_pool・static_port・static・static_network・dynamic_pool） |
| 回線監視 | `watch-group <名前>` の下の `event <番号> [vrf <VRF>] ip unreach-host <宛先> <IF> [<ネクストホップ>] [source <IF>]`（出口の IF は要ります。実機で確かめました。取り込みは、IF の無い行も読みます）、`event <番号> [vrf <VRF>] ip unreach-route <宛先>/<長さ> [<ネクストホップ>\|<IF>]`、`event <番号> interface-down <IF>`、1 つの監視グループに複数の `event`（番号が違うもの、同じ番号で `sub` が違うもの）、`probe-counter variance\|restorer <回数> [percent <率>]`（CRM p.17-21）、`probe-timer variance\|restorer <秒>｜msec <ミリ秒>`（CRM p.17-23）、`probe-timer wait <秒>`・`probe-timer wait msec <ミリ秒>`（応答を待つ時間。CRM p.17-23）、`action <番号> ip shutdown-route <宛先>/<長さ> [<次ホップ>]`、`action <番号> shutdown-interface <IF>`、`action <番号> ip decrement-vrrp-priority <VR 番号> <減らす値>`。`network-monitor <名前> enable`。**ほかの `action` の全種類**（CRM p.17-4〜17-13。`suppress-restoration`・VRF・IF の次ホップの付いた形、スタティックルートの表に無い経路・VRRP の行の無い番号も）、`probe-counter watch`・`probe-size`・`suppress …`（CRM p.17-22〜17-24）、`network-monitor <名前> directed-response｜startup-delay [<秒>]`（CRM p.17-20）、`probe-mode passive｜traffic event <番号> [sub <番号>]`（CRM p.17-22。番号は生成が振る番号に直します。仕様書 14.43）は platform_lines（かたまり `watch-group <名前>`。仕様書 14.41） | tracks（via_if・via_next_hop・vrf、type が icmp・interface・route・list、members・list_rule、restore_interval、timeout、shutdown_ifs、percent は fail_percent・restore_percent、msec は interval_ms・restore_interval_ms）、static_routes の track 列、fhrp（track・track_decrement） |
| 回線監視（IPv6） | `watch-group <名前>` の下の `event <番号> [sub <番号>] ipv6 unreach-host <宛先> <IF> [<ネクストホップ>] [source <アドレス>]`、`event <番号> [sub <番号>] ipv6 unreach-route <宛先>/<長さ> [<ネクストホップ>\|<IF>]` | tracks |

### DHCP・PPPoE・QoS

| 分野 | 読める行 | 入る表 |
|---|---|---|
| DHCP サーバ | `ip dhcp enable`、`ip dhcp profile <名前>` の下の `assignable-range`、`subnet-mask`、`default-gateway`、`dns-server`、`domain-name`、`lease-time <秒>`（どの長さでも）、`lease-time infinite`。`ip dhcp excluded-address <開始> <終了>`、インタフェースの下の `ip dhcp binding <名前>` | dhcp_pools |
| DHCP リレー | `ip dhcp-relay enable` | interfaces の dhcp_relay 列 |
| PPPoE | `ppp profile <名前>` の下の `authentication myname` / `password` / `accept`、`authentication request chap\|pap\|chap-pap`（CRM 7 章）、`lcp echo-interval <秒>`。インタフェースの下の `ppp binding <名前>`、`pppoe service-name <名前>`、`no auto-connect`（CRM p.3-3）、`idle-time <秒>`（CRM p.3-4） | pppoe（「相手も認証する」「通信があるときだけつなぐ」「無通信で切る時間」も） |
| QoS のクラスと条件 | `class-map [match-all\|match-any] <名前>` の下の `match ip access-list <リスト> [cos <数>] [<キュー>]`、`match any [<キュー>]`、`match ipv6 access-list <リスト> [cos <数>] [<キュー>]`、`match input-interface <IF> [<キュー>]`、`match cos <数> [<キュー>]`、`match qos-group <数> [<キュー>]`、`match local-generate-packet [<キュー>]`、`match rtp port <先頭> <幅> [<キュー>]`、`match ngn <トンネル IF> [qos-group <数>] [<キュー>]`。キューは high・medium・normal・low・sub-a〜sub-d。アクセスリストの末尾の `precedence <数>`、`dscp <数>` | qos_classes、qos_class_matches（「CoS」「IPv6 の ACL」「受信 IF」「QoS グループ」「機器自身が出す通信」「RTP のポートの先頭・幅」「NGN のトンネル IF」「キュー」、dscp・precedence）、acl_entries の dscp・precedence 列 |
| QoS のポリシー | `policy-map <名前>` の下の `class <名前>\|class-default\|class-local\|class-dynamic` と、その下の `priority [[mbps] <kbps> [<バースト>]]`、`priority percent <%> [<バースト>]`、`bandwidth [mbps] <kbps>`、`bandwidth percent <%>`、`shape [kbps\|mbps] <bps> [<Bc> [<Be>]]`、`set ip dscp`、`set ip precedence`、`set cos <数>`、`set qos-group <数>`、`set ipv6 dscp <数>`、`set ipv6 precedence <数>`、`queue-limit <数> …`（8 つまで）。インタフェースの下の `service-policy input\|output <名前>`、`service-policy output default-policy-map-ngn`、`traffic-shape rate [kbps\|mbps] <bps> [<Bc> [<Be>]]` | qos_policies（クラス `default`・`local`・`dynamic`、「付ける CoS」「付ける QoS グループ」「付ける DSCP（IPv6）」「付ける precedence（IPv6）」「キューの長さ」）、qos_bindings（「NGN 用の既定のポリシー」も） |

### トンネル・IPsec・L2TP

| 分野 | 読める行 | 入る表 |
|---|---|---|
| トンネル（GRE） | インタフェースの下の `tunnel mode gre`、`tunnel source`、`tunnel destination`、`tunnel key`、`tunnel keepalive [period <秒>] [retries <回数>]` | tunnels |
| L2 延伸（EtherIP） | トンネル IF の下の `tunnel mode ether-ip ip`、`tunnel source`、`tunnel destination`、`bridge-group <番号>`（FD 2.10.1）。IPv6 の網を通る形は `tunnel mode ether-ip ipv6`、`tunnel source`、`tunnel destination <IPv6>` | tunnels（種類 `etherip`。IPv6 の網を通る形は「宛先（IPv6）」）、interfaces の「ブリッジグループ」 |
| IPsec（IKE 版 1・トンネル IF 型） | `ike proposal`、`ike policy <名前> {peer <アドレス>｜peer any｜peer-fqdn-ipv4 <名前>} key <鍵> [key-type char｜hex] [mode …] [<プロポーザル>]`（`key-type` は鍵の前でも読みます）、`ike local-id`・`ike remote-id <ポリシー> keyid｜address｜fqdn｜user-fqdn <値>`、`ike keepalive <ポリシー> <秒> [<回数>]`、`ike nat-traversal [policy <ポリシー>] [keepalive <秒>] [force]`、`ipsec autokey-proposal <名前> [esp-…] [esp-…] [ah-…] [lifetime time <秒>｜lifetime both <秒> <キロバイト>]`、`ipsec autokey-map <名前> <リスト> {peer <アドレス>｜peer-fqdn-ipv4 <名前>} [pfs …] [<プロポーザル>]`、`ipsec dynamic-map <名前> <リスト> [pfs …] [ike｜ike-binding <ポリシー>] [<プロポーザル>]`（ポリシーは、プロポーザルの前でも後ろでも読みます）、`ipsec local-id`・`ipsec remote-id <マップ> <アドレスか、ネットワーク/長さ>`（マップが相手に伝える範囲）。プロポーザルは、カンマで並べた 2 つ目以降も読みます（IKE は 4 つ、IPsec は 8 つまで）。インタフェースの下の `tunnel mode ipsec`、`ipsec policy tunnel <マップ>` | ipsec_tunnels、ipsec_selectors（マップが相手に伝える範囲）、ipsec_proposals（2 番目以降の候補）、tunnels |
| IPsec（IKE 版 2・トンネル IF 型） | `ikev2 authentication psk id fqdn｜keyid｜ipv4｜rfc822-addr <値> key char｜hex <鍵>`、`ikev2 default-profile`・`ikev2 profile <名前>` の下の `local-authentication psk [id …]`、`sa-proposal enc｜integrity｜prf｜dh <値> […]`（値は 1 つでも、空白で並べた 2 つ以上でも）、`sa-lifetime`、`child-proposal enc｜integrity <値> […]`（`child-proposal integrity off` は「ESP ハッシュ」の `none`）、`child-pfs <グループ> […]`、`local-ts`・`remote-ts ipv4 [protocol tcp｜udp] [address <ネットワーク/長さ>] [port <番号> <同じ番号>]`、`child-lifetime`、`dpd [interval <秒>｜off]`、`retransmit count <回数> interval <秒>｜backoff`、`negotiation-direction initiator｜responder｜both`（CRM p.13-60）、`nat-traversal [keepalive <秒>] [force]｜off`、`ipsec-mode tunnel｜transport`。インタフェースの下の `tunnel mode ipsec-ikev2`、`ikev2 binding <プロファイル>`、`ikev2 peer <アドレス>｜any [authentication [psk] [id …]]`、`ikev2 peer-fqdn-ipv4 <名前> […]`、`ikev2 connect-type auto｜trigger`、`ikev2 source-address <アドレスか IF>` と、プロファイルの下と同じ行に `ikev2` を付けた形（`ikev2 dpd interval <秒>` など） | ipsec_tunnels（並べた値は「（追加）」の列）、ipsec_selectors（トラフィックセレクタ）、tunnels |
| IKEv2 の残りの行（仕様書 14.43） | プロファイル・IF の `anti-replay [off]`（CRM p.13-53）、`cert cacert name`・`cert ignore signature｜subject-alt-name｜validity [off]`・`cert mycert name`（p.13-53〜13-55）、`nonce-size`・`outgoing-interface <IF> [<次ホップ>｜auto]`（p.13-60）、`suppress send-delete｜send-rekey`（p.13-65）、`initial-contact [disable]`（p.13-66）、IF の `ikev2 ipsec mtu ignore`（p.13-67） | platform_lines（トンネルごとに IF → プロファイル → 既定のプロファイルの順に選び、トンネル IF の行 `ikev2 …` として） |
| 割り当てのないプロファイル（仕様書 14.43） | どのトンネルにも割り当てていない `ikev2 profile <名前>` と、IKEv2 のトンネルが無い機器の `ikev2 default-profile` | platform_lines（そのまま。プロファイルの行をかたまりにして） |
| IPsec（IKE 版 1・方式 policy） | トンネル IF でないインタフェースの下の `ipsec policy tunnel <マップ> [out]`・`ipsec policy transport <マップ>`。マップ・IKE・プロポーザルの行は上と同じ。マップのリストの行（`ip access-list <名前> [<番号>] permit ip｜udp｜tcp src … [sport eq <番号>] dest … [dport eq <番号>]`）が対象通信 | ipsec_tunnels、ipsec_selectors、ipsec_proposals |
| L2TP を守る IPsec（L2TP/IPsec の受け口） | LNS のトンネル IF の下の `ipsec policy transport <マップ>` が指す `ipsec dynamic-map`、相手が any の `ike policy`、プロポーザル。LNS の行の「IPsec の設定名」が、その IPsec の行を指します | ipsec_tunnels、ipsec_proposals、l2tp_groups（IPsec の設定名） |
| IPsec で守る EtherIP | IKE 版 1: トンネル IF の下の `tunnel mode ether-ip ipsec` と `ipsec policy transport <マップ> with-id-payload`（マップ・IKE・プロポーザルは、トンネル IF 型の版 1 と同じ行）。IKE 版 2: `tunnel mode ether-ip ipsec-ikev2` と、トンネル IF 型の版 2 と同じ `ikev2 …` の行（`ikev2 ipsec-mode transport`） | tunnels（種類 etherip。版 1 は送信元と宛先が空、版 2 は `ikev2 peer`・`ikev2 source-address` が宛先・送信元）、ipsec_tunnels（方式 tunnel_if・IPsec のモード transport） |
| 暗号化して保存した鍵 | `ike policy … key <値> key-type secret 1`（`key-type` は鍵の前でも後ろでも）、`ikev2 authentication psk id … key secret <値>`、`l2tp password secret <値>`（CRM p.12-12） | 鍵・パスワードの列に `secret <値>` の形のまま（別紙 A 3.26）。`key-type secret 0` は平文の鍵 |
| VRF の中の IPsec | トンネル IF の下の `ip vrf forwarding <VRF>` | interfaces の「VRF」（トンネル IF 型の IPsec の「内側」。IPsec の表に列は足していません） |
| L2TP（LNS。リモートアクセスの受け口） | トンネル IF の下の `tunnel mode l2tp-lns ipsec`（古い表示の `tunnel mode l2tp ipsec` も）、`ppp binding <名前>`、`ipsec policy transport <名前>`、`l2tp password plain <値>`、`l2tp session idle-time <秒>`。`ppp profile <名前>` の下の `authentication request chap\|pap\|chap-pap`、`authentication password <接続 ID> <パスワード>`、`ipcp provide-ip-address range <先頭> <末尾>`、`ipcp provide-static-ip-address <接続 ID> <アドレス>`、`ipcp provide-remote-dns <アドレス> [<アドレス>]`、`lcp pfc`、`lcp acfc`、`ipcp ip-compression` | l2tp_groups、l2tp_users |
| L2TP（LAC） | トンネル IF の下の `tunnel mode l2tp-lac ip`、`tunnel destination <アドレス>` / `tunnel destination fqdn <名前>`、`l2tp password plain <値>`、`l2tp session idle-time <秒>`。PPPoE を受ける IF の下の `pppoe l2tp interface <トンネル IF> url-list <名前>`。`url-list <名前> permit domain *<ドメイン>` | l2tp_groups |
| PPPoE を受ける側（LAC の配下） | PPPoE を受ける IF の下の `pppoe server`（CRM p.7-27）と `ppp binding <プロファイル>`、そのプロファイルの `authentication request …`（FD 2.37.3） | l2tp_groups（役割 lac の行）の「利用者の認証」 |

### IPv6

| 分野 | 読める行 | 入る表 |
|---|---|---|
| IPv6（アドレス・RA・DHCPv6・経路・フィルタ・プレフィックスリスト・OSPFv3・IPv6 の網のトンネル） | 「IPv6」の節 | ipv6_interfaces、ipv6_ra_prefixes、ipv6_routes、ipv6_acl_entries、ipv6_prefix_lists、ospfv3_processes、ospfv3_interfaces、ospfv3_areas、tunnels、interfaces |
| IPv6 の MSS と OSPFv3 の再配布の指定 | `ipv6 tcp adjust-mss <数>\|auto`、OSPFv3 の `redistribute connected\|static\|bgp\|rip [metric <数>] [metric-type 1\|2] [tag <数>] [route-map <名前>]` | ipv6_interfaces（tcp_mss）、ospfv3_redistribute |
| DHCPv6 サーバが配るプレフィックス | 「IPv6」の節 | ipv6_interfaces |
| IPv6 のポリシールーティング | 「経路制御・BGP・OSPF の残り」の節 | ipv6_interfaces（policy_route）、devices（local_policy_route_v6） |

## 取り込みの共通の決まり

### この機種ならではの読み方

- **機能ごとに「有効にする行」があります。** `snmp-agent ip enable`、`vrrp enable`、`ip dhcp enable`、`ip dhcp-relay enable`、`network-monitor <名前> enable` がないと、その機能の行は表に入らず「読めなかった」に戻ります
- **名前でつながる設定は、つながった先まで読めたときだけ表に入ります。** `ppp binding` と `ppp profile`、`ip dhcp binding` と `ip dhcp profile`、`ipsec policy tunnel` と `ipsec autokey-map` と `ike policy`（相手のアドレスが同じもの）がその例です。つながらない行は「読めなかった」に戻ります
- **ポートとインタフェースが別のブロックで、表でも別の行です。** `device GigaEthernet1` の速度と二重は、ポートの行 `GigaEthernet1` に入れます。`GigaEthernet1.0` は基本インタフェース、`GigaEthernet1.1` 以降はサブインタフェースです（「ポートと基本 IF」の節）
- **有効・無効の両方が画面に出ます。** `shutdown` も `no shutdown` も読みます。どちらもないポート・サブインタフェース・トンネルは「停止」とみなします（既定が停止のため。CRM p.3-6）。Loopback と Null にはどちらの行も出ないので、「有効」とみなします（「確かめていないこと」を参照）
- そのほかの読み方は、分野ごとの節の「読み方の決まり」にあります

### 変更の投入の書き方（`change`。「ひな形から作る」の今との差）

`pack.yaml` の `change`（別紙 B 2.5）。設定モードへは `configure`、抜けるのは `exit`（グローバルコンフィグモードから動作モードへ）、ブロックを 1 段抜けるのも `exit`（機能説明書 2.1「すべてのモードは、exit コマンドで抜けることができます」）、行を消すのは `no` の形、`no shutdown` ⇄ `shutdown`（コマンドリファレンス）。`end` という命令は資料にないので使わない。

- **確かめていないこと**: 行の全部に `no` を付けた形が通らない命令（引数を省く形しか取らない命令）が残っているか。保存（`write memory`）は付けない

## 端末ログの読み方

端末ソフトのログ（ログインから `show running-config` まで入ったもの）は、設定の部分だけを切り出して読みます。決まりは別紙 B 2.4、書いてある場所は `pack.yaml` の `session` です。

- **プロンプト。** 行の頭の「ホスト名」「かっこに入ったモード（あれば）」「`#` か `>`」です。この機種は設定のモード（`ホスト名(config)#`）で `show running-config` を打ちます
- **設定を表示するコマンド。** `show running-config` と `show startup-config` を、省かずに打った行だけです。短い形は確かめていないので読みません。短い形で取ったログは、全体をコンフィグとして読んだうえで「コマンドの行が見つかりません」と注意を出します
- **ページ送りの跡。** `--More--` です（大文字でも小文字でも読みます）。跡だけの行は「無視（ページ送りの跡）」にし、跡の後ろに設定が続く行は、跡を取り除いて読みます（そのときは注意を出します）
- 同じログにコマンドが何回もあるときは、`show running-config`（動いている設定）のうち最後のものを読みます。後ろに `show startup-config`（保存された設定）があっても、動いている設定を読みます（`pack.yaml` の `saved: true` が、保存された設定のコマンドの印です）。`show startup-config` しかないログは、それを読み、注意を出します
- バナー（`banner exec｜login｜motd`。CRM の 2 章: 文面を何行か打ち、`.` だけの行で終える）が、保存された設定にどんな形で出るかは、資料にありません。そのため、複数行の設定（`blocks`）には書いていません。バナーの文面の中にプロンプトと同じ形で始まる行があるログは、そこで設定が切れます（「終わりの印の行がありません」は、この機種には終わりの印がないので出ません。取り込みの行の一覧で「設定の外」になった行を見てください）

### 値を入れない規則

別紙 B 3.2 で認められている 2 つの場合だけです。IPv6 の 3 つ（`dhcp6.client`・`dhcp6.server`・`ospf3.area`）は「IPv6」の節の「読み方の決まり」にあり、合わせて 8 つです。

| 規則 | 行 | 理由 |
|---|---|---|
| `device` | `device <名前>` | 子の行を持つ入れ物の行 |
| `bgp.af` | `address-family ipv4 [unicast]` | 子の行を持つ入れ物の行 |
| `if.ipv4.none` | `no ip address` | 「ipv4 の列が空」と同じ意味の行 |
| `qos.policy` | `policy-map <名前>` | 子の行を持つ入れ物の行 |
| `ospf.area` | OSPF の下の `area <エリア>` だけの行 | 何も設定していないエリアの登録。行がないのと同じです（`network … area <エリア>` の行が、エリアも登録します。CRM p.10-33 の `network` のノート。`area` は p.10-25）。生成では書きません |

### 読んで、表には入れない語

行は「取り込み済み」になりますが、次の語は入れる列がないため捨てています。生成するときは、決まった値に戻します。IPv6 の行の分は「IPv6」の節にあります。

| 行 | 捨てる語 |
|---|---|
| `ip filter <リスト> <番号> in\|out`、`ipv6 filter …` | 番号（リストの順番だけを持ちます。生成するときは 1、2、3 … と振ります） |
| `ip access-list … sport any`・`dport any` | `sport any`・`dport any`（すべてのポート。ポートの列が空と同じ意味で、生成するときは書きません） |
| `ip napt service <名前> …` | サービスの名前（生成するときは、NAT の行の名前を使います） |
| `watch-group <名前> <番号>`、`event <番号> [sub <番号>] …`、`action <番号> …` | 番号（event の並びと、`sub` で組になっていることだけを持ちます） |
| `redistribute bgp <AS>`（OSPF の下） | AS 番号 |
| `ip prefix-list <名前> <番号> permit\|deny any` | `any` の語（「0.0.0.0/0、上限 32」として入れ、生成するときは `0.0.0.0/0 max 32` と書きます） |
| `ike proposal … authentication pre-shared …` | `authentication pre-shared`（事前共有鍵だけを扱うため） |
| LNS の PPP プロファイルの `lcp pfc`、`lcp acfc`、`ipcp ip-compression` | 行そのもの（入れる列がありません。FD 2.36 が「設定例と同じ設定に」とする 3 行で、生成ではどの LNS のプロファイルにも書きます。PPPoE のプロファイルにあるときは「読めなかった」です） |
| `tunnel mode l2tp ipsec` | 古い表示の形（Ver9.6 まで）。生成は `tunnel mode l2tp-lns ipsec` です |
| `ikev2 peer … authentication psk …`、`ike policy … key-type char` | `authentication psk`・`key-type char`（事前共有鍵・文字の鍵は既定で、ほかの値のときだけ意味を持ちます） |
| `ikev2 profile <名前>`、`ikev2 binding <名前>` | プロファイルの名前（表に列がなく、生成ではパックが決めます。既定のプロファイルに書かれていた値は、生成ではトンネルごとのプロファイルに書きます） |
| `ikev2 ipsec-mode tunnel`・`ipsec-mode tunnel` | 既定の値なので、生成では書きません |
| `username <名前> password plain <モード> <値>` | モード（`0` = 旧方式・`1` = 新方式のハッシュ化。機器はどちらでも値をハッシュにして保存します。生成では付けません） |
| LAC の配下の PPPoE サーバの `ppp binding <プロファイル>` | プロファイルの名前（生成では `<L2TP の名前>-pppoe` にします） |
| PPP プロファイルを結んだ IF の `auto-connect`、`encapsulation pppoe` | 行そのもの（PPPoE の IF が自分ですること・サブ IF の既定です。PPPoE のクライアントでは書かず、PPPoE サーバでは資料の設定例どおりに書きます） |
| `ipsec dynamic-map … ike <ポリシー>`（LNS の受け口・方式 policy のマップ） | `ike <ポリシー>`（IKE のポリシーを指す語。生成では、トンネル IF 型の行にだけ `ike` を書き、方式 policy の行はメーカーの設定例どおり書きません。「この IKE の相手だけに使う」が有効なら `ike-binding` を書きます） |
| `ipsec policy tunnel <マップ> out` | `out`（省いたときと同じ向き。生成では付けます） |
| マップのリストの名前、`ip access-list <名前> <番号> …` の名前 | リストの名前（表に列がなく、生成では `sec-<数>`・`sec-p<数>` にします） |
| `local-ts ipv4 protocol 6｜17 …` | 番号で書いたプロトコル（生成では `tcp`・`udp` と書きます） |

### 「無視」にする行

`ignore.yaml` にあるのは、画面の表示だけの行です（`Current configuration : … bytes` など 3 種類）。インタフェースの下の `service-policy enable` は、生成のときにパックが書く行なので「無視（パックが書く）」にします（別紙 A 3.18）。`ipv6 dhcp enable` も同じ扱いです（「IPv6」の節）。`!` で始まる行は区切りとして数えます。

## コンフィグの生成（共通の決まり）

対応一覧の表からコンフィグを生成します。生成した文面は、同じパックで取り込み直して設計データと比べます（往復の確認）。分野ごとの書き方は、それぞれの節の「生成」にあります。生成の見本は `tests/render` にあります（名前に `_adapt`・`_failed`・`_unused` の付いたフォルダは、置き換え・止まる場合・使われなかった値の見本です）。

節の順（`render.yaml`）: `system`（ホスト名・時刻帯・機器内のログ・ユーザ・DNS）→ `policy`（アクセスリスト・プレフィックスリスト。工場出荷時のコンフィグで、アクセスリストが先頭の近くにあるため）→ `qos`（クラスが名前で指すアクセスリストの後ろ）→ `route_policy`（ルートマップ。名前で指すリストの後ろ、経路の前）→ `routing` → `ospf` → `bgp` → `ipv6`（IPv6 の経路・リスト・OSPFv3・RA のプレフィックス・DHCPv6）→ `tracking`（回線監視。止める経路が先にあるように、経路の後ろ）→ `ipsec` → `extra`（追加コンフィグの既定の位置）→ `services`（SNMP・NTP・syslog）→ `remote`（Telnet / SSH サーバ・無操作タイムアウト）→ `pppoe`（PPP プロファイル）→ `l2tp`（LNS の PPP プロファイル・LAC の URL リスト）→ `dhcp`（DHCP サーバ）→ `interfaces`（`device` のブロック → `interface` のブロック）。終わりの印はありません。

- 経路が先で、`device` と `interface` のブロックが最後なのは、公式の例の並びに合わせたものです。ユーザやサービスの位置は資料で確かめられていません
- 追加コンフィグの既定の位置を `services` より前にしたのは、そこに書いたアクセスリストが、それを名前で指す行（SNMP コミュニティ・Telnet / SSH サーバ・`ip filter`）より先に来るようにするためです
- 表の行は、キーの自然な順（`GigaEthernet…` は `Loopback…` より前）に書きます

この機種に当たる行がない（または確かめられていない）ため、書けない列があります。値が入っていると「使われなかった値」（G-602、エラー）になります。分野ごとの節に「書けない列」があるものは、そちらも見てください。

| 表 | 書けない列 | 理由 |
|---|---|---|
| devices | ドメイン名、特権パスワードとその形、バナー | 機器のドメイン名と特権パスワードに当たるコマンドがありません。バナーは保存した文面での形を確かめていません |
| interfaces | MTU、NAT の向き | `mtu` に当たるコマンドが見つかっていません（`ip mtu` は書けます）。NAT は向きを書く形ではありません（別メーカーのデータの向きは、条件が合えば外して知らせます。「アクセスリスト・プレフィックスリスト・NAT」の節） |
| static_routes | 説明 | 経路に名前は付けられません（回線監視は、`watch-group` の側に書きます） |
| ospf_processes | VRF、基準帯域 | プロセスを VRF に結ぶ行、基準帯域の行がありません |
| ospf_areas | 既定経路のコスト | 取り込みの規則がありません |
| bgp_neighbors | 受信経路の保持 | 当たる行を確かめていません |
| fhrp | 版、切り戻し待ち、Hold | VRRP の行にありません |
| tracks | しきい値、待ち時間、断・復旧の反映待ち | 当たる行がありません |
| remote_access | SSH の版、認証、回線パスワード | 当たる行を確かめていません |
| remote_access | 線の範囲 | 番号の付いた線（`line vty` に当たるもの）がありません。値があれば、置き換えの手順 `sys.adapt.lines` が空にします（知らせは出しません。線の本数は、元の機器の性質です） |
| ntp_servers | 優先 | `prefer` がなく、`priority`（数。列「優先度」）です |

取り込みとの関係:

- 平文の `username … password plain …` は機器の画面には出ませんが、生成した文面を読み直すために取り込みの規則があります
- `ntp source` と `syslog facility`、`snmp-agent ip trap-source` は、取り込みが各行に配り直します。生成は、各行の値がそろっていることを確かめて 1 行にまとめます
- `ip vrf forwarding` を読むと vrfs の表に名前だけの行ができます。設計データの vrfs にも同じ名前の行を書いておくと、往復の確認が合います

別メーカーのデータをこの機種の書き方に置き換える決まり（`adapt.yaml`）は、置き換えたことを G-614 の警告で知らせます。分野ごとの節の「置き換え」にあります。

## 機器の基本

機器全体・ユーザ・リモート接続・NTP・syslog・SNMP です。見本は `tests/import/basic`・`system` と、`tests/render` の `basic`・`system`・`system_adapt`・`system_failed` です。

### 読み方の決まり

- **時刻の帯。** `timezone +09 00` は `+9` として入れます（この機種は帯の名前を持ちません）
- **ログ転送の送信元は、アドレスから IF の名前に直します。** `syslog ip source <アドレス>` のアドレスを持つ IF がないと、その行は「読めなかった」に戻ります。VRF ごとに 1 つです
- **`logging subsystem all <重要度>` は機器の「ログに残す重要度」、ほかの対象は 1 行ずつ「ログの対象ごとの重要度」の表に入ります。** メッセージの番号を選ぶ形（`include`・`exclude`）は「読めなかった」のままです
- **`terminal timeout` は、遠隔ログインの「無操作切断」に入ります。** コマンドリファレンスの説明は「コンソールのログインタイマ」で、機器に 1 つの値です。別メーカーの「コンソールの無操作切断」は、これと合わせて 1 つにします（下の置き換え）
- **DNS サーバは、全部が同じ VRF（か、全部が VRF なし）です。** 先に読んだ行と VRF が違う行は「読めなかった」になります
- **遠隔ログインのリスト**は、Telnet と SSH で同じなら（または、リストを書いた側のサーバだけが有効なら）「接続元の制限」、違えば方式ごとの列に入ります

### 生成

| 項目 | 書き方 |
|---|---|
| 時刻帯 | `+9` → `timezone +09 00`、`+5:30` → `timezone +05 30`。帯の名前は持てないので、`JST +9` のような名前付きの形（別メーカーの取り込みが作る形）は、名前を外して `+9` として書き、知らせます（`adapt.yaml` の `sys.timezone.name`）。それ以外の形はエラーにします |
| 機器内のログ・機能の入り切り | 節 `system` に `logging buffered`・`logging subsystem`・`logging timestamp`・`service password-encryption`（時刻帯のすぐ後ろ。工場出荷時のコンフィグで、ログの行が先頭の近くにあるため）と `ip ufs-cache enable`・`ipv6 ufs-cache enable`、節 `services` に `ntp ip enable` を書きます。「機器内にログを溜める」「転送のキャッシュ」「NTP サーバとして動く」の「無効」は書けません（止まります。止める行が保存した文面に出るかを確かめていません。セルを空にしてください） |
| ハッシュ化された秘密（ユーザ） | `username <名前> password hash <値>` と書きます。`$` で始まるハッシュは別メーカーの形なので、エラーにします（ハッシュは別メーカーへ引き継げません）。この機種のハッシュの形は資料にないため、それ以外の値が本当にこの機種のハッシュかどうかは見分けられません |
| 平文の秘密（ユーザ） | `username <名前> password plain <値>` と書きます。形が空のセルは平文として扱います。空白を含む値はエラーにします |
| ユーザの権限 | `admin` → `administrator`、`operator` → `operator`、`monitor` → `monitor`。空なら語を付けません。数（`15` など）は、新しいメーカーに同じ語がないエラー（G-603）になります |
| リモート接続 | プロトコルごとに `telnet-server ip enable` / `ssh-server ip enable`。「接続元の制限」があれば両方のサーバに同じ名前を、方式ごとの列があればそのサーバにだけ書きます（両方に値があると止まります）。無操作タイムアウトは `terminal timeout <分>`（機器に 1 つ） |
| DNS サーバ | `ip name-server [vrf <VRF>] <アドレス>`、IPv6 のアドレスは `ipv6 name-server <アドレス>`。VRF だけがあってサーバがないと止まります。IPv6 のサーバに VRF は付けられません（止まります） |
| NTP | サーバは IPv4 か IPv6 のアドレスです（名前はエラー。IPv6 のサーバに VRF は付けられません）。送信元 IF が全部の行で同じなら `ntp source`、違えばサーバごとの `source` で書きます。やり直し回数・版・応答を待つ時間・優先度は、CRM の並び（`retry`・`version`・`timeout`・`source`・`priority`）で同じ行に書きます |
| syslog | 転送先は IPv4 か IPv6 のアドレスです（IPv6 は `syslog ipv6 host <アドレス>`。VRF は付けられません）。ファシリティは機器に 1 つなので、全部の行で同じ値でなければエラーにします。送信元 IF は、その IF のアドレスで書きます（`syslog [vrf <VRF>] ip source <アドレス>`。VRF ごとに 1 つ。IF にアドレスがないと止まります。IPv6 の転送先は `syslog ipv6 source <その IF の固定の IPv6 アドレス（1 つ目）>`） |
| SNMP | コミュニティか通知先があれば `snmp-agent ip enable` を書きます。コミュニティはアクセスリスト → `ro` / `rw` の順。通知先の版は `1` と `2c`（`version 2` と書きます）。版 3 の通知先は、下の「SNMPv3」の節のとおり `snmpv3 … host` で書きます（M32）。通知先のコミュニティは必須で、SNMP コミュニティの表にない名前はエラーにします（先に定義が要るため。CRM p.22-15）。通知の送信元 IF は機器に 1 つです（そろっていなければエラー）。連絡先は空白なしの 1 語です。IPv6 の通知先があれば、`snmp-agent ipv6 enable`、その通知先が使うコミュニティの `snmp-agent ipv6 community <名前> [ro\|rw]`、`snmp-agent ipv6 host …`、`snmp-agent ipv6 trap-source <IF>` も書きます（IPv6 の SNMP は IPv4 と別に設定が要ります。CRM p.22-17〜22-19）。そのコミュニティに「接続元の制限」（IPv4 の ACL）があれば止まります |

- **書けないもの**（理由を付けて止まります。G-601）: 別メーカーの機器が暗号化した形の秘密（OSPF の鍵・BGP のパスワード・PPPoE の接続パスワードなど。L2TP のトンネルのパスワードと IPsec の鍵の `secret <値>` だけは書けます）と、形が encrypted のユーザ
- **書けない列**（値があれば G-602）: バナーの 3 つ（保存した文面での形を確かめていません）と、上の「書けない列」の表の devices・remote_access・ntp_servers の列

### 置き換え（adapt.yaml。G-614 で知らせます）

- 「ログの時刻に足すもの」「デバッグの時刻の付け方」は、NEC IX にないので書きません
- ログ転送先の「重要度」は、機器の「ログに残す重要度」に置き換えます（全部の転送先が同じ値で、機器の値が空のとき。`logging subsystem all` で、機器内のログも同じ重要度になります）
- 無操作切断の秒の端数は、分に切り上げます
- 「コンソールの無操作切断」は、遠隔ログインの「無操作切断」が空ならそこへ入れ、あれば遠隔ログインの値を使います
- ユーザの「元に戻せる形で持つ」は書きません（NEC IX のユーザはいつもハッシュです）
- 管理の設定の残り（別紙 A 3.29。仕様の別紙 B 12.3.2）: AAA のサーバの名前はアドレスに（NEC IX のサーバに名前はありません）、サーバグループの送信元 IF は機器の「RADIUS の送信元 IF」に置き換えます。「グループの中だけのサーバ」はふつうの RADIUS ホストにします。Web の管理の無効・AAA が有効なときの認証 aaa は、行が要らないので空にします（知らせません）。CRM で当たる行を確かめていない列（AAA の記録の番号の付け方、設定とコンソールの許可、DNS で名前を引く、HTTPS と Web の認証、SCP、FTP と TFTP の送信元、コンソールと端末のログ、ログの上限と通し番号、TCP のつなぎ、ハードの時計、設定の控え、起動するソフトウェア、SNMP 通知の種類、ログと入力を分ける、SSH の時間と回数と送信元、hostname 以外の送り元の名前）は外して知らせます
- 止めるもの（G-601）: TACACS+ のサーバと関係する列（NEC IX のサーバは RADIUS だけ）、方式 enable・line・if_authenticated・tacacs、対象 enable・commands・connection、権限の段、「全部のグループへ送る」、記録 none、VRF のあるサーバグループ、グループごとに違う送信元、NTP の制限（`ntp ip access-list` は問い合わせの種類を分けません）、Web の管理の接続元の制限（`http-server ip access-list` への置き換えを確かめていません）、夏時間（CRM に夏時間はありません）

## インタフェースとトンネル

インタフェース・VRF・GRE と EtherIP のトンネルです。IPsec のトンネルは「IPsec」の節、L2TP のトンネルは「L2TP」の節、IPv6 の網のトンネル（MAP-E・DS-Lite など）は「IPv6」の節です。見本は `tests/import/basic`・`etherip` と、`tests/render` の `basic`・`dhcp_tunnel`・`etherip`・`etherip_failed` です。

### 読み方の決まり

- **VRF は定義のブロックがありません。** `ip vrf forwarding <名前>` が出てきた時点で、vrfs の表に名前だけの行を作ります
- **ポートの説明**（`device` の下の `description`）は、ポートの行 `<ポート名>` の「ポートの説明」に入ります（インタフェースの説明とは別です）
- **`ip tcp adjust-mss auto`** は、「TCP MSS 調整」に `auto` と入ります
- **EtherIP は、IPv4 で運ぶ形（`tunnel mode ether-ip ip`）のほかに、IPv6 で運ぶ形（`ether-ip ipv6`）と IPsec で守る形（`ether-ip ipsec`・`ether-ip ipsec-ikev2`）も読みます。** IPsec で守る形の決まりは「IPsec」の節です

### 生成

| 項目 | 書き方 |
|---|---|
| インタフェースの有効・無効 | GigaEthernet（基本・サブ）と Tunnel には、有効なら `no shutdown`、無効なら `shutdown` を必ず書きます。Loopback と Null には、どちらも書きません（「無効」はエラー）。BVI にも、有効なら `no shutdown`、無効なら `shutdown` を書きます（FD の例に `no shutdown` があります）。そのほかの種類（USB-Serial など）は、行の出方を確かめていないのでエラーにします |
| アドレス | `ip address <アドレス>/<長さ>`、`dhcp` → `ip address dhcp`、`negotiated` → `ip address ipcp`、`unnumbered:<IF>` → `ip unnumbered <IF>`。アドレスのない IF に `no ip address` は書きません |
| VRF | `ip vrf forwarding` を、アドレスより前に書きます。この機種は VRF の定義のブロックを持たず、この行が VRF を作ります。そのため vrfs の表の「名前」はこの行で書いたものとして扱い、どのインタフェースにも使われていない VRF はエラーにします |
| 速度・二重・ポートの説明 | ポートの設定なので、`device <ポート名>` のブロックに書きます（説明はブロックの先頭。79 字まで）。値はポートの行（`GigaEthernet0` のように、`.` の無い行）に書いてください。速度・二重が基本インタフェース・サブインタフェースやほかの種類の行にあるとエラーにします |
| VLAN のタグ | `encapsulation dot1q <番号> [tpid <16 進数>]`。サブインタフェース（`.1` 以降）以外にあるとエラーにします。くわしくは「VLAN とスイッチ」の節 |
| 帯域・MTU・MSS | `bandwidth <kbps>`、`ip mtu`、`ip tcp adjust-mss <数>\|auto` |
| DHCP リレー | 転送先が 1 つでもあれば、機器全体の `ip dhcp-relay enable` を書きます |
| 代理 ARP | 「有効」は `ip proxy-arp`、「無効」は `no ip proxy-arp`（CRM p.8-13。既定は無効。2026-12-04 から。前は止まっていました）。リストを付けた形は機種固有の設定 |
| トンネル | トンネル IF の下に `tunnel mode gre｜ipsec`。gre は `tunnel source`・`tunnel destination`（必須）・`tunnel key`・`tunnel keepalive period <間隔> retries <回数>`（2 つは組）。種類が ipsec の行は、IPsec の表に、そのトンネル IF の行が要ります（書き方は「IPsec」の節）。種類 ipip・l2tpv3 は新しいメーカーに同じ語がないエラー（G-603） |
| EtherIP | `tunnel mode ether-ip ip` → `tunnel source` → `tunnel destination` → `bridge-group`。トンネル IF に「ブリッジグループ」がないと止まります。「宛先（IPv6）」のあるトンネルは、`tunnel mode ether-ip ipv6`・`tunnel source`・`tunnel destination <IPv6>` |

### 置き換え（adapt.yaml。G-614 で知らせます）

- EtherIP のトンネルがあるのに「ブリッジと L3 の併用」が有効でないときは、有効にして `bridge irb enable` を書きます

### ポートと基本 IF（2026-12-10。仕様書 14.46）

この機種は、物理ポート（`device GigaEthernet0`）と、その上のインタフェース（`interface GigaEthernet0.0`）を、別のブロックに書きます。表でも別の行に持ちます。

| 行 | 名前 | 入るもの | 種類 |
|---|---|---|---|
| ポートの行 | `device` の名前（`GigaEthernet0`。内蔵スイッチそのものは `GigaEthernet2` など） | `device` のブロックの行（速度・二重・ポートの説明・`mdi-mdix`・`qos scheduler`・`router-port …`・`shutdown`）と、`system subinterfaces <名前> <数>` | physical（`pack.yaml` の IF の種類 `GigaEthernet`） |
| 基本 IF の行 | `<ポート名>.0`（`GigaEthernet0.0`） | `interface GigaEthernet0.0` のブロック（アドレス・説明・フィルタ・`shutdown` など） | physical（同じ。サブ IF の形 `.1` 以降に当たらない） |
| サブ IF の行 | `<ポート名>.1` 〜 | `interface GigaEthernet0.1` のブロック。親はポートの行 | subif |

- 2 つの行の見分けは、`models.yaml` の `names` の `port`（`GigaEthernet<番号>`）と `port_base`（`{port}.0`）です（別紙 B 6.1）。種類はどちらも physical のままにしました（設計データの種類の語に「ポート」と「基本 IF」の区別がなく、ツールの本体は名前の形を知らないため）
- **取り込み**: `device` のブロックがあれば、行が無くてもポートの行を作ります。ブロックが無くても、基本 IF・サブ IF・VLAN グループの IF・内蔵スイッチのポートがあるポートには、ポートの行を作ります（PPPoE の物理 IF・サブ IF の親として指すため）。ポートの行の「有効」は、`device` の下に `shutdown` が無ければ有効です（今までは「機種固有の行」でした）
- **生成**: ポートの行は `interface` のブロックにしません。書くものがあるときだけ `device <名前>` のブロックを書き、`shutdown` はブロックの終わりに書きます。アドレスなど基本 IF の列がポートの行にあれば、G-602 で知らせます（基本 IF の行に書いてください）
- **置き換え（adapt.yaml）**: ポートの行が無い基本 IF・サブ IF には、ポートの行を足します（知らせません。何も書かないため）。ポートの行の「説明」は、「ポートの説明」として書きます（G-614。両方にあれば「説明」は書かずに知らせます。基本 IF の行と同じ説明は、ほかのメーカーの IF を分けたときに写ったものなので、黙って書きません）。有効なポートに PPPoE 以外のサブ IF があり、基本 IF の行が無ければ、基本 IF を有効（`no shutdown`）にして書きます（G-614。設定の無い基本 IF は止まっているため。CRM p.3-6。サブ IF が基本 IF の有効・無効に関わるかは、資料で確かめていません）。PPPoE だけのポートには、基本 IF を書きません（運用している人の答え: `.1` の PPPoE に基本 IF は要らない。2026-12-10。仕様書 14.46）。PPPoE の物理 IF が `<ポート名>.0` の行（2026-12-10 より前のブック、ほかのメーカーの IF を基本 IF に当てたとき）は、ポートにして書きます（知らせません。基本 IF とポートは、人から見て 1 つの IF のため）
- **別メーカーから**（Cisco の `GigabitEthernet8` など）: 新旧対照表（ポート）の新 IF 名はポートの名前（`GigaEthernet0`）です。旧のポートにアドレスなど基本 IF の設定があるときだけ、ブック作りで基本 IF の行（`GigaEthernet0.0`）を足し、その設定を移します。ポートに残す列は `models.yaml` の `port_columns`（速度・二重・自動交渉・MDI・コネクタ・フロー制御・ポートの説明・サブ IF の数の上限・内蔵スイッチの全体設定・対向機器・対向 IF）、両方に写す列は `port_both`（有効・説明・備考）です。ほかの表でその旧 IF を指す列（OSPF・経路の出力 IF・NAT の外側 IF など）は、基本 IF を指します。設定が無いポート（PPPoE だけのポートなど）は、ポートの行だけです
- **別メーカーへ**: ポートの行と基本 IF の行は、新しい機器の 1 つの IF になります（案で同じ新 IF 名。ブック作りで 1 行にまとめ、同じ列に違う値があるときだけ M-408。その列は基本 IF の値）。基本 IF もサブ IF も PPPoE も無いポートの行（内蔵スイッチそのものの行など）は `-`（持っていきません）

### インタフェースの細かい設定（別紙 A 3.30。M31）

別メーカー（Cisco）の IF の細かい設定を、この機種でどう書くかです。構文は CRM で確かめました（開発用の控え（公開していません）の「インタフェースの細かい設定（M31）」）。試験は `tests/render/if_more`・`if_more_adapt`。

| 列 | この機種での扱い |
|---|---|
| ICMP リダイレクトを送る | `ip redirects`・`no ip redirects`（CRM 8-13。取り込みも） |
| ダイレクトブロードキャストを転送する | 有効は `ip directed-broadcast`（CRM 8-10。取り込みも）。無効は既定と同じなので黙って外します |
| ローカル代理 ARP | 有効は `ip local-proxy-arp`（CRM 8-10。取り込みも。ACL 付きの形は機種固有の設定）。無効は黙って外します |
| ICMPv6 リダイレクトを送る（ipv6_interfaces） | `ipv6 redirects`・`no ipv6 redirects`（取り込みも） |
| GRE のチェックサム・順番の番号（tunnels） | `tunnel checksum`・`tunnel sequence-number`（CRM 12 章。取り込みも）。無効は黙って外します |
| 自動交渉・結線の自動の有効、アプリケーションの統計の無効、経路の MTU を探るの無効 | 既定と同じなので黙って外します |
| 遅延・負荷の集計間隔・アプリケーションの統計・IP アカウンティング | 書きません（G-614。経路計算・統計の値で、転送には影響しません。この機種に EIGRP はありません） |
| 高速転送の 5 つ・断片の組み立て・待ち行列の長さ | 書きません（G-614。機器の中の転送のしかたです） |
| リンク断を知らせるまでの待ち・キープアライブの間隔 | 書きません（G-614）。この機種の `keepalive TIME COUNT`（CRM 3-5）はリンクの断の判定で、意味が違うので置き換えません |
| リンクの上下をログに残す・SNMP で知らせる | 書きません（G-614）。SNMP の通知は、機器全体の `snmp-agent ip trap <コミュニティ> link-status` に従います |
| ICMP 到達不能・マスク応答、uRPF、フローの統計（NetFlow）、ARP の生存時間（この機種は機器全体・分）、使うコネクタ、結線の自動・自動交渉の無効、フロー制御、autostate、DHCP 中継先の VRF、DHCP で名乗る ID、ICMPv6 到達不能、トンネルの外側の ToS・TTL・経路の MTU を探る | 当たる行を確かめていないので書きません。動きが変わるので、使われなかった値（G-602）として指摘に出ます |

## VLAN とスイッチ

タグ VLAN（サブ IF）、内蔵スイッチ（スイッチングハブ）のポート VLAN・ポートの設定・リンクアグリゲーション・ポートミラー、ブリッジ（BVI）、ループ検出を読み書きします。NEC のスイッチ（別シリーズ）は、このパックの対象ではありません（別のメーカーパックになります）。内蔵スイッチ付きの小型ルータ（Cisco など）からこの機種へ書き換えるときの決まりも、この節にあります。見本は `tests/import/switch`・`switch_more` と、`tests/render` の `switch`・`switch_adapt`・`switch_failed`・`switch_group_clash_failed`・`switch_model_failed`・`switch_more`・`switch_more_failed` です。

### 内蔵スイッチのポートの名前

内蔵スイッチのポートは、この機種では IF ではありません（`device` の下の `port <番号>` で指します）。表では 1 行ずつ持つので、パックが名前を付けます: **`<デバイス名>:port<番号>`**（`device GigaEthernet2` の `port 1` は `GigaEthernet2:port1`）。機器が使う名前ではないので、コンフィグには出ません。別メーカーから書き換えるときは、新旧対照表（ポート）の「新 IF 名」に、旧機器のスイッチポートごとにこの名前を書きます。

### 読める行と入る表

| 分野 | 行 | 入る表と列 |
|---|---|---|
| タグ VLAN（サブ IF） | `encapsulation dot1q <番号> [tpid <16 進数>]`（CRM p.3-4。サブ IF だけ。`GigaEthernet2:1.1` のような VLAN グループのサブ IF にも書けます） | interfaces の「VLAN 番号（サブ IF）」「タグの種別（TPID）」 |
| タグ付きフレーム | IF の下の `dot1q min-frame-size <64〜1522>`（CRM p.3-10） | interfaces の「タグ付きフレームの最小の長さ」 |
| ポート VLAN | `device` の下の `vlan-group <グループ> port <ポート> …`（CRM p.3-14）。ポートごとに、モード access・アクセス VLAN = グループの番号の行になります。グループの IF `<デバイス名>:<グループ>.0` の「VLAN 番号（VLAN の IF）」にも、グループの番号が入ります | switchports、interfaces |
| グループに入れないポート | 名前の出たポートが、どの VLAN グループにも入っていなければ、モード routed の行になります（デバイスの基本 IF `<デバイス名>.0` に属するポート） | switchports |
| ポートの設定 | `device` の下の `port <番号> speed 10\|100\|1000\|auto`、`port <番号> duplex full\|half\|auto`、`port <番号> shutdown`（CRM p.3-11〜3-13）、`port <番号> mdi-mdix mdi\|mdix`、`port <番号> qos default-priority <0〜7>`（CRM p.3-12） | interfaces（ポートの行）の「速度」「二重」「有効」「MDI の向き」「タグなしフレームの既定の優先度」 |
| デバイス全体 | `mdi-mdix mdi\|mdix`（CRM p.3-11）、`qos scheduler strict\|wfq`・`router-port qos default-priority <0〜7>`（CRM p.3-12〜3-13）、`speed 2500\|5000`（CRM p.3-14） | interfaces（デバイスの行 `<デバイス名>`）の「MDI の向き」「内蔵スイッチの送信の順序」「ルータ側ポートの既定の優先度」「速度」 |
| LAG | `device` の下の `port <番号> link-aggregation <LAG の番号>`（CRM p.3-11）。束ね方は on（固定）です。この機種に LACP はありません（FD p.2-20） | lags |
| ポートミラー | `port <写す元のポート> mirror-port <写す先のポート> both\|out`（CRM p.3-12）。both は「写す元（両方向）」、out は「写す元（送信）」に入ります。番号は、写す先のポートの番号 | mirror_sessions |
| ブリッジ | `bridge irb enable`（CRM p.6-6）、IF の下の `bridge-group <番号>`（CRM p.6-5。Ethernet・Tunnel・BVI）。BVI は、自分の `bridge-group` の行でグループとつながります（BVI の番号とグループの番号は別） | l2_settings の「ブリッジと L3 の併用」、interfaces の「ブリッジグループ」 |
| ブリッジグループ | `bridge <番号> aging-time <秒>`、`bridge <番号> table-size <数>\|unlimited`、`[no] bridge <番号> bridge ip\|ipv6`、`bridge <番号> bridge-only pppoe`（CRM p.6-3、6-6） | bridge_groups |
| ブリッジに入れた IF | `bridge-group <番号> port-protected`、`bridge-group <番号> port-table-size <数>`（CRM p.6-6） | interfaces の「ブリッジの保護ポート」「このポートで覚える MAC の数」 |
| ループ検出 | IF の下の `loop-detection enable`、`loop-detection action shutdown\|none [restore-time <秒>]`、全体の `loop-detection interval-time`・`threshold`・`window-size`（CRM p.20-3〜20-4） | interfaces、l2_settings |
| IF の数 | `system interfaces bvi <数>`（CRM p.2-7）、`system subinterfaces <デバイス名> <数>`（CRM p.2-8） | l2_settings の「BVI の数」、interfaces（デバイスの行）の「サブ IF の数の上限」 |

- デバイス全体の行（`mdi-mdix`・`qos scheduler`・`router-port …`）は、デバイスの速度と同じく、デバイスの行 `<デバイス名>` に入ります（2026-12-10 から。前は基本 IF `<デバイス名>.0` の行で、そのブロックが無いと「読めなかった」でした。「ポートと基本 IF」の節）
- この機種のデータ（取り込んだコンフィグ）には、下の置き換えは何もしません（グループの IF の「VLAN 番号（VLAN の IF）」が、グループの番号と同じため）
- 別メーカー（Cisco）へ書き換えると、MDI の向き・優先度・送信の順序・ループ検出・保護ポートなどこの機種だけの列は、G-602 で知らせます（Cisco の側に当たる行を確かめていません）。ブリッジグループの `bridge ip`・エージングも同じです

### VLAN グループの番号とアクセス VLAN

**VLAN グループの番号は、VLAN の番号（VLAN ID）ではありません。** 資料で確かめました（2026-12-01）。

- CRM p.3-14 の `vlan-group GROUP port PORT …`: 「ポートベースの VLAN グループを設定します」。GROUP は「1 からスロット上のポート数以下の整数値」で、IF の名前 `<デバイス名>:<グループ>.<番号>` に入ります
- FD 2.7.2「ポート VLAN の設定」: 内蔵スイッチのポートをグループに分けて、複数のセグメントとして使う機能です。グループの番号は、IF の名前に入る機器の中だけの番号です（グループの番号をフレームに付けるという記述は、資料にありません）。タグの番号（VLAN ID。1〜4095）を書くのは、サブ IF の `encapsulation dot1q <番号>` です（CRM p.3-4。VLAN グループのサブ IF にも書けます）

表には「グループ」の列がないので、このパックは **グループの番号を「アクセス VLAN」の列で持ちます**（前からの決まりで、変えていません。「同じ番号のポートが 1 つの L2 のまとまり」という意味は、アクセス VLAN と同じです）。この決まりが効く所は次のとおりです。

| 場面 | どうなるか |
|---|---|
| 取り込み | `vlan-group 2 port 3 4` のポートは、モード access・アクセス VLAN 2 になります。グループの IF `<デバイス名>:2.0` の「VLAN 番号（VLAN の IF）」も 2 です |
| 生成（この機種のデータ） | アクセス VLAN の番号のグループに入れます。その番号のグループの IF が、インタフェースの表に要ります |
| 生成（別メーカーのデータ） | アクセス VLAN は旧機器の VLAN の番号です。新旧対照表（ポート）で決めたグループの IF（「VLAN 番号（VLAN の IF）」がその VLAN の番号の IF）のグループへ、パックが置き換えます（下の「別メーカーの VLAN・スイッチポートの置き換え」） |
| 新旧対照表（ポート）の「足すポート」 | VLAN 番号を持たない IF（旧機器の L3 のポートなど）を、グループの IF `<デバイス名>:<番号>.0` にして、そこへポートを足すと、足したポートのアクセス VLAN は、そのグループの番号になります（`models.yaml` の `vlan_of`） |
| 2 つの意味に取れる番号 | 「VLAN 番号を持たないグループ 3 の IF」と「旧機器の VLAN 3」（同じ内蔵スイッチの IF が VLAN 3 を持つか、「VLAN」の表に 3 がある）の両方があると、アクセス VLAN 3 のポートが、グループ 3 のポートなのか VLAN 3 のポートなのかを見分けられません。エラー（G-601）にして、グループの IF を、旧機器の VLAN の番号と重ならない番号にするよう知らせます |
| チェック（対向のアクセス VLAN。X-384） | 内蔵スイッチのポート `<デバイス名>:port<番号>` のアクセス VLAN は、対向のポートと番号が違ってもエラーにしません（`models.yaml` の `names.local_access_vlan`）。番号が違う組は、比べなかったことを情報（X-389）で知らせます。モード（access・trunk）は比べます |
| 別メーカーへの書き換え | グループの番号が、そのまま新機器の VLAN の番号になります（グループ 1 → VLAN 1）。タグ VLAN の番号（サブ IF の `encapsulation dot1q`）と同じ数があると、この機種では別々の L2 だったものが、新機器では 1 つの VLAN になります。書き換える前に、表でアクセス VLAN とグループの IF の「VLAN 番号（VLAN の IF）」を、使っていない VLAN の番号に直してください |

### 生成で決めたこと

| 項目 | 書き方 |
|---|---|
| `device` のブロック | デバイスごとに 1 つ。デバイス自身の行（説明・`speed`・`duplex`・`mdi-mdix`・`qos scheduler`・`router-port …`）→ `vlan-group`（グループの番号の順。ポートは番号の順に空白で区切ります）→ ポートごとの `port <番号> speed`・`duplex`・`mdi-mdix`・`qos default-priority`・`mirror-port`・`shutdown`・`link-aggregation` の順です。書くものがないデバイスのブロックは書きません。ブロックの中の行の順は、資料では決まっていません（例によって違います） |
| ポートの行 | ポート（`…:port<番号>`）の行は、`interface` のブロックにはしません。説明は書けません（下の置き換えで外して知らせます）。アドレスなど、ほかの列に値があれば G-602 で知らせます。速度は 10・100・1000・auto だけです（ほかは止まります） |
| アクセス VLAN | この機種のデータでは、VLAN グループの番号です（その番号のグループの IF `<デバイス名>:<番号>.0` がインタフェースの表にあるとき）。グループの IF がない番号は、別メーカーの VLAN の番号として扱い、下の置き換えで VLAN グループにまとめます |
| 書けないスイッチポート | IF 名がポートの名前の形でない行、モードが trunk・dynamic の行、束ね方が on 以外の LAG は、理由と直し方を付けてエラーにします |
| タグなしの VLAN | サブ IF に「タグなしの VLAN」は書けません（この機種では、タグなしの通信は基本 IF `ポート名.0` が受けます。FD p.2-66）。新旧対照表（ポート）で、そのサブ IF の新 IF 名を `ポート名.0` にすると、下の置き換えで基本 IF として書きます |
| ブリッジ | 「ブリッジと L3 の併用」が有効なら `bridge irb enable` を、インタフェースの前に書きます。BVI に「ブリッジグループ」があるのに併用が無効なら、エラーにします。「保護ポート」「覚える MAC の数」は、ブリッジグループのある IF にだけ書けます |
| ポートミラー | `port <写し取るポート> mirror-port <出力先のポート> both\|out`。写し取る IF と出力先が同じ内蔵スイッチのポートでない行、受信だけを写す行（「写す元（受信）」）は、エラーにします |
| LAG・ミラーのポートの行 | LAG のメンバー、ミラーの写す元・写す先のポートは、インタフェースの表にそのポートの行が要ります（取り込みは、名前の出たポートに必ず行を作ります）。行がないと、理由を付けてエラーにします |
| 「無効」と書けない列 | 「ブリッジと L3 の併用」「PPPoE だけをブリッジする」「ブリッジの保護ポート」「ループ検出」の「無効」は書けません（無効は、行がないのと同じです。セルを空にしてください）。「サブ IF の数の上限」はポートの行にだけ書けます |
| IF の並び | IF 名の順です（置き換えで足した行も、同じ順に入ります） |

### 別メーカーの VLAN・スイッチポートの置き換え（adapt.yaml。G-614 で知らせます）

別メーカー（Cisco など）は、ポートごとに VLAN の番号を書き、VLAN ごとに IF（`Vlan10`）を持ちます。この機種は、ポートを VLAN グループに入れ、グループをまたぐ VLAN はブリッジグループでつなぎます。パックは、パラメータブックの値（VLAN の番号・トランク）をそのままにして、生成のたびに次のように置き換えます。**人が決めるのは、新旧対照表（ポート）の新 IF 名だけです。**

| 旧機器の設定 | 新旧対照表（ポート）で決めること | パックの書き方 |
|---|---|---|
| スイッチポート | 新 IF 名を `<デバイス名>:port<番号>` にします | — |
| VLAN の IF（トランクに通さない VLAN） | 新 IF 名を、ポート VLAN の IF `<デバイス名>:<グループ>.0` にします（グループは 1〜ポートの数で、好きな番号） | その VLAN のアクセスポートを、そのグループの `vlan-group` に入れます。アドレスはグループの IF に付きます |
| VLAN の IF（使う VLAN が 1 つ） | 新 IF 名を、内蔵スイッチの基本 IF `<デバイス名>.0` にします | その VLAN のアクセスポートは、VLAN グループに入れません（基本 IF のポート。取り込みのモード routed と同じ）。速度など書くことの無いポートは、コンフィグに出しません（2026-12-10。仕様書 14.46） |
| VLAN の IF（トランクに通す VLAN、または複数のグループにまたがらせたい VLAN） | 新 IF 名を BVI（`BVI0` など）にします | BVI の「ブリッジグループ」を VLAN の番号にし、`bridge irb enable` を書きます。その VLAN のアクセスポートは、1 つの VLAN グループ（番号は、いちばん若いポートの番号）にまとめ、グループの IF をブリッジグループに入れます |
| トランクのポート | — | ポート 1 つの VLAN グループ（番号はポートの番号）にし、通す VLAN ごとにタグ付きのサブ IF（`<デバイス名>:<グループ>.1` 〜）を作って、その VLAN のブリッジグループに入れます。タグなしの通信（ネイティブ VLAN。空なら 1）は、グループの基本 IF（`.0`）で受け、その VLAN がこの機器にあればブリッジグループに入れます |
| スイッチポートの行がないポート、アクセス VLAN が空のアクセスポート | — | VLAN 1 のアクセスポートとして書きます（元の機器の既定）。行がないポートは、VLAN 1 の IF がデータにあるときだけです |
| IF のない VLAN（L2 だけの VLAN） | — | BVI にする VLAN と同じ形（BVI なしのブリッジグループ）で書きます |

つまり、旧機器の `Vlan<n>` は、**その VLAN がトランクを通らなければポート VLAN の IF（使う VLAN が 1 つなら内蔵スイッチの基本 IF）、通るなら BVI** にします（下の「機種の定義」を使うと、この案をツールが作ります）。

- トランクが通せるのは、**この機器にアクセスポートか BVI がある VLAN** と、**同じ内蔵スイッチの 2 つ以上のトランクが通す VLAN**（通り抜けるだけの VLAN）です。通り抜ける VLAN は、トランクごとのタグ付きのサブ IF を 1 つのブリッジグループ（番号は VLAN の番号）に入れて書きます（CRM p.6-5「入出力インタフェースでタグが等しい場合は透過されます」、FD の 2.9.6 節のタグ VLAN の透過ブリッジ）。許可 VLAN が空・all のトランクは、「VLAN」の表にある VLAN と VLAN 1 を通すものとして数えます。1 つのトランクしか通さず、この機器にポートも BVI もない VLAN は、行き先がないので書かず、知らせます
- パックがブリッジグループを作ったとき（アクセスポートをまとめたグループ、トランクのタグ付きのサブ IF）は、BVI がなくても `bridge irb enable` を書いて知らせます（この行がないとブリッジが働きません。CRM p.6-6）
- ポート VLAN の IF にした VLAN は、トランクに通せません。その VLAN を許可している（許可 VLAN が空・all の場合も含む）トランクは置き換えず、エラーにして「VLAN の IF を BVI に」と知らせます
- パックが作る VLAN グループの IF（`<デバイス名>:<番号>.0`）が、新旧対照表（ポート）で決めた IF とぶつかるときは、エラー（G-601）にして、別の番号にするよう知らせます
- サブ IF は、VLAN グループ 1 つに 8 つまでです（FD の上限の表、FAQ）。9 つ以上になるトランク（通す VLAN が 9 つ以上）は、エラー（G-601）にして、通す VLAN を減らすよう知らせます。`system subinterfaces` は、資料では一部の機種だけで効くコマンドで、VLAN グループの上限を増やせるとは書かれていないので、数え方には使いません
- 機種が分かるとき（機器の「機種」が下の「機種の定義」の ID のとき）は、VLAN グループの番号（1〜ポートの数。CRM p.3-14）を確かめ、合わなければエラー（G-601）にします。内蔵スイッチのポートが機種にあるかは、チェック V-111 が確かめます（IF 名が機種のポートにも論理 IF の形にも当たらないとき）
- **この機種にない設定は、外して知らせます**: スパニングツリー（ポートの「すぐ転送にする」「BPDU ガード」、ガード・BPDU フィルタ・コスト・ポート優先度・リンクの種類・ループガード・MST、全体設定、VLAN ごとの優先度。この機種はスパニングツリーに対応していません。FD p.2-78）、VLAN の定義と名前（定義する行がありません）、ポートの説明、トランクのタグ方式・自動交渉の設定、UDLD、errdisable recovery、LAG の振り分け方・LACP のシステム優先度、CDP・LLDP（CRM に `lldp`・`cdp` のコマンドはありません）
- **知らせずに外すもの**: もとから無効の CDP・LLDP（`no cdp enable`・`no cdp run`）と、内部 VLAN の振り方（この機種の動きと同じで、人が確かめることがないため）
- **外さずに G-602 で知らせるもの**: ポートセキュリティ・ストーム制御・DHCP スヌーピング・ARP 検査・プライベート VLAN・二重タグ・VTP（通信を絞る設定が黙って消えないように）
- 別メーカーのポートミラーは、上の `port … mirror-port …` の形に置き換えます。セッション番号は出力先のポートの番号にします（知らせません）
- ブリッジでつなぐ通信はソフトウェアで転送します。同じ VLAN グループの中のポートどうしの転送とは、速さが違います

### 機種の定義（`models.yaml`。別紙 B 6 章）

「新旧対照表（機器）」の「新機種」に下の ID を書くと、新旧対照表（ポート）の新 IF 名の案を、機種のポートの並びから作ります。ID は製品の名前ではなく、ポートの並びを言う名前です（数字はポートの数）。

| ID | ポート | 根拠 |
|---|---|---|
| `ix-1ge-4sw` | L3 のポート `GigaEthernet0`、内蔵スイッチ `GigaEthernet1:port1`〜`4`（スイッチの基本 IF `GigaEthernet1.0`） | UM（5 ポートのうち 4 ポートが SW-HUB）、FAQ の設定例 |
| `ix-2ge-8sw` | L3 のポート `GigaEthernet0`・`GigaEthernet1`、内蔵スイッチ `GigaEthernet2:port1`〜`8`（スイッチの基本 IF `GigaEthernet2.0`） | UM（10 ポートのうち 8 ポートが SW-HUB） |
| `ix-4ge` | L3 のポート `GigaEthernet0`〜`GigaEthernet3`（内蔵スイッチなし） | UM |

案の作り方（別紙 B 6.3）:

- 旧機器の L3 のポートは、ポートの名前（`GigaEthernet0`）へ。アドレスなど基本 IF の設定があれば、ブック作りで基本 IF の行 `GigaEthernet0.0` を足します（上の「ポートと基本 IF」）
- 旧機器のスイッチのポートは、内蔵スイッチのポートへ。止めてあるポートは `-`（持っていかない）
- VLAN の IF（トランクを通らない VLAN。2026-12-10。仕様書 14.46）:
  - **VLAN 1 を使っていない**（VLAN 1 のアクセスポートが無く、`Vlan1` にアドレスが無いか止めてある）なら、`Vlan1` は `-`。数えるのは残りの VLAN
  - **使っている VLAN（アクセスポートのある VLAN）が 1 つ**なら、その IF は内蔵スイッチの基本 IF（`GigaEthernet1.0`・`GigaEthernet2.0`。VLAN の番号が 1 でなくても同じ）。スイッチのポートは名前の順に割り当て、VLAN グループは作りません
  - **2 つ以上**なら、VLAN の番号の順に、VLAN グループの IF `<デバイス名>:1.0`・`<デバイス名>:2.0`…。スイッチのポートは、VLAN の番号の順に、その VLAN のアクセスポートをまとめて若いポートから割り当てます（VLAN 10 の 2 ポート → port1・2、VLAN 20 の 1 ポート → port3）。トランクのポート・IF の無い VLAN のポートは、その後ろに名前の順に割り当てます
  - トランクを通る VLAN は BVI（`BVI0` から）。アクセスポートの無い VLAN の IF（アドレスのある VLAN 1 など）も BVI
  - スイッチの基本 IF と VLAN グループの IF の形は、`models.yaml` の内蔵スイッチのポートの `base_if`・`vlan_if`（`{g}` がグループの番号）です
- サブ IF と PPPoE の論理 IF は、親のポートの `.1` から順に。ループバックとトンネルは `Loopback<番号>.0`・`Tunnel<番号>.0`
- 内蔵スイッチを 2 つ持つ形（上位の機種）は、スイッチ 1 つあたりのポートの数を資料で確かめられなかったので、定義していません
- IF 名の確かめ（チェック V-111）では、ポートと上の形のほかに、ポートの基本 IF（`GigaEthernet0.0`。`names` の `port_base`）、内蔵スイッチの基本 IF（`base_if`）、内蔵スイッチそのもの（`GigaEthernet1`・`GigaEthernet2`）と、VLAN グループの IF とそのサブ IF（`GigaEthernet2:<番号>.<番号>`。`other_names`）を、その機種にあってよい名前とします。ループバック・トンネル・BVI・`Null`・`USB-Serial` は、`pack.yaml` の IF の種類から論理 IF とみなします
- IF の名前が言うこと（`models.yaml` の `names`。別紙 B 6.1）: VLAN グループの IF `<デバイス名>:<番号>.0` の番号を、そのグループに足すポートのアクセス VLAN として読みます（新旧対照表（ポート）で、VLAN 番号を持たない IF の行にポートを足したとき）。グループの番号は VLAN ID ではなく、このパックが「アクセス VLAN」の列で持つ番号です（上の「VLAN グループの番号とアクセス VLAN」）。サブ IF `GigaEthernet0.1` の親は、ポートの行 `GigaEthernet0` です（2026-12-10 から。前は基本 IF `GigaEthernet0.0`）。ポートの行と基本 IF の行の見分けは `port`・`port_base` です。ツールの本体は名前の形を知らないので、これらはここに書いてあります
- `ix-4ge` には内蔵スイッチがありません（UM）。この機種の機器に、スイッチポートの表の行（モードが routed でないもの）があると、エラー（G-607）にします（`models.yaml` の `unsupported`）。どの機種にも EIGRP はありません（上の「別メーカーと組むとき」）。全部の機種の `unsupported` に EIGRP の 3 つの表を書き、指摘に「OSPF かスタティックで設計し直してください」と付けます（`hint`）。ゾーンのファイアウォール・古い検査（CBAC）の 8 つの表も、全部の機種の `unsupported` に書いています（M32。上の「別メーカーと組むとき」）

VLAN・内蔵スイッチ・ブリッジの「読まない行」と「確かめていないこと」は、後ろの同じ名前の節にまとめてあります。

## IPv6（別紙 A 3.23）

構文は、上の「参照した資料」の CRM（9 章 IPv6・10 章 ルーティング・12 章 トンネル・13 章 セキュリティ・23 章 高度な経路制御・24 章 アクセスリスト）で確かめました。**実機の出力では確かめていません。**

### 読める行と入る表

| 分野 | 読める行 | 入る表 |
|---|---|---|
| インタフェース | `ipv6 enable`、`ipv6 address <プレフィックス> eui-64`、`ipv6 address <アドレス>/<長さ> anycast`、`ipv6 address autoconfig [receive-default]`、`ipv6 mtu`、`ipv6 filter <リスト> <番号> in\|out`、`ipv6 nd proxy <LAN 側 IF> [<リスト>]`、`ipv6 dhcp client <プロファイル>`、`ipv6 dhcp server <プロファイル>` | ipv6_interfaces（固定の `ipv6 address <アドレス>/<長さ>` は interfaces） |
| RA の送信 | `ipv6 nd ra enable`、`no ipv6 nd ra enable`、`ipv6 nd ra max-interval` / `min-interval` / `lifetime`、`ipv6 nd ra managed-config-flag` / `other-config-flag`、`ipv6 nd ra dns-server <アドレス> [<アドレス>] [<秒>]`、`ipv6 nd ra prefix-advertisement <名前>` と `ipv6 prefix <名前> <プレフィックス> [<有効> <推奨>] [on-link] [autonomous]` | ipv6_interfaces、ipv6_ra_prefixes |
| DHCPv6 クライアント | `ipv6 dhcp client-profile <名前>` の下の `option-request dns-servers\|domain-search-list\|ntp-servers`、`ia-pd subscriber <IF> [<下の部分>/<長さ>] [eui-64]`、`information-request`、`rapid-commit` | ipv6_interfaces（プロファイルを付けた WAN 側の IF の行と、subscriber の LAN 側の IF の行） |
| DHCPv6 サーバ | `ipv6 dhcp enable`、`ipv6 dhcp server-profile <名前>` の下の `dns-server <アドレス>\|dhcp` | ipv6_interfaces |
| DHCPv6 サーバ（プレフィックスの配布） | `ipv6 dhcp server-profile` の下の `ia-pd prefix <配る長さのプレフィックス> nla-length <ビット数> [life-time <有効> <推奨>]`、`ntp-server <アドレス>\|dhcp`。もらったプレフィックスの配り直し: クライアントのプロファイルの `ia-pd redistribute pool <プール名> <下の部分>/<配る長さ> [nla-length <ビット数>]` と、サーバのプロファイルの `ia-pd redistribute-prefix pool <プール名>` | ipv6_interfaces（dhcp_pd_pool・dhcp_pd_length・dhcp_pd_from・dhcp_pd_valid・dhcp_pd_preferred・dhcp_ntp） |
| スタティック経路 | `ipv6 route <宛先>/<長さ>\|default <次ホップ>[%<IF>]\|<IF> [ra\|dhcp] [distance <数>]` | ipv6_routes |
| フィルタ | `ipv6 access-list <名前> [<番号>] permit\|deny ip\|<番号> src … dest …`、`… tcp [established]\|udp src … [sport eq\|lt\|gt\|neq <数>\|range <数> <数>] dest … [dport …]`、`… icmp [type <数>\|<メッセージ名>] src … dest …`、末尾の `dscp <数>`・`fragments` | ipv6_acl_entries |
| プレフィックスリスト | `ipv6 prefix-list <名前> <番号> permit\|deny any\|<プレフィックス> [min <数>] [max <数>]` | ipv6_prefix_lists |
| OSPFv3 | `ipv6 router ospf <番号>` の下の `router-id`、`network <IF> area <エリア>`、`area <エリア> stub [no-summary]`、`area <エリア> default-cost`、`area <エリア> range <プレフィックス> advertise\|not-advertise`、`passive-interface <IF>`、`originate-default [metric <数>]`、`redistribute connected\|static\|bgp\|rip`。IF の `ipv6 ospf cost` / `priority` / `hello-interval` / `dead-interval` | ospfv3_processes、ospfv3_interfaces、ospfv3_areas |
| トンネル | `tunnel mode 4-over-6`（IPv6 の網で IPv4 を運ぶ。DS-Lite・固定 IP の IPIP）、`tunnel mode 6-over-4`、`tunnel mode map-e [jpix\|ocn\|ocn-fixed [hostname <名前>]]` と `ip address map-e`、`tunnel mode v6pv ds-lite\|ipip` と `ip address v6pv lan <IF>`、`tunnel destination <IPv6 アドレス>`、`tunnel destination fqdn <名前>` | tunnels |

### 読み方の決まり

- **値を入れない規則**: `ipv6 dhcp client-profile <名前>`・`ipv6 dhcp server-profile <名前>`（下の行を持つ入れ物の行）、OSPFv3 の下の `area <エリア>` だけの行（何も設定していないエリア。行がないのと同じ）
- **「無視」にする行**: `ipv6 dhcp enable`（DHCPv6 サーバを起動する印。表に列がなく、DHCPv6 サーバを使う機器の生成でパックが書きます）
- **読んで、表には入れない語**: フィルタの `sport any`・`dport any`（何も絞らない）、`ipv6 filter` の番号（生成では 1）、RA のプレフィックスの名前（生成では `ra1`・`ra2`… とパックが付けます）、情報だけをもらう DHCPv6 のプロファイルの名前（生成では `dhcpv6-<番号>`）
- **プレフィックスをもらう設定は、名前で 2 つの IF の行に分けて入れます。** プロファイルを付けた WAN 側の IF の行の「プレフィックスをもらう（DHCPv6-PD）」にプロファイルの名前、`ia-pd subscriber` が指す LAN 側の IF の行の「もらったプレフィックスから付ける」に同じ名前が入ります（Cisco の `ipv6 dhcp client pd <名前>` と `ipv6 address <名前> …` と同じ持ち方）
- `ipv6 filter` は、向きごとに最初の 1 つだけを読みます（IPv4 の `ip filter` と同じ）
- `ia-pd prefix <プレフィックス> nla-length <ビット数>` は、「配る長さ」= プレフィックスの長さ、「元」= 長さからビット数を引いたプレフィックスとして入れます（機能説明書 2.21.3 の図と設定例）。配り直しのプール名は表に持ちません（生成では DHCPv6 サーバの名前を付けます）
- `ip address map-e` は「このトンネルは MAP-E」という意味だけを持つので、トンネルの種類として読みます。`ip address v6pv lan <IF>` は「LAN 側 IF（自動設定）」に入れます
- OSPFv3 の `originate-default` には `always` がありません（CRM）。表では when_present として持ちます（下の「確かめていないこと」）

### 読まない行（「読めなかった」として画面に出ます）

| 行 | 理由 |
|---|---|
| フィルタの行の `src-domain` など・`sequence-mode`、`tunnel mode 6-over-6` など、`tunnel v6pv user`、2 つ目のリンクローカルの `vrrp <番号> ipv6`、`ipv6 access-list dynamic`、DHCPv6 のプロファイルの残り、RA の `expire`・`infinity`、版 3 の `vrrp <番号> authentication` | 読みます（「読まないと分かっていた行を読む」の節） |
| `ipv6 route vrf …` | 機器に機能がありません（機能説明書 2.17「IPv6 はルーティング機能を含めて VRF 未対応」） |

### 生成

- 経路・フィルタ・プレフィックスリスト・OSPFv3・RA のプレフィックス・DHCPv6 のプロファイルは BGP の後ろ（`ipv6.j2`）、IF の中の行は `ipv6_if.j2` に書きます
- フィルタは IPv4 と同じ決まりです: 行の番号は書かず、順番は 10・20・30… でなければ止めます。名前は 15 字まで。注記（remark）と log は書けません。プロトコルは ip・tcp・udp・icmp か番号です（esp は 50、ah は 51 と書きます）
- プレフィックスリスト・DHCPv6 のプロファイルの名前は、小文字でなければ止めます（機器が小文字で保存するため）
- `::/0` で「長さの上限」が 128 のプレフィックスリストの行は、`any` と書きます
- DHCPv6 サーバを使う IF があれば、`ipv6 dhcp enable` を書きます
- **置き換えて知らせるもの（G-614）**: 機器の「IPv6 の転送」が有効でも、行は書きません（NEC IX には当たる行がなく、IPv6 を使う IF があれば転送します）
- DHCPv6 サーバが配るプレフィックスは、`ia-pd prefix <「元」の頭に配る長さを付けたプレフィックス> nla-length <配る長さ − 元の長さ>` と書きます。ビット数は 0〜32 なので、差が 32 を超える行は止まります。もらったプレフィックスを配り直す行には、有効時間・推奨時間を書けません
- **書けないもの（理由を付けて止めます。G-601）**: **BGP の IPv6（ネイバー・広告経路・再配布。NEC IX の BGP のアドレスファミリは IPv4 だけです）**、リンクローカルアドレスを手で決める形、「DHCPv6 でアドレスをもらう」、「RA を送る」の reply_only、3 つ以上の RA の DNS サーバ、「DHCPv6 で配るドメイン名」、同じ DHCPv6 サーバの名前を 2 つの IF に付けた形、OSPFv3 の「網の種類」・「既定を受動にする」・NSSA・デフォルト経路の広告の always、次ホップ（リンクローカルでない）と出力 IF の両方を書いた経路、VRF の中の IPv6 の経路、OSPFv3 の認証（この機器の OSPFv3 に認証はありません。CRM 10 章）、「端末へ配るアドレスのプレフィックス」（DHCPv6 サーバは、プレフィックスと DNS・NTP だけを配ります）
- **書かない列（値があれば G-602）**: 経路の「説明」（NEC IX の経路に名前はありません）

### 確かめていないこと

- 機器が `show running-config` に出す形と順番（プロファイルの中の行の順、`tunnel mode` と `ip address map-e` の順、`area <エリア>` だけの行が出るか）
- `tunnel mode v6pv ds-lite\|ipip` の語順: CRM の構文の行（`tunnel mode TUNNEL_MODE [DELIVERY_PROTOCOL] [hostname HOSTNAME] [PVMODE]`）から組み立てた形で、入力例は載っていません
- OSPFv3 の `originate-default`（`always` のない形）が、「デフォルト経路があるときだけ広告する」動きかどうか（IPv4 の OSPF の `originate-default` と同じ意味として、when_present で持っています）
- `ipv6 address autoconfig` や `ipv6 dhcp client` だけの IF で `ipv6 enable` が要るか（表に値があるときだけ書きます）
- DHCPv6 クライアントの既定（`ia-option ia-pd` を書かなくてもプレフィックスをもらうか）: プロファイルに `ia-pd subscriber` を書く形で生成しています
- MAP-E・DS-Lite のトンネルに要るほかの行（NAPT・MSS・DNS の設定）は、IPv4 の表（NAT・インタフェース）と追加コンフィグで書きます

## アクセスリスト・プレフィックスリスト・NAT

読める行は「対応一覧」の「リスト・NAT・回線監視」です（別紙 A 3.25）。見本は `tests/import/acl_nat`、`tests/render` の `acl_nat`・`acl_adapt`・`nat_role_adapt`・`policy`・`policy_failed` です。

### 読み方の決まり

- **アクセスリストの番号。** 番号のない行は、行の順に 10、20、30 … と番号を付けます。**`sequence-mode` に間隔がない行**は、機器の既定の 100 として入れます（CRM p.24-8）
- **プロトコルの番号**は、資料に名前が出てくる 47（GRE）と 50（ESP）を、設計データの語（`gre`・`esp`）に直します。ほかの番号は番号のままです
- **ICMP のメッセージの名前**は、語のまま「ICMP の種類」に入れます（Cisco も同じ語を使います）
- **同じ向きのフィルタ**は、番号の小さい順に並べて、1 つ目を「入力 ACL」（「出力 ACL」）、2 つ目以降を「入力 ACL（2 つ目以降）」（「出力 ACL（2 つ目以降）」）に入れます。機器は、番号の小さいリストから見て、どの行にも合わなければ次のリストを見ます。どのリストにも合わない通信は捨てます（FD 2.30）
- **`ip prefix-list … any`** は、「0.0.0.0/0、長さの上限 32」の行として入れます（CRM p.23-14 に「0.0.0.0/0 min 0 max 32 と同等」とあります。生成するときは `0.0.0.0/0 max 32` の形です）
- **NAT の外側。** `ip napt …` と `ip nat …` は、その行が書かれたインタフェースを「外側」として入れます（「確かめていないこと」を参照）
- **NAPT の変換後のアドレス。** `ip napt address <アドレス>` がある IF の `ip napt enable` は、「そのアドレス 1 つへまとめる」行（種類 pat_pool。先頭と末尾が同じアドレス）になります。`ip napt inside list <リスト> outside <アドレス>` も、同じ形の行です。NEC IX のプールは長さを持たないので、「範囲のプレフィックス長」は空です
- **`ip napt service`** は、内側のポート（変換後のポート。`none` なら外側と同じ）と外側のポートを持つ static_port の行です。予約されたサービス名（`dns` は udp 53、`http` は tcp 80、`https` は tcp 443、`snmp` は udp 161、`ssh` は tcp 22、`telnet` は tcp 23。CRM p.8-38）だけの行は、その値で入れます
- **IPsec と QoS が使うリスト。** IPsec のマップのリストと、QoS のクラスが DSCP・precedence を見るためだけに使うリストは、アクセスリストの表から外します（「IPsec」「QoS」の節）

### 生成

| 項目 | 書き方 |
|---|---|
| アクセスリスト | 1 行に 1 エントリ（`ip access-list <名前> [<番号>] permit｜deny <プロトコル> [<TCP のフラグ>]｜[<ICMP の種類>] src … [sport …] dest … [dport …] [tos …] [precedence …] [dscp …] [fragments]`）。リストそのものの行はありません。プロトコルは ip・tcp・udp・icmp か番号（`gre` は 47、`esp` は 50 と書きます）、アドレスは `any` か アドレス/長さ（ホストは /32）、ポートは `80` → `eq 80`、`1000-2000` → `range 1000 2000`、`>1023` → `gt 1023`、`<1024` → `lt 1024`、`!80` → `neq 80` |
| アクセスリストの種類 | 機器の ACL は 1 種類なので、種類は extended だけです（空なら extended として扱います）。別メーカーから持ってきた標準 ACL（standard）は、各行にプロトコル ip と宛先 any を足して extended として書き、知らせます（`adapt.yaml` の `acl.standard`。マルチキャストのグループを言うだけの標準 ACL は、その前の置き換えが範囲にします） |
| アクセスリストの行の番号 | 「行の番号の刻み」があるリストは、`ip access-list <名前> sequence-mode <刻み>` を書いてから、行を番号付きで書きます。刻みが空のリストは、番号を書かずに上から順に書きます（番号は 10、20、30 … でなければなりません。評価の順は変わりません） |
| アクセスリストの注記・説明 | 注記（remark）の行は書けません（止まります）。説明の列も書けません（値があれば G-602） |
| 行のないアクセスリスト | 何も書きません（エントリを追加コンフィグに書くときのため）。名前が 15 字を超えるリストは止まります |
| フィルタ | 並びの順に `ip filter <リスト> 1 in\|out`、`ip filter <リスト> 2 in\|out` … と番号を振って書きます。「（2 つ目以降）」だけがあって 1 つ目が空の行は止まります |
| プレフィックスリスト | `ip prefix-list <名前> <番号> …`、下限・上限は `min`・`max`。名前に大文字があると止まります（機器が小文字で保存するため） |
| NAT | 外側 IF のブロックの中に書きます。外側 IF は必須です（空なら止まります）。`pat_interface` → `ip napt enable`（対象の通信があれば `ip napt inside list <ACL>`）、先頭と末尾が同じ `pat_pool` → `ip napt enable` と `ip napt address <アドレス>`（2 つ目以降は `ip napt inside list <ACL> outside <アドレス>`）、`static_port` → ポートを変えない転送は `ip napt static <内側アドレス> <プロトコル> <ポート>`、ポートを変える転送（内側ポート ≠ 外側ポート）は `ip napt service <NAT の行の名前> …`、`static` → `ip nat enable` と `ip nat static <内側> <外側>`、`static_network` → `ip nat static network <内側>/<長さ> <外側>/<長さ>`、`dynamic_pool` → `ip nat pool <NAT の行の名前> <先頭> <末尾>` と IF の下の `ip nat dynamic list <ACL> pool <NAT の行の名前>` |
| ポート転送の外側アドレス | 空なら `interface`（外側 IF のアドレス）として扱います（defaults.yaml）。`interface` 以外は書けません |

- **理由を付けて止まるもの**（G-601）: アクセスリストの行の `log`・`log_input`・「効かせる時間帯」（NEC IX のアクセスリストに、行ごとの記録と時間帯はありません。時間で動かす仕組みは別にありますが、置き換えは作っていません）、NEC IX にない ICMP の語（`traceroute` など。番号で書きます）、名前のないプロトコルの語（`ah`・`ospf`。番号で書きます）、TCP のフラグが 2 つ以上、先頭と末尾が違う pat_pool、NAT の「複数の外側アドレスに対応させる」、同じ外側 IF に `pat_interface`（か pat_pool）の行がないポート転送、同じ外側 IF に 2 つ目の `pat_interface`、空白のある・31 字を超える NAT の行の名前（プール・サービスの名前に使うため。予約されたサービス名 any・dns・ftp・http・https・ping・snmp・ssh・telnet も不可）

### 置き換え（adapt.yaml。G-614 で知らせます）

- **番号が 10 刻みでないリスト**は、パックが刻みを 10 にして、番号を持つ書き方で書きます（別メーカーから来た番号を、そのまま残すためです）
- **「NAT の向き」**（Cisco の `ip nat inside`・`outside`）: NEC IX は、NAT の行を外側 IF の下に書き、IF に向きは書きません。NAT の行がすべて外側 IF を持ち、向きがそれと合っていれば（outside の IF が外側 IF、inside の IF はそうでない）、向きを外して知らせます（内側の IF は選べません: 外側 IF を通る通信すべてに当たります）。合っていなければ G-602 です。**外側 IF が空の NAT の行**（Cisco の静的 NAT・ポート転送）には、向きが outside の IF がちょうど 1 つなら、その IF を入れて知らせます

## 回線監視

読める行は「対応一覧」の「回線監視」です。見本は `tests/import/acl_nat`、`tests/render` の `nat_track`・`nat_track_failed`・`track_rename` です。

### 読み方の決まり

- **経路の切り替えは、監視の側に書かれています。** `watch-group` の `action … ip shutdown-route <宛先>` は、同じ宛先のスタティックルートの track 列に、その監視の名前を入れます
- **複数の `event`**（FD 2.28.3）: 番号が違う event は「どれかが起きたら動く」（全部が正常のときだけ正常 = all_up）、同じ番号で `sub` が違う event は「全部が起きたら動く」（1 つでも正常なら正常 = any_up）です。event ごとに `<グループ名>-1`、`<グループ名>-2` …（番号の小さい順）の行を作り、グループの名前の行（監視の方法 list）がそれをまとめます。間隔・回数は、まとめられる行に入ります。event が 1 つのグループは 1 行です
- **`action … ip decrement-vrrp-priority <VR 番号> <数>`** の 2 つ目の数は、下げる幅です（CRM p.17-4「減算プライオリティ値」）。その VR 番号の冗長化の行の「回線監視」「監視断のときの減点」に入れます

### 生成

| 項目 | 書き方 |
|---|---|
| 回線監視 | `watch-group <名前> 10` のブロックと、`network-monitor <名前> enable` を書きます。監視（ping）は `event 10 [vrf <VRF>] ip unreach-host <アドレス> [<出口の IF> [<ネクストホップ>]] [source <IF>]`、経路の監視は `event 10 [vrf <VRF>] ip unreach-route <宛先>/<長さ> [<ネクストホップ>\|<IF>]`、IPv6 の監視は `event 10 ipv6 unreach-host <アドレス> <出口の IF> [<ネクストホップ>] [source <アドレス>]`・`event 10 ipv6 unreach-route <宛先>/<長さ> [<ネクストホップ>\|<IF>]`（VRF は付けられません）、IF の監視は `event 10 interface-down <IF>`。ping の出口の IF は、値があるときだけ書きます（省けるのは Ver.10.6 以降です）。名前に空白があると止まります |
| 回数と間隔 | 値がある行に、`probe-counter variance <断と判断する回数>`・`probe-counter restorer <復旧と判断する回数>`・`probe-timer variance <間隔>`・`probe-timer restorer <復旧を待つ間の間隔>` を書きます。「待ち時間（ミリ秒）」は、1000 で割り切れれば `probe-timer wait <秒>`、割り切れなければ `probe-timer wait msec <ミリ秒>` です（機器は、秒で表せる値を秒の形で保存します。CRM p.17-23。10〜60000 ミリ秒の外は止まります） |
| 止める経路 | 「回線監視」の列がその監視を指しているスタティックルートを、`action <10 刻みの番号> ip shutdown-route <宛先>/<長さ> [<次ホップ>]` で書きます。VRF の経路は書けません（止まります） |
| VRRP・IF を動かす | その監視を指す冗長化の行は `action <番号> ip decrement-vrrp-priority <VR 番号> <減点>`（「監視断のときの減点」が必須）、「止める IF」は `action <番号> shutdown-interface <IF>` |
| 機種固有の行 | platform_lines のかたまり `watch-group <名前>` の行を、その監視グループに書きます。`action` は上の `action` の後ろに番号を続けて、`probe-size` などは `action` の前、`network-monitor <名前> directed-response｜startup-delay` は `network-monitor <名前> enable` の後ろです。その名前の監視グループを書かないと止まります（G-601。「機種固有の設定」の節） |
| list の行 | 1 つの監視グループになり、まとめる行が event になります（all_up は `event 10`・`event 20` …、any_up は `event 10 sub 10`・`event 10 sub 20` …）。まとめられる行が、ほかの経路・冗長化から指されていなければ、その行だけの監視グループは作りません。まとめる行の間隔・回数は、同じ値でなければなりません。list の中に list は入れられません |

- **理由を付けて止まるもの**（G-601）: 「正常とみなす条件」が within_threshold の行、ネクストホップだけがあって出口の IF がない ping の監視、出口の IF とネクストホップの両方を書いた経路の監視
- **書けない列**（値があれば G-602）: 回線監視の「しきい値」「反映の待ち」（NEC IX に当たる行がありません）

### 置き換え（adapt.yaml。G-614 で知らせます）

- **回線監視の「送信元アドレス」**（Cisco の `source-ip`）: NEC IX は IPv4 の監視の送信元を IF 名で書くので、そのアドレスを持つ IF に置き換えます。持つ IF がなければ、理由を付けて止まります
- **IPv6 の監視の「送信元 IF」**: IPv6 の監視は送信元をアドレスで書くので、その IF の固定の IPv6 アドレス（1 つ目）に置き換えます
- **IPv6 の監視の「監視の出口の IF」が空のとき**: IPv6 の監視には出力 IF が要るので、監視先を含む IPv6 のスタティック経路の出力 IF を入れます。入れられなければ、理由を付けて止まります
- **list がまとめる行の名前が `<list の名前>-1`、`-2` … でないとき**（Cisco の番号のままのときなど）は、パックがその名前の写しを作り、list がそれを指すようにして書きます（取り込み直すとその名前になるためです）。元の行は、経路・冗長化・ほかの list から指されていなければ書きません（何もしない監視グループになるためです）。指されていれば、その名前の監視グループも書きます。写しの名前の行がもうあるときだけ、理由を付けて止まります

## DHCP

### 読み方の決まり

- **DHCP の配るネットワーク。** プロファイルに `subnet-mask` があればそこから、なければ結び付けたインタフェースのアドレスから決めます
- **`lease-time`** は、割り切れるいちばん大きい単位にします（86400 → `1d`、43200 → `12h`、5400 → `90m`、100 → `100s`）。`lease-time infinite` は `infinite` です

### 生成

| 項目 | 書き方 |
|---|---|
| DHCP | 行があれば `ip dhcp enable` を書きます。プールは `ip dhcp profile <名前>` で、そのネットワークにアドレスを持つインタフェース 1 つに `ip dhcp binding <名前>` で結び付けます（そういうインタフェースがない・2 つ以上あると止まります）。配る範囲があれば `assignable-range` と `subnet-mask` を書き、なければ書きません（ネットワークは、結び付けたインタフェースのアドレスから決まります） |
| DHCP の値 | `default-gateway`・`dns-server`（2 つまで。3 つ以上は止まります）・`domain-name`・`lease-time <秒>`（`2d` → 172800、`12h` → 43200、`90m` → 5400、`100s` → 100。`infinite` はそのまま）。配らないアドレスは `ip dhcp excluded-address <先頭> <末尾>` |

- **書けない列**（値があれば G-602）: 「デフォルトゲートウェイ（2 つ目以降）」

## PPPoE

読める行は「対応一覧」の「PPPoE」です（別紙 A 3.26）。PPPoE を受ける側（LAC の配下の PPPoE サーバ）は「L2TP」の節です。見本は `tests/import/basic`・`pppoe_more`、`tests/render` の `pppoe`・`pppoe_failed`・`pppoe_more`・`pppoe_more_adapt` です。

### 読み方の決まり

- **PPPoE の行の名前は、PPP プロファイルの名前です。** 論理 IF は `ppp binding` を書いたサブインタフェース、物理 IF は同じポート（ポートの行 `GigaEthernet0`。2026-12-10 から。前は「ポート名.0」）です。1 つのプロファイルを 2 つのインタフェースが使う設定は、1 つ目だけが行になり、注意が出ます
- **PPP プロファイルの `authentication password` は、接続 ID ごとに読みます。** PPPoE の行は、`authentication myname` と同じ接続 ID のパスワードを使います。LNS のプロファイルでは、1 行が利用者 1 人（l2tp_users）になります
- **PPP プロファイルの `authentication request`** は、LNS のプロファイルのほかに、PPPoE のクライアントのプロファイルでは「相手も認証する」、LAC の配下の PPPoE サーバのプロファイルでは「利用者の認証」として読みます。クライアントのプロファイルで `authentication accept` と方式が違うときは、PPPoE の行を作りません（表の「認証方式」は 1 つです）

### 生成

| 項目 | 書き方 |
|---|---|
| PPPoE | 行ごとに `ppp profile <行の名前>` を書き、論理 IF の下に `ppp binding <行の名前>` を書きます。論理 IF は、ポートのサブインタフェース（「ポート名.1」以降）で、インタフェースの表に行が要ります。物理 IF は同じポート（`GigaEthernet0`）でなければ止まります（「ポート名.0」は、置き換えでポートにして書きます）。名前は空白のない 31 字まで。`encapsulation pppoe` と `auto-connect` は書きません（サブインタフェースの既定です） |
| PPPoE の値 | `authentication myname <接続 ID>`・`authentication password <接続 ID> <パスワード>`（平文）、認証方式があれば `authentication accept chap｜pap｜chap-pap`、「相手も認証する」が有効なら `authentication request <認証方式>`、監視間隔があれば `lcp echo-interval <秒>`、サービス名があれば論理 IF の下に `pppoe service-name <名前>` |
| 通信があるときだけつなぐ | 有効な論理 IF に `no auto-connect`（と、あれば `idle-time <秒>`）を書きます。「無通信で切る時間」は、「通信があるときだけつなぐ」が有効のときだけ書けます |
| PPPoE のアドレス・MSS | 論理 IF のインタフェースの行に書きます（アドレス `negotiated` → `ip address ipcp`） |
| PPPoE で書けない列 | 「デフォルト経路を作る」（値があれば G-602。NEC IX に当たる行がありません。出力 IF を論理 IF にしたスタティックルートの行で書いてください → `ip route default <IF>`）、「つなぎ直すまでの待ち」「MAC アドレスを論理 IF のものにする」（G-602） |

### 置き換え（adapt.yaml。G-614 で知らせます）

- PPPoE の「つなぐきっかけの通信」は書きません（NEC IX は、自分でつなぐか、どの通信でもつなぐかのどちらかです）

## QoS

読める行は「対応一覧」の「QoS のクラスと条件」「QoS のポリシー」です（別紙 A 3.18・3.26）。見本は `tests/import/qos`・`qos_more`・`m30`、`tests/render` の `qos`・`qos_adapt`・`qos_more`・`qos_more_failed`・`qos_more_unused`・`m30`・`m30_failed` です。

### 読み方の決まり

- **QoS の DSCP・precedence。** この機種は DSCP・precedence をアクセスリストの末尾で見ます。クラスが指すリストのすべての行が `permit ip src any dest any dscp <数>`（または `precedence <数>`）だけのときは、その値を見分け方の条件（qos_class_matches の dscp・precedence 列）に入れ、**リストはアクセスリストの表から外します**（フィルタ・NAT・SNMP・IPsec も使っているリストは、リストのまま残します）。アドレスなどほかの条件があるリストも、リストのまま残します
- **QoS の既定のクラス。** `class-default` は `default`、`class-local` は `local`、`class-dynamic` は `dynamic` という名前で入れます。動作の行がない `class` の行も、行として入れます（何も書いていない `class-default`・`class-local` は行にしません）。利用者のクラスの名前が `default`・`local`・`dynamic` のときは、ポリシーの中のその `class` のブロックを読みません（機器の決まったクラスと同じ行になってしまうため。「読まない行」）。単位の語（`kbps`・`mbps`）は数に直します（`shape`・`traffic-shape rate` は bps、`priority`・`bandwidth` は kbps）

### 生成

- **書く行**: `class-map match-any|match-all <名前>` と「対応一覧」の `match …` の行、`policy-map` と `class`、`priority`・`priority percent`・`bandwidth`・`bandwidth percent`・`shape`・`set ip dscp`・`set ip precedence`・`set cos`・`set qos-group`・`set ipv6 dscp`・`set ipv6 precedence`・`queue-limit`、インタフェースの下の `service-policy input|output`・`service-policy output default-policy-map-ngn`・`traffic-shape rate`
- **DSCP・precedence の条件**: この機種には DSCP をじかに見る条件がないので、条件ごとに `qos-d<番号>` というアクセスリストを作って書きます（取り込みは、これを条件の列に戻します）。同じ名前のリストを自分で作ると止まります
- **`class class-local` と `class class-default`** は、どのポリシーにも必ず書きます（機器にいつもある 2 つのクラスです）
- **`service-policy enable`** は、出力の行で、IF 全体を絞るか、ポリシーに優先・帯域・シェーピング・キューがあるときに書きます
- **順番**: クラスは「順番」の小さい順、その後ろに `class class-dynamic` → `class class-local` → `class class-default` の順で書きます。条件の順番は 10 刻みでなければ止まります。キューの `sub_a`〜`sub_d` は `sub-a`〜`sub-d` と書きます
- **理由を付けて止まるもの**（G-601）: プロトコル・ほかのクラス・「条件を逆にする」の条件、2 つ以上の CoS、1 行に 2 つ以上の条件（一緒に書けるのは「ACL と CoS」「IPv6 の ACL と CoS」「NGN のトンネル IF と QoS グループ」だけ）、名前が `default`・`local`・`dynamic` のクラス（ポリシーの表では、機器の決まったクラスを指す語です）、帯域（%）が 98 を超える行、9 つ以上のキューの長さ
- **書けない列**（値があれば G-602。人が決めます）: ポリシング（上限・捨てる、超えたときの動作）、公平に送る（fair-queue）、「遅らせ方」「上限・遅らせる（%）」「上限・捨てる（%）」「最大の速さ・捨てる」「最大を超えたとき」「混む前に間引く」「キューの長さの単位」

### 置き換え（adapt.yaml。G-614 で知らせます）

- 「帯域（残りの %）」は同じ数の「帯域（%）」として書きます
- 「優先の段」は、段のない優先として書きます
- 帯域（%）の合計が、機器の 2 つのクラスの各 10% を足して 100% を超えるときは、値を変えずに知らせます

## スタティックルート・OSPF・BGP・VRRP

読める行は「対応一覧」の「経路」です。ルートマップは次の節、ピアグループ・集約経路・バーチャルリンクなどの細かい行は「経路制御・BGP・OSPF の残り」の節です。見本は `tests/import/basic`、`tests/render` の `basic`・`dynamic`・`dynamic_failed` です。

### 読み方の決まり

- **VRF の BGP。** `router bgp` の下の `vrf <VRF>` のブロックを、その VRF の行（bgp_processes の VRF の行と、ネイバー・広告経路・再配布）にします。AS 番号は、`router bgp` の番号です
- **VRF の中の OSPF は、機器に機能がありません**（「読まない行」）。OSPF のプロセスは VRF に結べないので、VRF の中のインタフェースは OSPF の行にしません

### 生成

| 項目 | 書き方 |
|---|---|
| スタティックルート | `ip route [vrf <VRF>] <宛先>/<長さ> <次ホップ> [<IF>] [connected] [metric <数>] [distance <数>] [tag <数>]`（CRM p.8-14 の構文の順）。`0.0.0.0/0` は `default` と書きます。ネクストホップが `dhcp` の経路は `ip route <宛先> <IF> dhcp`（出力 IF がないと止まります）。次ホップも出力 IF もない経路は止まります |
| OSPF | `ip router ospf <番号>` の下に、`router-id`、`area … stub｜nssa [no-summary]`、`area … range <範囲> advertise｜not-advertise`（「広告する」が空なら advertise）、`redistribute`、`originate-default`、`passive-interface <IF>`、`network <IF> area <エリア>` を書きます。インタフェースは名前で入れます（アドレスの形の `network` は書きません） |
| OSPF で書けない形 | 「既定を受動にする」（この機種にありません。止まります）、VRF の中のインタフェース（止まります）、1 つのインタフェースを 2 つのプロセスに入れること（止まります）、網の種類 `point_to_multipoint`（新しいメーカーに同じ語がないエラー G-603） |
| OSPF のインタフェース | `ip ospf cost`・`priority`・`hello-interval`・`dead-interval`・`network`・`authentication [message-digest｜null]`・`message-digest-key <鍵番号> <鍵>`（`md5` の語はありません）・`authentication-key <鍵>`。Hello と Dead は「明示」の列なので、空なら既定値（10・40）を書きます |
| BGP | `router bgp <AS>` の下に `router-id` と、ネイバーの `remote-as`・`update-source`・`description`・`password`・`ebgp-multihop`・`timers <Keepalive> <Hold>`（2 つは組）・`shutdown`。`address-family ipv4 unicast` の下に `network`・`redistribute`・ネイバーの `distribute-list <プレフィックスリスト> in｜out`・`route-map <名前> in｜out`・`next-hop-self`・`send-default`。下に書く行がなければ `address-family` の行も書きません |
| BGP で書けない形 | 65535 を超える AS 番号（止まります）、VRF の行のルータ ID（この機種は VRF ごとに決められません。止まります）、VRF が空の行がない BGP（止まります） |
| VRF の BGP | `router bgp <AS>` の下に `vrf <VRF>` のブロックを書き、その中にネイバーと `address-family ipv4 unicast` を書きます（機能説明書 2.17.7 の例の形）。AS 番号は機器に 1 つなので、全部の行で同じでなければ止まります |
| BGP の再配布 | 元が ospf の行は、「OSPF のプロセス番号」があれば `redistribute ospf <番号>` と書きます |
| VRRP | 行が 1 つでもあれば `vrrp enable` を書きます。インタフェースの下に `vrrp <番号> ip`・`priority`・`preempt`（無効なら `no vrrp <番号> preempt`）・`timers advertisement <秒>`・`authentication <鍵>`。方式が hsrp の行は、VRRP に置き換えて知らせます（G-614。切り戻しが空なら無効、広告間隔が空なら 3 秒、回線監視があって減点が空なら 10 にして、HSRP の動きに合わせます。版・Hold・仮想 MAC・起動後の切り戻し待ち・切り戻しで同期を待つ上限は外します）。同じグループの相手が HSRP のまま残る機器なら、相手も VRRP にします。認証 md5 は止まります。回線監視との連動は「回線監視」の節です |
| VRRP の版 3（IPv6） | 冗長化（IPv6 の VRRP）の行は、インタフェースの下に `vrrp <番号> ipv6 <仮想リンクローカルアドレス>`、仮想グローバルアドレスごとに `vrrp <番号> ipv6 <アドレス>`、`priority`・`preempt`（無効なら `no vrrp <番号> preempt`）、広告間隔は秒で割り切れれば `timers advertisement <秒>`、そうでなければ `timers advertisement csec <センチ秒>`。行が 1 つでもあれば `vrrp enable` を書きます |
| VRRP の版 3 で書けない形（G-601） | IPv4 の VRRP か、ほかの IF の IPv6 の VRRP と同じ番号（機器の中で番号を重ねられません。FD 2.27.1）、30 秒を超える広告間隔・10 ミリ秒で割り切れない広告間隔、回線監視（`action … ip decrement-vrrp-priority` が IPv6 のグループに効くかを資料で確かめられません）、fe80::/10 にない仮想リンクローカルアドレス。切り戻し待ちは書きません（値があれば G-602） |
| VRRP の版の置き換え | 機器の「VRRP の版（IPv4）」が 3 なら、列を空にして、IPv4 のグループを版 2 で書きます。IPv4 の VRRP の行があれば G-614 で知らせます（同じグループの相手が版 3 だけの機器ならつながらないため。X-405）。冗長化の「版 2 の相手とも話す」は、この機器の IPv4 の VRRP がいつもそう動くので、知らせずに空にします |

- **書けない列**（値があれば G-602）: スタティック経路の「IF が落ちても残す」「ネクストホップを全体の経路表で引く」「マルチキャストの確認だけに使う」、OSPF の「隣接の変化の記録」、VRF の「取り込む／付けるルートターゲット」（VRF-Lite で、当たる設定がありません）と、共通の「書けない列」の表の列

## 経路制御の方針（ルートマップ・ポリシールーティング）

読める行は「対応一覧」の「経路制御の方針」です（別紙 A 3.19）。IPv6 の条件と動作、`set community … delete` は「経路制御・BGP・OSPF の残り」の節です。見本は `tests/import/route_policy`、`tests/render` の `route_policy`・`route_policy_adapt`・`route_policy_failed` です。

### 読み方の決まり

- **ルートマップ。** この機種には、AS パスのリストもコミュニティのリストもありません。コミュニティは、ルートマップの行にじかに書きます（設計データも、その形で持ちます。別紙 A 3.19）。決まった語は、`no-export-subconfed` を中立の語 `local-as` として入れます（`lexicon.yaml`）。条件と動作は、1 行に名前・値を 1 つずつです

### 生成

節 `route_policy` は、アクセスリスト・プレフィックスリスト・QoS の後ろ、経路（`routing`・`ospf`・`bgp`）の前です（機能説明書に「redistribute は、ルートマップ・プレフィックスリストの設定の後に行う」とあります）。ルートマップ → `ip local policy route-map` の順に書きます。

- **書く行**: 取り込みが読める行だけです。`route-map` は、動作と番号を必ず書きます
- **書けないもの**（理由を付けて止まります）: 方針の条件に使われている AS パスのリストと「条件: AS パス」（この機種に、AS パスで経路を見分ける設定がありません）、2 行以上・deny・正規表現のコミュニティのリスト、1 行に 2 つ以上のプレフィックスリスト・ACL・出力 IF・タグ・ネクストホップ、プレフィックスリストと ACL の両方を条件にした行、65535 を超える「AS パスに足す AS」、33 個以上のコミュニティ、31 字を超える方針の名前
- **書けない語**（新しいメーカーに同じ語がないエラー G-603）: コミュニティの `internet`・`gshut`（この機種の決まった語は `no-advertise`・`no-export`・`no-export-subconfed` の 3 つです）
- **書けない列**（値があれば G-602）: 方針の「付ける値: weight」、コミュニティのリストの表の行（置き換えられなかったもの）

### 置き換え（adapt.yaml。G-614 で知らせます）

- permit の 1 行だけの標準のコミュニティのリストを指す行は、リストの中身を条件にじかに書きます（意味は同じです）
- ネイバーの「コミュニティを送る」は、当たる行がないので書きません（コミュニティが相手に届くかどうかは、機器で確かめてください）
- **どの方針の条件にも使われていない AS パスのリスト**は、書かずに知らせます（「条件: AS パス」を別の条件に書き直した後に、リストの行を人が消さなくて済むようにするためです）

## 経路制御・BGP・OSPF の残り（別紙 A 3.19 の「経路制御の残り」）

「読まない行」に残っていた、ルートマップ・BGP・OSPF の書き方を読み書きできるようにしたものです。見本は `tests/import/bgp_more/`・`tests/import/routing_more/`、`tests/render/bgp_more/`・`tests/render/routing_more/` です。**実機の出力では確かめていません。**

### 読める行と入る表

| 分野 | 読める行 | 入る表・列 |
|---|---|---|
| ルートマップ | `match ipv6 address prefix-list <名前>`、`match ipv6 address access-list <名前>`、`set ipv6 next-hop <アドレス>`、`set ipv6 default next-hop <アドレス>`、`set community delete <値> …`、`set community <値> … additive delete <値> …` | route_policies（match_ipv6_prefix_list・match_ipv6_acl・set_ipv6_next_hop・set_ipv6_default_next_hop・set_community_delete） |
| ルートマップ（IPv6 のネクストホップ） | `match ipv6 next-hop prefix-list <名前>`（CRM 23-5） | route_policies（match_ipv6_next_hop_prefix_list） |
| IPv6 のポリシールーティング | IF の `ipv6 policy route-map <名前>`、`ipv6 local policy route-map <名前>` | ipv6_interfaces（policy_route）、devices（local_policy_route_v6） |
| BGP のネイバー | `neighbor <アドレス> advertisement-interval <秒>`、`neighbor <アドレス> route-reflector-client` | bgp_neighbors |
| BGP のピアグループ | `peer-group <名前> remote-as <AS>` と、その下の `neighbor <アドレス> [remote-as <AS>]`、`description`、`password`、`ebgp-multihop`、`update-source`、`timers`、`shutdown`、`advertisement-interval`、`route-reflector-client`、`address-family ipv4 distribute-list <名前> in\|out`、`address-family ipv4 route-map <名前> in\|out`、`address-family ipv4 next-hop-self`、`address-family ipv4 send-default` | bgp_neighbors（メンバーの行） |
| BGP の全体 | `timers <Keepalive> <Hold>`、`default-local-preference <数>`。`address-family ipv4 unicast` の下の `aggregate-address <プレフィックス> [as-set] [summary-only]`、`distance [ebgp <数>] [ibgp <数>]` | bgp_processes、bgp_aggregates |
| OSPF | `originate-default … [metric-type 1\|2] [route-map <名前>]`、`distance [external <数>] [inter-area <数>] [intra-area <数>]`、`distribute-list prefix <名前>`・`distribute-list route-map <名前>`、`area <エリア> virtual-link <ルータ ID> [dead-interval <秒>] [hello-interval <秒>]` | ospf_processes、ospf_virtual_links |

### 読み方の決まり

- **ピアグループは、表に持ちません。** グループの設定を、メンバーの行のうち自分で値を持たない列に入れます。FD の 2.22 章の「ピアグループ設定」の節が、グループを使った設定と、ネイバーごとに書いた設定を「同等の設定」として並べています。メンバーの AS 番号は、メンバーの行に書いた番号、なければグループの番号です。生成は、いつもネイバーごとの行です
- **`set community … additive delete …`** は、足す値を「付ける値: コミュニティ」（「コミュニティを足す」が有効）、外す値を「外すコミュニティ」に入れます

### 生成と置き換え（adapt.yaml）

- BGP の `timers`・`default-local-preference` は、VRF が空の行だけに書けます。`aggregate-address` と `distance` は、`address-family ipv4 unicast` の下に書きます（CRM の実行モード）
- **OSPF の「優先度（distance）」**（経路ぜんぶの 1 つの値。Cisco の `distance <数>`）は、種類ごとの 3 つの列に写して `distance external … inter-area … intra-area …` と書きます（同じ意味なので、知らせません）
- **BGP の「優先度（自分で作った経路）」**（Cisco の `distance bgp` の 3 つ目）は、当たる設定がありません。200（Cisco の既定）なら知らせずに外し、ほかの値は外して G-614 で知らせます
- 「外すコミュニティ」は、コミュニティを足す行（`additive`）か、外すだけの行に書けます。置き換える行（`additive` のない `set community <値>`）と一緒には書けません（理由を付けて止まります）
- **書けないもの**（理由を付けて止まります）: 「条件: ネクストホップ（ACL）」（プレフィックスリストで見ます）、「条件: 経路の種類」、「合った後に続けて見る順番」（最初に合った行で終わります）、ネイバーの「受信 / 送信の AS パスのリスト」「受信 / 送信フィルタ（ACL）」、OSPF の「経路表に入れる経路の絞り込み（ACL）」、2 つ以上の IPv6 のネクストホップ
- **BGP の「ネイバーの変化を記録」**（Cisco の `bgp log-neighbor-changes`）は、当たる行がありません。外して G-614 で知らせます（経路には影響しません）
- **書けない列**（値があれば G-602）: 方針の拡張コミュニティ（ルートターゲット・SoO）、ネイバーの「デフォルト経路の広告の条件」「受け取る経路数の上限」と関連の 3 列・「weight」「拡張コミュニティを送る」、OSPF の「通過させない（最大メトリックで広告）」

### 読まない行（「読めなかった」として画面に出ます）

| 行 | 理由 |
|---|---|
| 空白を含む `neighbor <アドレス> password <値>` | 秘密の値に空白は入れられません（空白のある値は「機器が暗号化した形」として扱うため。別紙 A 3.26） |
| OSPF の `originate-default … tag <数>` | CRM の IPv4 の OSPF の `originate-default` の入力形式に `tag` がありません（機器に無い形です） |

BGP の `originate-default [always]`・`multipath`・`redistribute-internal`・`bgp listen limit`・`neighbor … connect-interval`・`outgoing-interface`・`send-capability`、OSPF の `distance … nssa-external`・`virtual-link` の残りの語（鍵は「行の中の秘密」）は、かたまりの「機種固有の設定」として読みます（「読まないと分かっていた行を読む」の節。`cluster-id`・`default-metric`・`neighbor … passive` は、前から表の列に読んでいます）。

### 公開資料で確かめられず、読まないもの

公開資料で書き方か意味を確かめられなかったもの、機器に無い形です。どれも「読めなかった」として画面に出ます（黙って落としません）。ワイルドカードのアクセスリスト・とびとびの NAT のプールは、2026-12-04 から機種固有の設定として読みます（仕様書 14.44.1）。

| 書き方 | 探した資料と、読まない理由 |
|---|---|
| VRF の中の IPv6 の経路（`ipv6 route vrf …`） | 機能説明書 2.17 の VRF 機能の対応状況の一覧に「IPv6 はルーティング機能を含めて VRF 未対応です」とあります。機器にない設定なので、読み書きしません |
| MAP-E の規則を手で書く形（Cisco の `nat64 map-e domain …`・`basic-mapping-rule` に当たるもの） | この機器の MAP-E は、事業者を選んで規則を自動でもらう形（`tunnel mode map-e jpix\|ocn\|ocn-fixed`。CRM 12 章、FD 2.33.10）だけで、規則を手で書く行がありません。Cisco の規則の値を書く先がなく、事業者の規則に置き換えると値が使われないまま別の規則で動くので、置き換えもしません |
| OSPFv3 の認証・バーチャルリンク | CRM 10 章の OSPFv3 のコマンド一覧にありません（Cisco の OSPFv3 の認証を書こうとすると止まります） |

### 確かめていないこと

- **running-config での形。** ピアグループの下の行の字下げと順番（FD の設定例の形で読みます）、`distance` と `area … virtual-link` の語の順（CRM の入力形式の順で書きます）、`set community … additive delete …` の表示は確かめていません
- **ルートマップと IPv6 のリストの順番。** IPv6 のプレフィックスリスト・フィルタは、ルートマップより後ろに書いています（IPv6 の節をまとめて BGP の後ろに書くためです）。ルートマップが、まだないリストの名前を指せるかどうかは、資料では確かめられていません。投入で弾かれる場合は、IPv6 のリストを先に入れてください
- **VRRP の版 3。** running-config での行の順（`vrrp <番号> ipv6` の行と `priority` などの順。どの順でも読みます）、リンクローカルを先に書く必要があるか（生成では先に書きます）。`action … ip decrement-vrrp-priority <番号>` が IPv6 のグループに効くか（番号は IPv4 と IPv6 で重ならないので効く見込みはありますが、`ip` の語があり、資料に IPv6 の例がありません。読み書きしません）
- **OSPF の `distribute-list` の向き。** CRM の説明（「ルーティングテーブルに内容を格納する時、フィルタリングに使用」）から、Cisco の `distribute-list … in` と同じ「経路表に入れる側」として読んでいます

## RIP と RIPng（別紙 A 3.27）

構文は CRM の 10 章（RIP・RIPng）で確かめました。**実機の出力では確かめていません。** 見本は `tests/import/rip/`・`tests/render/rip/`・`tests/render/rip_adapt/` です。

### 読める行と入る表

| 分野 | 読める行 | 入る表・列 |
|---|---|---|
| RIP・RIPng のプロセス | `ip router rip`・`ipv6 router rip` の下の `[no] auto-summary`（RIP だけ）、`default-metric <数>`（RIP だけ）、`distance <数>`、`distribute-list prefix <名前> in\|out`、`originate-default [<メトリック>]`、`timers <更新> <無効> <消すまで>`（RIP だけ）、`redistribute connected\|static\|ospf <番号>\|bgp [metric <数>] [tag <数>] [route-map <名前>]` | rip_processes・rip_redistribute（種類 ipv4・ipv6） |
| IF | `ip rip enable`・`ipv6 rip enable`、`[no] ip rip send`・`receive`（RIPng も同じ形）、`ip rip send version 1\|2\|1 2\|compatible`、`ip rip receive version 1\|2\|1 2`、`ip rip authentication text <鍵>`、`ip rip metric-offset`・`split-type`・`summary-address`・`originate-default [<メトリック>]`・`distribute-list prefix <名前> in\|out`（RIPng は `ipv6 rip …` の同じ形） | rip_interfaces |

### 読み方の決まり

- `ip rip send version compatible` は、「版 2 をブロードキャストで送る」（Cisco の `ip rip v2-broadcast`）として入れます
- `timers` の 3 つ目（無効になってから消すまで）は、「無効とみなすまで」を足した値（最後の更新から消すまで）にして入れます
- 「クラスの境目で集約する」は、既定がメーカーで逆なので、取り込みでは必ず値が入ります（この機器の既定はしない）

### 生成

- 版はプロセスに書く列ですが、この機器は IF ごとに書くので、IF の「送る版」「受ける版」が空の IF に、プロセスの版を書きます
- **置き換えて知らせるもの（G-614）**: 「既定を『送らない』にする」は、「送る」が空の IF の行を「送らない」にして書きます。「より良い経路を受け付けない時間」（Cisco だけ）は外します
- **書けないもの（理由を付けて止めます。G-601）**: 認証の md5、RIPng の「クラスの境目で集約する」・再配布のメトリックの既定・タイマ（RIPng にない設定です）、RIPng の再配布の元 bgp
- **書かない列（値があれば G-602）**: 「デフォルト経路の広告の条件」（Cisco のルートマップ）

### 読まない行（「読めなかった」として画面に出ます）

| 行 | 理由 |
|---|---|
| VRF の中の RIP | 機器に機能がありません（機能説明書 2.17 の対応状況の一覧で、VRF の RIP は「×」です） |

`ip rip neighbor`・`send unicast`・`send-default`・`receive-default`・IF の `originate-default <ネクストホップ>`・`summary-address … send-all` は、IF の下の「機種固有の設定」として読みます（「読まないと分かっていた行を読む」の節）。

## IPsec

読める行は「対応一覧」の「トンネル・IPsec・L2TP」です（別紙 A 3.20）。扱う形は、トンネル IF 型（IKE の版 1 と版 2）、トンネル IF を使わない方式 policy（版 1）、L2TP/IPsec の受け口を守る IPsec、IPsec で守る EtherIP です。認証は事前共有鍵だけです。見本は `tests/import` の `ipsec2`・`ipsec_lists`・`ipsec_more`・`ipsec_policy`・`ipsec_rest`・`ipsec_third`・`etherip_ipsec`、`tests/render` の `ipsec`・`ipsec2`・`ipsec_adapt`・`ipsec_failed`・`ipsec_lists`・`ipsec_more`・`ipsec_policy`・`ipsec_rest`・`ipsec_third`・`ipsec_third_failed`・`etherip_ipsec`、2 メーカーの間は `internal/ops/testdata/ipsec_h2` です。

### 読み方の決まり

- **IPsec のトンネル IF 型。** マップが指すアクセスリストの 1 行目が「すべて許可（`permit ip src any dest any`）」のときだけ読みます。それ以外は「読めなかった」に戻ります。行の名前はトンネル IF の名前です。**その 1 行目は、アクセスリストの表（acl_entries）から外します。行が残らなければ、リスト（acls）も外します**（フィルタ・NAT・SNMP も使っているリストは、そのまま残します）。トンネル IF の下の行は `ipsec policy tunnel <マップ名>` と、後ろに `out` が付いた形の両方を読みます
- **相手・ID・鍵・寿命（IKE 版 1）。** 相手は、アドレス・`any`（`ipsec dynamic-map`）・名前（`peer-fqdn-ipv4`）のどれかで、相手アドレスの列にそのまま入れます。動的なマップは、`ike <ポリシー>` が指す IKE のポリシー（書いていなければ、相手が `any` のポリシー）とつなぎます。`ike local-id`・`ike remote-id` は、自分の ID・相手の ID に「種類:値」で入れます（`user-fqdn` は email）。`key-type hex` の鍵は「鍵の書き方」が hex です。`ike nat-traversal` は、ポリシーを指した行があればその行のもの、なければ機器全体のものを読みます（`keepalive` は「NAT 越えの維持間隔」、`force` は「NAT 越えを必ず使う」）。`lifetime both <秒> <キロバイト>` は、有効時間と有効量の両方に入れます
- **相手が any の IKE ポリシーが 2 つ以上ある機器**の、IKE ポリシーを指さない `ipsec dynamic-map` は、行にしません（どのポリシーとつなぐかを決められないため。「読まない行」）
- **`ipsec dynamic-map` の `ike-binding`。** `ike <ポリシー>` と同じく IKE のポリシーを指し、「この IKE の相手だけに使う」（ike_bind）を true にします
- **IPsec の IKE 版 2。** トンネル IF の `ikev2 peer`（か `ikev2 peer-fqdn-ipv4`）の行が、ipsec_tunnels の 1 行になります（版は 2）。**トンネルが自分で言わないことは、割り当てたプロファイル（`ikev2 binding`）から、それにもなければ既定のプロファイル（`ikev2 default-profile`）から、項目ごとに読みます。** どこにもない項目は空です（IKE の暗号・ハッシュ・DH グループ・PRF、ESP の暗号・ハッシュ、PFS は、空なら機器が持つ候補に任せる。別紙 A 3.20）。鍵は `ikev2 authentication psk id …` の行を ID で引きます: 自分の鍵は自分の ID（`local-authentication psk id …`。ID がなければ、`ikev2 source-address` のアドレスか、その IF のアドレス）、相手を確かめる鍵は相手の ID（`ikev2 peer … id …`。ID がなければ相手のアドレス、名前の相手なら名前）の行です。2 つの鍵が同じなら「相手を確かめる鍵」は空です。鍵が見つからない・片方が hex で片方が文字のときは「読めなかった」に戻ります。`ikev2 peer <アドレス>` は tunnels の宛先、`ikev2 source-address` は送信元にも入ります。`ikev2 connect-type auto` は「いつもつないでおく」の有効、`trigger` は無効です。`dpd` だけの行は 10 秒（機器の既定）、`retransmit count <回数> interval <秒>` は相手監視の再送回数・再送間隔（IKEv2 のメッセージ全部の再送なので、相手監視が無くても読みます。CRM p.13-62。2026-12-04 までは相手監視があるときだけ読み、無いトンネルでは「読めなかった」に戻っていました）。`negotiation-direction` は「IKE を始める側」（ほかの項目と同じく、IF → 割り当てたプロファイル → 既定のプロファイルの順）
- **候補を並べた設定。** IKE の版 1: `ike policy … <プロポーザル>,<プロポーザル>,…`（4 つまで）と `ipsec autokey-map`（`ipsec dynamic-map`）`… <プロポーザル>,<プロポーザル>,…`（8 つまで。どちらも機器の上限です）の 2 番目以降は、「IPsec 追加の提案」（ipsec_proposals。段 ike・段 ipsec、順番 20・30…）の行になります。何も書いていないプロポーザル（`ike proposal <名前>` だけ）も 1 行です（値は空 = 機器の既定）。上限を超えて並べた行は「読めなかった」です。IKE の版 2: `sa-proposal enc aes-cbc-256 aes-cbc-128` のように 1 行に並べた値は、1 つ目が IPsec の行、2 つ目以降がその行の「IKE 暗号（追加）」などの「（追加）」の列に入ります（`sa-proposal` の enc・integrity・prf・dh、`child-proposal` の enc・integrity、`child-pfs`。トンネル・プロファイル・既定のプロファイルのうち、1 つ目の値を読んだ所の並びを読みます）
- **IPsec の方式 policy（トンネル IF を使わない形）。** マップを、トンネル IF でないインタフェースに `ipsec policy tunnel <マップ>`（トンネルモード）か `ipsec policy transport <マップ>`（トランスポートモード）で当てた設定は、**マップの名前を行の名前にした、方式 policy の行**になります（自分側 IF は、そのインタフェース）。マップのリストの `permit` の行が対象通信（ipsec_selectors）で、`ip`・`udp`・`tcp`、ポートは `eq <番号>`、`any` は 0.0.0.0/0 です（1 行だけの「すべて許可」は、対象通信の行にしません）。**リストに、対象通信にできない行（`deny`、`icmp`、`eq` 以外のポート、`dscp`・`precedence`）が 1 行でもあるか、リストをほかのマップも使っているか、マップを 2 つ以上のインタフェースに当てていると、行にせず「読めなかった」に戻します。** 写したリストは、アクセスリストの表から外します（トンネル IF 型と同じ決まり）。メーカーは、この形（FD 2.35.2 の (b)）より、トンネル IF を使う形を勧めています
- **L2TP を守る IPsec（L2TP/IPsec の受け口）。** LNS のトンネル IF（`tunnel mode l2tp-lns ipsec`）が `ipsec policy transport <マップ>` で指すマップは、**方式 policy・相手アドレス any・IPsec のモード transport の行**になります（行の名前はマップの名前。自分側 IF は空）。LNS の行（l2tp_groups）の「IPsec の設定名」が、この行の名前です。動的なマップに `ike <ポリシー>` がなければ、相手が `any` の IKE のポリシーとつなぎます（そのポリシーが 1 つだけのとき）
- **マップが相手に伝える範囲（フェーズ 2 の ID）。** トンネル IF に当てたマップの `ipsec local-id <マップ> …`・`ipsec remote-id <マップ> …` は、そのトンネルの IPsec の行の対象通信（ipsec_selectors）の 1 行になります（順番 10。書いていない側は 0.0.0.0/0 = リストの any）。アドレスだけの形はホスト（/32）として読みます。**`/32` と書いた形と IPv6 は読みません**（アドレスだけの形とは、相手に送る ID の種類が違い、表では見分けられないため）。方式 policy のマップに付いた `ipsec local-id`・`remote-id` は読みません（その行だけ「読めなかった」に残ります）
- **IKEv2 のトラフィックセレクタ。** `local-ts ipv4 …`・`remote-ts ipv4 …`（プロファイルの下。トンネル IF の下は `ikev2 local-ts …`）も、そのトンネルの対象通信の 1 行になります。読むのは、ネットワーク（`address <ネットワーク/長さ>`）、`protocol tcp｜udp`（番号の 6・17 も）、ポート 1 つ（`port <番号> <同じ番号>`）です。アドレスの範囲・ポートの範囲・ほかのプロトコル・`ipv6` は「読めなかった」です。自分側と相手側でプロトコルが違う組は、行にしません
- **相手監視の送り方。** この機種は選べません。版 1 は on_demand（通信がないときだけ聞く）、版 2 は periodic（いつも間隔ごとに聞く）を、相手監視のある行に入れます（FD 2.38 章）
- **IPsec で守る EtherIP のトンネルの行は、IPsec の行と一緒に作ります。** IPsec の行を作れないとき（マップのリストが「すべて許可」の 1 行でない、鍵が見つからない、`with-id-payload` がない など）は、`tunnel mode ether-ip ipsec` の行ごと「読めなかった」に残ります（IPsec のない EtherIP として読んでしまうと、守られていない設定が黙ってできるため）。設定事例集の版 1 の例の形（マップのリストが両端のアドレスどうしの 1 行、`ipsec local-id`・`remote-id` が `/32`）は、この決まりで「読めなかった」のままです（`/32` の ID を表せません）
- **`with-id-payload`** は列にしません。EtherIP のトンネルの下の `ipsec policy transport` に付いた形だけを読み、その形の行にいつも書きます
- **VRF は、内側だけです。** この機種は、トンネルの中を VRF にできます（FD 2.17 の表「IPsec / ダイナミック VPN Inner 対応（トンネル内を VRF 化）○」）。トンネルの外側（暗号化した通信が通る側）は VRF にできません（同じ表の「IPsec Outer 対応（トンネル外を VRF 化）×」）

### 生成

| 項目 | 書き方 |
|---|---|
| トンネル IF（種類 ipsec） | **IKE の版 1 の行は `tunnel mode ipsec` と `ipsec policy tunnel <マップ名> out` だけを書き、送信元・宛先・鍵・監視は読みません**（NEC IX の IKE 版 1 の IPsec のトンネルには、その行がありません。値があれば G-602。セルを空にしてください。別メーカーのデータの宛先・送信元は、下の置き換え）。**IKE の版 2 の行は `tunnel mode ipsec-ikev2` と書き、送信元を `ikev2 source-address <アドレスか IF>` として書きます。宛先は IPsec の相手アドレスと同じでなければ止まります**（空でもかまいません） |
| IPsec（IKE 版 1・トンネル IF 型） | 事前共有鍵だけ（ほかは止まります）。トンネル IF `Tunnel<数>.0` の行ごとに、設定事例集の形で書きます: `ip access-list sec-<数> permit ip src any dest any`、`ike proposal ike-prop-<数> encryption … hash … group … [lifetime <秒>]`、`ike policy ike-<数> {peer <相手>｜peer any｜peer-fqdn-ipv4 <名前>} key <鍵> [key-type hex] [mode main｜aggressive] ike-prop-<数>`、`ike local-id`・`ike remote-id ike-<数> <種類> <値>`（ID があるとき。email は `user-fqdn`）、`ike keepalive ike-<数> <秒> [<回数>]`（相手監視の間隔があるとき）、`ipsec autokey-proposal ipsec-prop-<数> esp-… [esp-…] [ah-…] [lifetime time <秒>｜lifetime both <秒> <キロバイト>]`、`ipsec autokey-map ipsec-<数> sec-<数> {peer <相手>｜peer-fqdn-ipv4 <名前>} [pfs off｜<ビット数>] ipsec-prop-<数>`（相手が any なら `ipsec dynamic-map ipsec-<数> sec-<数> [pfs …] ike ike-<数> ipsec-prop-<数>`。「この IKE の相手だけに使う」が有効なら `ike` の代わりに `ike-binding`）。**対象通信の行が 1 つあるトンネル IF 型の行**（相手に伝える範囲。Cisco の `tunnel protection ipsec policy ipv4` から来ます）は、マップの後ろに `ipsec local-id ipsec-<数> <自分側>`・`ipsec remote-id ipsec-<数> <相手側>` を書きます（0.0.0.0/0 の側は書きません。/32 はアドレスだけで書きます。2 行以上、プロトコル・ポート付きは止まります）。有効量（キロバイト）は、有効時間がないと止まります。IPsec のモード transport は止まります（方式 policy の行にします。EtherIP を守る行だけは transport です） |
| IPsec（IKE 版 1・方式 policy） | 行の名前をマップの名前にします（半角の英数字・`-`・`_` で 30 字まで。**「/」は「-」に置き換えて書きます**: Cisco の `CMAP-A/10` は `CMAP-A-10`。往復の確認は、名前でなく中身で行を合わせます）。ほかの部品は、方式 policy の行の順に `p1`・`p2`… と番号を付けます: `ip access-list sec-p<数> permit ip｜udp｜tcp src <自分側> [sport eq <ポート>] dest <相手側> [dport eq <ポート>]`（対象通信の行ごとに、順番の小さい順。行がなければ「すべて許可」の 1 行。順番が 10・20・30… でないときだけ、先に `ip access-list sec-p<数> sequence-mode 10` を書いて行に番号を付けます。この機種が行に番号を持つのは、シーケンス番号指定モードのリストだけです。FD 2.52.1 の「アクセスリストのシーケンス番号指定」）、`ike proposal ike-prop-p<数> …`、`ike policy ike-p<数> …`、`ipsec autokey-proposal ipsec-prop-p<数> …`、`ipsec autokey-map <行の名前> sec-p<数> peer … ipsec-prop-p<数>`（相手が any なら `ipsec dynamic-map <行の名前> sec-p<数> … ipsec-prop-p<数>`）。自分側 IF（必須。トンネル IF は止まります）の下に、IPsec のモードが transport なら `ipsec policy transport <行の名前>`、ほかは `ipsec policy tunnel <行の名前> out`。同じ自分側 IF の行は、トンネルモードならいくつでも並べて書きます（取り込みも、マップごとに読みます）。トランスポートモードの行は 1 つの IF に 1 つまでで、2 つ目は止まります（取り込みが読めるのが 1 つのため）。IKE の版 2 の行は止まります（この機種の IKEv2 はトンネル IF 型だけです） |
| L2TP を守る IPsec | LNS の行の「IPsec の設定名」が指す行（方式 policy・相手 any・モード transport。違えば止まります）を、上の方式 policy の形の動的なマップとして書き、受け口のトンネル IF の下に `ipsec policy transport <行の名前>` を書きます（FD 2.36.4 の設定例の形） |
| IPsec（IKE 版 2） | 方式は tunnel_if だけ、事前共有鍵だけ。先に、鍵を ID ごとに 1 行ずつ書きます: `ikev2 authentication psk id <種類> <値> key char｜hex <鍵>`（自分の ID に「事前共有鍵」、相手の ID に「相手を確かめる鍵」。空なら事前共有鍵。同じ ID で鍵が違う行があると止まります）。**自分の ID が空の行は、トンネルの送信元（アドレスか、アドレスを持つ IF）から自分のアドレスを決めて、`id ipv4 <アドレス>` の鍵として書きます。決まらなければ止まります。** 相手の ID が空なら、相手のアドレス（`id ipv4`）か名前（`id fqdn`）です。相手が any の行は、相手の ID が要ります。続けて、行ごとに `ikev2 profile ikev2-<数>` を書きます（値がある項目だけ）: `child-lifetime`、`child-pfs off｜<ビット数>`、`child-proposal enc`・`integrity`、`dpd interval <秒>`、`ipsec-mode transport`、`local-authentication psk [id <種類> <値>]`、`nat-traversal [keepalive <秒>] [force]`（無効なら `nat-traversal off`）、`negotiation-direction <値>`（「IKE を始める側」。版 1 の行に値があると止まります）、`retransmit count <回数> interval <秒>｜backoff`（相手監視の間隔が無くても書きます）、`sa-lifetime`、`sa-proposal dh`・`enc`・`integrity`・`prf`。トンネル IF の下に `tunnel mode ipsec-ikev2`、`ikev2 binding ikev2-<数>`、`ikev2 connect-type auto｜trigger`（「いつもつないでおく」に値があるとき）、`ikev2 peer <相手>｜any authentication psk [id …]`（名前なら `ikev2 peer-fqdn-ipv4`）、`ikev2 source-address`。**「（追加）」の列の値は、1 つ目の値に続けて同じ行に並べます**（`sa-proposal enc aes-cbc-256 aes-cbc-128` など。1 つ目の値が空だと止まります）。**対象通信の行が 1 つある行**は、プロファイルに `local-ts ipv4 [protocol tcp｜udp] [address <自分側>] [port <番号> <番号>]`・`remote-ts ipv4 …` を書きます（0.0.0.0/0 でプロトコルもない側は書きません。2 行以上は止まります） |
| IPsec の追加の提案 | ipsec_proposals の行を、順番の小さい順に、IKE の版 1 の行に書きます（番号そのものは書きません）。段 ike は `ike proposal ike-prop-<数>-2`（`-3`・`-4`。全部で 4 つまで）、段 ipsec は `ipsec autokey-proposal ipsec-prop-<数>-2`…（全部で 8 つまで）を作り（値のある項目だけ）、ポリシーとマップの最後に `ike-prop-<数>,ike-prop-<数>-2,…` とカンマで並べます。上限を超えると止まります |
| IPsec の相手監視 | 版 1 は `ike keepalive`（間隔と回数）、版 2 は `dpd interval` と `retransmit`（回数と間隔の組）。版 1 の再送間隔は書けません（値があれば G-602） |
| IPsec の NAT 越え | 版 1: 版 1 の全部の行が有効で、維持間隔・「必ず使う」も同じなら、機器に 1 行（`ike nat-traversal [keepalive <秒>] [force]`）を書きます。行によって違うときは、有効な行ごとに `ike nat-traversal policy ike-<数> …` を書きます。「無効」と書いた行は止まります（行がないことが無効です）。版 2: プロファイルの下に `nat-traversal …`、無効なら `nat-traversal off` |
| IPsec で守る EtherIP | 種類が etherip のトンネルを指す IPsec の行（方式 tunnel_if）があれば、トンネル IF に `tunnel mode ether-ip ipsec` と `ipsec policy transport ipsec-<番号> with-id-payload`（版 1）、`tunnel mode ether-ip ipsec-ikev2` と `ikev2 …` の行（版 2）を書きます。**その行の「IPsec のモード」が transport でなければ止まります**。守られる EtherIP のトンネルは、`tunnel source`・`tunnel destination` を書きません |
| ESP の認証を使わない | 「ESP ハッシュ」の `none`: 版 2 は `child-proposal integrity off`。**版 1 は止まります**（プロポーザルに「使わない」と書く語がありません） |
| 暗号化して保存した鍵 | 鍵が `secret <値>` の行: 版 1 は `key <値> key-type secret 1`、版 2 は `key secret <値>`。別メーカーの形（`6 <値>` など）は止まります（G-601。平文を入れ直します） |
| VRF | **「外側の VRF」のある行は止まります**（FD 2.17）。**「内側の VRF」のある方式 policy の行も止まります**（VRF で IPsec を使う形として資料にあるのは、トンネル IF 型だけです。方式を tunnel_if にして、トンネル IF の「VRF」に書きます） |
| 相手が any のトンネル IF 型 | Cisco の仮想テンプレートから来た行は、動的なマップ（版 1）か `ikev2 peer any`（版 2）で書きます。**この機種のトンネル IF 1 つがつなぐ相手は 1 つ**なので、相手の数だけ行とトンネル IF を足してください（パックは増やしません。版 2 は相手の ID が要ります） |
| IPsec の名前 | プロポーザル・ポリシー・マップ・アクセスリストの名前は、表に列がないのでパックがトンネルの番号から決めます。取り込んだ元のコンフィグの名前は引き継ぎません。ACL の表に `sec-<数>` という名前のリストがあると止まります |
| IPsec で書けない値 | 自分側アドレス、トンネル IF 型の行の自分側 IF（値があれば G-602）、版 1 の DH グループ dh15 以上・暗号 GCM、版 2 の DH グループ dh16 以上（新しいメーカーに同じ語がないエラー G-603）。版 2 の AH ハッシュ・有効量（キロバイト）・IKE のモード、版 1 の PRF・相手を確かめる鍵・「いつもつないでおく」（値があれば G-602）。「予備の相手」（Cisco の 2 つ目以降の `set peer`。この機種のマップ・IKE のポリシーは相手を 1 つだけ持ち、当たる書き方を資料で見つけられていません。値があれば G-602）。表「IPsec の全体設定」（Cisco の機器全体の行）と、「同じ NAT の後ろの端末を見分ける」「つなぎ直しは最初の相手から」も、この機種に当たる行がなく、値があれば G-602 です。方式 policy で IKE の版 2 の行、版 1 の行の「（追加）」の列は止まります |

### 置き換え（adapt.yaml。G-614 で知らせます）

- **相手監視の送り方**はこの機種では選べないので、違う値（版 1 の periodic、版 2 の on_demand）は、機種の送り方に置き換えます。**版 2 で再送間隔だけがある行**は、回数を機種の既定の 3 回として書きます
- **版 2 の行の追加の提案**（Cisco の 2 つ目以降の IKEv2 プロポーザル・トランスフォームセット）は、値を「（追加）」の並びに足して書きます（この機種の IKEv2 は、候補を値の並びで持ち、並べた値のどの組み合わせでも折り合うので、行に書いた組み合わせより広くなります）。有効時間・有効量・AH ハッシュのある行は足せず、止まります
- **トンネルの「宛先」と「送信元」（版 1）。** 「宛先」が IPsec の相手アドレスと同じなら書かず（知らせません）、「送信元」は書かずに知らせます（この機種の IKE 版 1 のトンネルは、どちらも持ちません）。トンネルの「宛先（名前）」が IPsec の相手の名前と同じなら、書きません（相手は `peer-fqdn-ipv4` に書きます。知らせません）
- **L2TP を守る IPsec の行の「自分側 IF」**（Cisco がクリプトマップを当てる IF）と、**UDP 1701 を選ぶ対象通信の行**は、知らせずに外します（この機種は、L2TP だけが通る受け口のトンネル IF に当て、リストは「すべて許可」で書きます）。ほかの対象通信の行は、外して知らせます

置き換えではありませんが、Cisco から書き換えたトンネル IF 型の行は「いつもつないでおく」が空です（Cisco に、その行がないため）。NEC IX では「通信があったときにつなぐ」になります。いつもつないでおくなら、セルに有効を書いてください。

## L2TP

読める行は「対応一覧」の「L2TP（LNS）」「L2TP（LAC）」「PPPoE を受ける側（LAC の配下）」です（別紙 A 3.21）。**L2TPv3 は、この機器にありません**（FD の対応していない機能の一覧）。L2 をつなぐのは EtherIP です（「インタフェースとトンネル」「IPsec」の節）。見本は `tests/import/l2tp`、`tests/render` の `l2tp`・`l2tp_adapt`・`l2tp_failed`・`l2tp_unused` です。

### 読み方の決まり

- **L2TP の LNS は、PPP プロファイルが 1 行になります。** `tunnel mode l2tp-lns ipsec` のトンネル IF が `ppp binding` で指すプロファイルが行で、同じプロファイルを指すトンネル IF を「受け口の IF」に並べます（NEC IX は、同時につなぐ数だけトンネル IF を持ちます）。`ipsec policy transport` のないトンネル IF は行を作りません（LNS は IPsec と組でしか動きません）。パスワード・無通信で切る時間・IPsec の設定名がトンネル IF によって違うと、後の IF の値を使い、取り込みの警告を出します
- **L2TP の LAC は、URL リストの名前が行の名前になります。** PPPoE を受ける IF の `pppoe l2tp interface <トンネル IF> url-list <名前>` から、トンネル IF（`tunnel mode l2tp-lac ip`・`tunnel destination`）と URL リストをたどります。たどれないトンネル IF・URL リストの行は「読めなかった」に戻ります。運ぶドメインは、リストの `permit domain *<名前>`（後ろが一致）の `*` を除いた名前です。Cisco の `domain <名前>` は接続 ID の `@` の後ろ全体と比べるので、意味は同じではありません
- **「トンネルの認証」は、`l2tp password` があれば有効、なければ無効として読みます**（「確かめていないこと」）。`l2tp password secret <値>`（暗号化した形）は、「トンネルのパスワード」に `secret <値>` の形のまま入れます
- **L2TP を守る IPsec**（`ipsec dynamic-map`、相手が `any` の `ike policy`、`ike nat-traversal` など）は、IPsec の規則が読みます（「IPsec」の節）。L2TP の規則は、トンネル IF の下の `ipsec policy transport <名前>` の名前を読みます。IKE のポリシー・プロポーザルの行がそろっていない設定（見本の `tests/import/l2tp/input.txt`）では、動的なマップの行は「読めなかった」です

### 生成

| 項目 | 書き方 |
|---|---|
| L2TP（LNS） | `ppp profile <行の名前>` に `authentication request <認証>`（必須）、利用者ごとの `authentication password <接続 ID> <パスワード>`、`lcp pfc`・`lcp acfc`・`ipcp ip-compression`（いつも書きます）、利用者ごとの `ipcp provide-static-ip-address`、`ipcp provide-ip-address range`、`ipcp provide-remote-dns`（2 つまで）。受け口の IF（トンネル IF。インタフェースの表に行が要ります）ごとに `ppp binding <行の名前>`、`tunnel mode l2tp-lns ipsec`、`ipsec policy transport <IPsec の設定名>`（**必須**。空なら G-606）、`l2tp password plain`（`secret <値>` の形はそのまま `l2tp password secret <値>`）、`l2tp session idle-time` |
| L2TP（LAC） | `url-list <行の名前> permit domain *<ドメイン>`（運ぶドメインの数だけ。必須）。受け口の IF（トンネル IF を 1 つ）の下に `tunnel mode l2tp-lac ip`、`tunnel destination <アドレス>`（アドレスの形でなければ `tunnel destination fqdn <名前>`）、`l2tp password plain`、`l2tp session idle-time`。PPPoE を受ける IF（必須）の下に `pppoe l2tp interface <トンネル IF> url-list <行の名前>`。「利用者の認証」があれば、その IF を PPPoE サーバにする行（`encapsulation pppoe`・`auto-connect`・`pppoe server`・`ppp binding <名前>-pppoe`）と、そのプロファイル（`authentication request <認証>`）も書きます。空なら書きません（追加コンフィグに書きます） |
| L2TP で書けない値 | L2 延伸（L2TPv3）の行は、理由を付けて止まります（機器にありません）。利用者の認証 `mschap_v2`（G-603）、「トンネルの認証」が有効で「トンネルのパスワード」が空の行、31 字を超える名前・パスワードも止まります。「相手の名前」「自分の名前」は書く行がなく、値があれば G-602 |

### 置き換え（adapt.yaml。G-614 で知らせます）

- LNS の受け口の IF が 1 つのときは、同時に 1 台しかつなげないことを知らせます（値は変えません）

## 別メーカーのスイッチ（NEC QX）のデータを書くとき

NEC QX のパック（`nec_qx`）のデータにある列（別紙 A 3.4・3.22・3.24）を、NEC IX で書くときの決まりです（`adapt.yaml` の `sw.stp.qx`・`user.services` など。置き換えは G-614 で知らせます。試験は `tests/render/other_switch`）。

| 元のデータ | NEC IX での書き方 |
|---|---|
| 「スパニングツリーを使う」「優先度（機器全体）」 | 書きません（NEC IX にスパニングツリーはありません） |
| ユーザの「使える接続方式」 | 書きません（ユーザごとに方式を決める行がありません） |
| VLAN の「説明」 | VLAN の定義ごと書きません（「VLAN とスイッチ」の節） |
| 機器が保存した形の値（SNMP コミュニティ・回線パスワードの `cipher …`・`hash …`）、「パスワードの形」が encrypted の特権パスワード、OSPF の認証 hmac_md5、スイッチポートのモード hybrid | エラー（G-601）で止めます |
| 別紙 A 3.24 のほかの列（SNMP ユーザ・NTP の認証・MSTP・ポートミラーなど） | 書きません（G-602） |

## ゾーンのファイアウォール（置き換え。別紙 B 12.4.1）

Cisco のゾーンのファイアウォールと古い検査（CBAC）の行（別紙 A 3.33 の 8 つの表）を、置き換え（`adapt.yaml` の `zfw.*`）が、この機器のフィルタに書き直します。計画はテンプレート `templates/zfw_plan.j2` が作り、手順はその項目を読んで ACL・ACL の行・IF のフィルタ・時間を足し、最後にゾーンの表の行を外します。置き換えた中身は G-614 で知らせます。

この機器のフィルタの動き（FD 2.30）: IF のその向きにフィルタが 1 つでもあれば、番号の小さいフィルタから見て、最初に当たった行で通すか捨てるかが決まり、どれにも当たらなければ捨てます。フィルタの無い向きは全部通します。動的フィルタ（CRM 24-6、FD 2.30.2 の「アクセスリストを利用したダイナミックフィルタ」）は、指す ACL に合った通信を通し、送信元と宛先（ポート）を入れ替えた戻りの通信を、同じ IF の逆の向きで通します（FTP はデータの通信も開けます）。Cisco は、ゾーンの間の通信を、ゾーンの組のポリシーが通すものだけ通します（組が無ければ捨てる）。既定が逆なので、置き換えは「通る通信が広がる所を作らない」ことを第一にします。

| Cisco | この機器での書き方 | 知らせる・止める |
|---|---|---|
| IF のあるゾーンが 2 つ | 片方のゾーン（F）の IF にだけ、入る向きと出る向きのフィルタを当てます。F は、もとから ACL の当たった IF が無い・アドレスが全部決まっている・検査の送信元、の順で選びます | 1 つは止めます |
| IF のあるゾーンが 3 つ以上（2026-12-03） | どのゾーンへの通信かを宛先のアドレスで見分けます（ゾーンのネットワーク = IF のネットワークと、そのゾーンの IF を出口とするスタティック経路の宛先。どれでもない宛先はデフォルト経路の出口のゾーン R へ）。ゾーン S の IF の入る向き: `zfs`（機器あて）→ `zfz<番号>`（ほかのゾーンのネットワークごとに、組のクラスを宛先で絞った行と「そこあては捨てる」、S のネットワークは通す、最後に組 S→R）。宛先のゾーン D の IF の出る向き（D への組に inspect があるとき）: `zfo<番号>`（機器のアドレスから）→ 組 S→D の inspect のクラスを送信元を S のネットワークに絞った動的フィルタ（pass のクラスは普通のリスト）→ `zfk<番号>`（R でないゾーンのネットワークから）→ 組 R→D → `zf-any`。機器を通る通信は入る向きと出る向きの両方のフィルタを通り、どちらもダイナミックフィルタを先に見ます（FD 12.1）。出る向きのフィルタは NAPT の前なので、送信元は変換前のアドレスです | 置き換えと、ゾーンを決めたネットワークを知らせます。同じゾーンの IF どうしはゾーンのネットワークあてだけ・R から R へ戻る通信は捨てる・出口の決まらないスタティック経路の宛先は捨てる、を知らせます。ネットワークの重なり・デフォルト経路の出口が 2 つのゾーン・ゾーンの IF の VRF・R でないゾーンのアドレスの決まっていない IF は止めます。経路制御で宛先を学ぶ R でないゾーンは、Cisco より広がらないと確かめられれば知らせ、確かめられなければ止めます（別紙 B 12.4.1） |
| アドレスが決まっていない IF（dhcp・negotiated。PPPoE の Dialer など） | ACL に IF の自分のアドレスを指す語がありません（CRM 24-3）。そのアドレスあての通信は「機器のほかのアドレスでもほかのゾーンのネットワークでもない宛先」として扱います。ゾーンが 2 つで G→self の組があれば、G の入る向きを `zfs` → `zfz`（F のネットワークあては通す → ほかは G→self の組）にします。3 つ以上では、R の入る向きの「どれでもない宛先」を R→self の組で絞ります | ほかのゾーンからそのアドレスあては、外側への組で絞ることを知らせます。機器あての組のほうが狭く、広がるときは止めます |
| F→G の組 | F の入る向き: 機器あての通信のリスト `zfs<番号>`、続けてポリシーのクラス | 検査を入る向きの動的フィルタで書いたことを知らせます（資料に入る向きの例がありません） |
| G→F の組 | F の出る向き: ポリシーのクラス。組が無ければ `zf-deny` | — |
| F→self・G→self の組 | `zfs<番号>`: クラスの条件の宛先を機器のアドレスに絞った行と、最後に「機器あては捨てる」。組が無ければ「機器あては全部通す」。G は入る向きに `zfs` と `zf-any`（アドレスが決まっていない IF があれば `zfz`。下の行） | アドレスの決まっていない IF は下の行 |
| inspect・pass・drop | 動的フィルタ `zfi<番号>`（プロトコルをまとめた ACL `zfa<番号>` か条件の ACL を指す）、その ACL、行を deny にした写し `zfd<番号>` | pass・inspect の ACL の deny の行を知らせます |
| `match protocol` | プロトコルとポートの表で ACL の行に（別紙 B 12.4.1） | 表に無いものは止めます。ほかの通信を開くもの（tftp・sip・h323 など）は知らせます |
| 検査の時間 | `ip access-list dynamic timer` の 6 つを、使われた検査の設定と古い検査の時間（空なら Cisco の既定）のいちばん短い値で | 知らせます |
| `ip inspect <名前> out`（古い検査） | その IF の出る向きに、規則のプロトコルの動的フィルタと `zf-any` | 知らせます。`in` は止めます |
| self から出る組・ゾーンに入れていない IF・ゾーンの IF の IPv6・`default` のゾーン・同じゾーンの組・条件を重ねたクラス・2 段のクラス・IPv6 の ACL・オブジェクトグループ・IF にもとからある ACL | 書けません | 止めます（理由を全部並べて 1 件） |

- 作る名前は `zf` で始まります（`zf-any`・`zf-deny`・`zfa`・`zfd`・`zfi`・`zfs`・`zfz`・`zfo`・`zfk` と番号）。ゾーンが 3 つ以上のとき、クラスの条件の ACL は宛先・送信元を絞った写しにするので、ほかで使っていなければ使われない ACL として残ります（V-210。知らせます）。同じ名前の ACL がもとからあり、中身が違えば止まります
- 止まったときは、ゾーンの表の行が残り、`templates/zone_fw.j2` も止まります（理由はほかの G-601）
- 確かめていないこと: 動的フィルタを入る向きに当てたときの戻りの通信、機器が自分で出す通信に出る向きのフィルタが効くか（どちらも、違っていれば通る通信が狭くなる側です。検証機で確かめてください）

## 読まない行（「読めなかった」として画面に出ます）

対応一覧にない行は、「読めなかった」として画面に出ます（黙って落としません）。2026-12-04 に、ここに挙げていた行のほとんどを読むようにしました（「読まないと分かっていた行を読む」の節。仕様書 14.44.1）。残っているのは次の行です。**「機器に機能がありません」と書いたものは、この機種では生成もできません。**

### 機器に機能がない・資料で形を確かめられない

| 行 | 理由 |
|---|---|
| インタフェースの `mtu` | 機器に機能がありません（CRM にあるのは `ip mtu`・`ipv6 mtu` だけで、どちらも読みます） |
| LLDP・CDP・スパニングツリー・LACP の行 | 機器に機能がありません（CRM に `lldp`・`cdp` のコマンドはありません。FD p.2-78、p.2-20）。別メーカーのデータは、外して知らせるか、「VLAN とスイッチ」の節の置き換えのとおりです |
| VRF の中の OSPF・RIP、VRF の中の IPv6 の経路 | 機器に機能がありません（FD 2.17 の対応状況の一覧で「×」、「IPv6 はルーティング機能を含めて VRF 未対応」） |
| AS パスのリスト、コミュニティのリスト、L2TPv3 | 機器に機能がありません（コミュニティはルートマップの行にじかに書きます。FD の対応していない機能の一覧に「L2TPv3 は対応しておりません」） |
| 動作（`permit`・`deny`）か番号を省いた `route-map` の行 | 入力では省けますが、省いたときに機器が何を補って表示するかを資料で確かめられていません（保存した文面には出ない見込みです）。その下の行も「読めなかった」になります |
| `service password-encryption` を入れた機器が表示する、暗号化した形の秘密のうち、下の節で読むもの以外 | 資料で形を確かめられたのは、`l2tp password secret`、IPsec の鍵の `secret`、PPP の `authentication secret-password 1`、`tunnel v6pv user … secret-password`、SNMPv3 の `secret` だけです（どれも読みます） |

2026-12-04 の 3 回目で、表の行と組で動く行（DHCPv6 のプロファイル・BGP のピアグループ・QoS の 2 段のかたまり・RA の `expire`・`infinity`・PPPoE の認証方式の食い違いと自分で終える PPPoE サーバ・VRRP の `csec` と版 3 の `authentication`・RIP を有効にしていない IF の RIP の行・割り当てたプロファイルの中の IKEv2 の行）も読むようにしました（「読まないと分かっていた行を読む」の節）。

## 確かめていないこと

資料に決まりが書かれていないか、見つけられなかった点です。実機の出力が手に入ったら、ここから確かめます。IPv6 は「IPv6」の節、ルートマップ・BGP・OSPF の細かい行は「経路制御・BGP・OSPF の残り」の節の「確かめていないこと」にあります。

### 全体と端末ログ

- running-config 全体でのブロックの並び順と、先頭行の並び
- 字下げの桁数（資料によって 1〜4 桁とばらつきます。何桁でも読めます）
- 末尾に終わりの印があるかどうか（ないものとして扱っています）
- 1 行に並ぶオプションの順（`ike proposal`、`ipsec autokey-map` など。コマンドリファレンスの構文の順で読んでいます）
- 端末ログ: プロンプトの形（`ホスト名(config)#`）と、ページ送りの跡の字（`--More--` か `--more--` か）。検索結果の要約で見ただけです
- 端末ログ: `show running-config` の短い形（どこまで縮められるか）。読んでいません
- 端末ログ: 機器がページ送りの跡をどう消すか。制御文字が残っているログも、残っていないログも読めるようにしてありますが、実機のログでは確かめていません
- 端末ログ: 行ごとに時刻が付くログ（端末ソフトの設定）は読めません
- 生成した文面を実機に入れて確かめていません。とくに、節の順（ユーザ・SNMP・NTP・syslog・Telnet / SSH サーバの位置）と、ブロックの中の行の順

### 機器の基本

- この機種のハッシュの形（`$` で始まる値を断るだけで、ほかの値は確かめずに書きます）
- `username … password plain` の後ろに付けられる「モード」の語（パスワードがその語と同じだと、読み違えられるおそれがあります）
- 空白を含む `snmp-agent location` が、そのまま入るか
- SNMP の通知に `snmp-agent ip trap …` の行が要るか（書いていません）
- `ssh-server ip enable` の前に要る鍵の生成（設定の行ではないので、書いていません）
- `timezone` の時の範囲と、分の書き方（`+05 30` の形は、`+09 00` の観察からの類推です）
- `service password-encryption` を入れた機器が、PPP・IKE・SNMP などの秘密をどの形で表示するか。資料で形を確かめられたのは `l2tp password secret <値>` と IPsec の鍵の形だけなので、ほかの秘密の暗号化した形の行は「読めなかった」のままです（`authentication password … secret …` のような形があるかどうかも分かりません）
- `logging buffered`・`ip ufs-cache enable`・`ntp ip enable` を止める行（`no …`）が、保存した文面に出るかどうか
- `logging …`・`service password-encryption`・`ip ufs-cache enable`・`ntp ip enable`・`syslog ip source` が、保存した文面のどこに出るか（取り込みは順番によりません）

### インタフェースとトンネル

- Loopback と Null が、`no shutdown` の行なしで「有効」であること（どちらの行も出ないという観察からの読みです。資料の文ではありません）
- `ip proxy-arp` の既定（CRM p.8-13 は「無効」。既定値は入れていません。`no ip proxy-arp` を保存した文面に出すかどうかは確かめていません）
- `ipv6 address` だけで IPv6 が働くか（`ipv6 enable` は、表に値があるときだけ書きます。「IPv6」の節）
- IPv6 の網を通る EtherIP の `tunnel source` に書けるもの（IPv6 のアドレスか IF 名を、表の値のまま書いています）

### VLAN・内蔵スイッチ・ブリッジ

- `show running-config` の丸ごとの出力の中で、`vlan-group`・`port …` の行がどう並ぶか。資料に、`device` のブロックを含む running-config の出力はありません。設定例は、どれも `device` の下に字下げして書いています
- `encapsulation dot1q <番号>` が、保存された設定で `tpid 8100` 付きで出るか。資料の例には両方の形があります。取り込みは両方を読み、TPID が空の行は語を付けずに書きます
- BVI の既定の有効・無効。資料の例に `no shutdown` があることと、インタフェースの既定が停止であること（CRM p.3-6）から、Ethernet と同じ扱いにしています
- 別々の VLAN グループのタグ付きのサブ IF どうし（`GigaEthernet2:3.1` と `GigaEthernet2:4.1`）を、アクセスポートも BVI もなしに 1 つのブリッジグループに入れる形（通り抜ける VLAN）そのものの設定例は、資料にありません。資料にあるのは、L3 のポートのタグ付きのサブ IF どうしの透過ブリッジ（FD の 2.9.6 節。BVI なし）、ポート VLAN の基本 IF どうしのブリッジ（FD 2.9.2。BVI なし）、トランクとアクセスの組（FD p.2-99）で、パックの書き方はこの組み合わせです。同じ内蔵スイッチのポート VLAN どうしのブリッジは、内蔵スイッチが 1 Gbps の機種でだけ働きます（FD 2.9.2）
- ブリッジグループあたりの IF の数（機種で 10〜200）、ブリッジグループの数（255。機種によって 1000）の上限（FD の上限の表）。パックは確かめません
- リンクアグリゲーションとミラーの制約（同じ LAG のポートは同じ VLAN グループ、LAG のポートはミラーに使えない、ミラーの出力先はほかの通信に使えない、機種によって写し取るポートは 1 つ。CRM p.3-11〜3-12、FD p.2-19〜2-20）。パックは確かめません
- VLAN グループのサブ IF の上限が「8」であること。FD の上限の表と FAQ は 8、FD の VLAN の節は「VLAN グループがないときの上限を、SW-HUB のポートの数で等分したもの」と書いています。パックは 8 で確かめます

### 経路

- `ip route` の `connected`・`metric`・`tag` が、既定値と同じ値のときに表示されるか（`metric 1`・`tag 0`）
- `ip route` で次ホップと IF の両方を書いたときの順（構文の 1 つ目の形で書いています）
- `ip router ospf`・`router bgp`・`vrrp enable` が running-config のどこに出るか（経路の後ろ、`vrrp enable` はインタフェースの前に書いています）
- `address-family ipv4 unicast` のブロックの閉じ方（何も書いていません。資料の例では、空白と `!` の行で閉じています）
- `vrf <VRF>` のブロックが、`router bgp` の下のどの位置に出るか（VRF が空の行の `address-family` の後ろに書いています。どこにあっても読めます）
- `no vrrp <番号> preempt` が running-config に出るか（既定が有効なので、無効にした機器では出るはずです）
- Loopback に `ip ospf hello-interval` などを書いてよいか（Hello と Dead が「明示」の列なので、OSPF に入れた全部のインタフェースに書いています）
- ルートマップが running-config のどこに出るか（アクセスリスト・プレフィックスリストの後ろ、経路の前に書いています）と、ルートマップの下の行の並び（どの順でも読めます）
- `route-map` の動作や番号を省いて入れたときに、機器が何を補って表示するか（省いた行は読みません。生成は必ず両方を書きます）
- 1 つのルートマップの行に、`match ip address prefix-list` と `match ip address access-list` の両方を書けるか（生成では、両方がある行を止めています）
- `match community`・`set community` の値が、`AA:NN` と 1 つの数のどちらで表示されるか（どちらも読めます）
- `no-export-subconfed` が、Cisco の `local-as` と同じものであること。CRM は NO_EXPORT_SUBCONFED（0xFFFFFF03）と書き、Cisco のコマンドリファレンスは `local-as` を「自分の AS の中（コンフェデレーションの自分の小さい AS の中）にだけ広告する」と説明しています。説明が同じなので、同じ語として扱っています（Cisco の資料に、値そのものは書かれていません）
- コミュニティを相手に送るかどうかを決める行（見つかっていません。機能説明書の属性の一覧には、COMMUNITY は「オプション通過」とあります）

### アクセスリスト・NAT

- **`sequence-mode` の行と番号付きの行の順番。** 生成は、`sequence-mode` の行を先に、番号付きの行を後に書きます。コマンドリファレンスは「既存の設定に番号を付ける」と説明しており、空のリストに先に入れられるかどうかは、資料では確かめられていません。機器が running-config に出す順番も確かめていません
- アクセスリストのポートの範囲（`range`）・`established`・ICMP の種類の、running-config での出方（コマンドリファレンスの構文のとおりに読み書きしています）
- **`sport any`・`dport any` と、TCP のフラグを複数並べられるか。** 入力の形（CRM p.24-3）は `[FLAGS]` を 1 つだけ示しています。複数を並べた行は読みません
- 標準 ACL に当たる書き方を `permit ip src … dest any` と読み替えてよいか（自動では読み替えず、人に書き直してもらっています）
- `ip filter` の番号を 1 から振ってよいか（番号の範囲を確かめていません）
- **プロトコルの番号の 51（AH）・89（OSPF）** は、NEC の資料に名前との対応が出てこないので、語に直していません
- `ip nat static` を書くインタフェースが「外側」であること
- インタフェースのブロックの中で、NAT の行がどこに出るか（アドレスの行の後ろ、`shutdown` の前に書いています）
- `ip napt static` が、`ip napt enable` と同じインタフェースのアドレスで受けること（コマンドリファレンスの説明から、そう読んでいます）
- **`ip napt enable` と `outside` 付きのリストだけがある IF。** 「2 つ目以降の NAPT に使う」とあるので、`ip napt enable` の行そのものは「IF のアドレスへまとめる」行（pat_interface）として読みます。1 つ目の NAPT を持たない設定での動きは確かめていません
- **`ip napt service` と `ip napt static` の違い。** 内側と外側のポートが同じ `ip napt service` の行は、生成では `ip napt static` になります（どちらも「外から来たそのポートを、内側のアドレスへ送る」設定として扱っています。細かい動きの違いは確かめていません）

### 回線監視

- `watch-group`・`network-monitor` が running-config のどこに出るか（経路の後ろに書いています）。ウォッチグループの名前に使える字と長さ
- 動作（action）のない `watch-group`、数字だけの名前（Cisco から持ってきた番号）を機器が受け付けるか
- VRF の経路を止める行（確かめていないので、VRF の経路の回線監視は生成で止めています）

### PPPoE・QoS

- PPP プロファイルと PPPoE のサブインタフェースが、running-config でどの位置・どの並びで出るか（設定事例集の入力の順と FAQ の字下げから書いています）
- `lcp echo-interval` を既定値（30 秒）と同じ値で入れたときに、running-config に出るか
- PPPoE サーバの IF に `encapsulation pppoe`・`auto-connect` が要るかどうか（サブ IF の既定のはずですが、FD の設定例には書いてあるので、PPPoE サーバでは書いています）
- IPv6 のリストを見るクラス（`match ipv6 access-list`）は、そのリストより前に生成しています（QoS の節が IPv6 の節より前のため）。定義の前に名前を書けるかどうかは、資料に書かれていません
- `match rtp port` の 2 つ目の数（幅）の意味の細目、`match ngn`・`default-policy-map-ngn` を使うときにほかに要る設定（NGN の機能の設定は、表にしていません）

### IPsec

- IPsec の行（`ike proposal` など）が running-config でどの位置に出るか（回線監視の後ろに書いています）。`ike proposal` の `authentication pre-shared` は書いていません（設定事例集の例になく、選べる値が 1 つだけです）
- `ipsec dynamic-map` の `ike`・`ike-binding` とプロポーザルの順（コマンドリファレンスの構文は IKE のポリシーが先、設定事例集の例はプロポーザルが先です。どちらも読み、構文の順で書いています）
- 1 つのインタフェースに `ipsec policy` を 2 つ以上書けるか（書けるものとして、行ごとに 1 行ずつ書き、取り込みもマップごとに読みます。機能説明書の例は 1 つです。CRM の消す形は `no ipsec policy [MODE [MAP-NAME]]` で、マップの名前で選べます）。方式 policy のマップのリストに複数の行を書いたときの動き（行ごとに SA を張るものとして、対象通信の行をそのまま並べています）
- L2TP の受け口を守る動的なマップに `ike <ポリシー>` を付けたときの動き（メーカーの設定例に合わせて、付けずに書いています）
- `ipsec local-id`・`ipsec remote-id` の行が running-config でどの位置に出るか（マップの行のすぐ後ろに書いています）。`local-ts`・`remote-ts` は「イニシエータ動作時のみ有効」（CRM）で、受ける側の動きには効きません
- IKEv2 のプロファイルに値を並べたとき、running-config が並びをどの順で表示するか（書いた順のまま、と読んでいます）
- `ipsec autokey-map` の `pfs` を書かないときの既定は off です（CRM の `ipsec autokey-map` の `pfs` の「デフォルト: off」。2026-12-01 に読みました）。`defaults.yaml` には入れていません（空のセルは空のままで、PFS の行を書きません）
- `ike policy` の `key-type` の位置。コマンドリファレンスの構文の行は鍵の後ろ、使用例は鍵の前です（どちらも読み、後ろに書いています）
- `key-type secret 1` が running-config でどう表示されるか（コマンドリファレンスの構文は `key <鍵> [key-type char | hex | secret { 0 | 1 }]` で、暗号化した鍵の表示の例がありません）
- IKEv2 の行（`ikev2 authentication`、`ikev2 profile` など）が running-config でどの位置・どの順に出るか（鍵 → IKE 版 1 の行とプロファイルを行の順、と書いています。プロファイルの中は、機能説明書の例に合わせて英字の順です）
- `sa-proposal integrity`・`prf`・`child-proposal integrity` の SHA-1 の語。コマンドリファレンスの構文の行と使用例は `sha1`、パラメータの説明は `sha` です（`sha1` を読み書きします）
- `nat-traversal` の `keepalive` と `force` の順（構文の行は keepalive が先、使用例は force が先。どちらも読み、keepalive を先に書いています）
- `retransmit` は相手監視だけでなく、IKEv2 のやり取り全体の再送の設定です（相手監視の再送は、これに従います。CRM p.13-57）
- IKEv2 で自分の ID を書かないときに、機器が鍵を引く ID（「送信元のアドレス」として、`id ipv4 <アドレス>` の鍵を書いています。コマンドリファレンスの既定値の記述からの読みです）
- 「有効量（キロバイト）」の範囲はメーカーで違います（NEC IX は 1000〜4000000）。範囲の外の値も、表のままを書きます
- `tunnel mode ether-ip ipsec` のトンネル IF の下の行の並び（モード → `ipsec policy transport` → `bridge-group` の順で書いています。FD の例は `no ip address` をはさみます）
- VRF の中のトンネル IF 型で、IKE の版 1（`tunnel mode ipsec` と `ip vrf forwarding`）が使えるか（FD 2.17.6 の例は版 2 で、「鍵交換プロトコルには IKEv2 を用い、センタ側の設定は peer any としてください」とあります。同じ相手と複数の VRF でつなぐ場合の注意と読み、版 1 を止めてはいません）

### L2TP

- `l2tp password` を書かないトンネルが相手を認証しないこと（CRM の既定値「なし」からの読みで、そう書いた文は見ていません。`defaults.yaml` の「トンネルの認証」はこの読みです）
- `url-list` が running-config のどこに出るか（PPP プロファイルの前に書いています）
- トンネル IF の下の行の並び（FD 2.36・2.37 の設定例の順ではなく、パックの決まった順で書いています）
- `tunnel mode` の `hostname <名前>` が何の名前か（CRM の入力形式にだけあり、説明がありません。読まず、書きません）
- `tunnel mode l2tp-lns ipsec` は設定の後に再起動が要ります（FD 2.36。投入の手順はこのツールの外です）

## 検証機のログの読み方

コンフィグを流したときの端末ログから、機器に弾かれたコマンドを探します（仕様書 11.6）。機器の返事の形は `errors.yaml` にあります。

- 資料で確かめた「弾かれた」形は `% <語> -- Invalid command.` と、登録済みのユーザ名・ほかのユーザが設定モードにいる、の 3 つです。「受け付けた後の通知」は、再起動が要る旨・パスワードの強さ・ユーザの追加と削除・`% Warning:`・BGP の反映の案内です。ほかの `%` の返事は「パックが知らないメッセージ」として、人が確かめる指摘（L-701）になります。引数が足りない・値が範囲の外、というときのメッセージの形は、資料で確かめられていません
- プロンプトにかっこがある行（設定のモード）で打たれたコマンドを、生成したコンフィグの行と突き合わせます

## スイッチ・セキュリティ・サービスの残り（M31。別紙 A 3.32）

仕様書 14.33.5。構文は CRM で確かめました（開発用の控え（公開していません）の「スイッチ・セキュリティ・サービスの残り（M31）」）。

| 設定 | このパックでは |
|---|---|
| DHCP のオプション・起動のファイルとサーバ・NetBIOS（WINS）サーバ | プロファイルの下の `option <番号> ip\|hex\|ascii …`・`bootfile`・`next-server`・`netbios-name-server` として読み書きします（サーバは 1 つ。2 つ以上は理由を付けて止まります）。NetBIOS のノードの種類は書けません（G-602） |
| 固定で配るアドレス（Cisco の `host` のプール） | そのアドレスを含むネットワークのプールの中に `fixed-assignment <アドレス> <MAC>` として書きます。取り込みでは `<プール名>-<アドレスの点を - にしたもの>` の名前のプールになります。含むプールが無い・MAC が無い・クライアント ID がある・固定のプールにほかの値があると、理由を付けて止まります |
| DHCP のサーバを機器全体で止める（`no service dhcp`） | プールが無ければ、機器の既定（`ip dhcp enable` が無いと動かない）と同じなので何も書きません。プールがあれば止まります |
| NAT の変換を消すまでの時間 | 外側 IF ごとに `ip nat translation timeout`（NAT の行があるとき）と `ip napt translation tcp\|udp\|dns\|icmp\|syn\|finrst-timeout`（NAPT の行があるとき）を書き、読みます。表では機器に 1 つの値です |
| オブジェクトグループを使う ACL の行 | 理由を付けて止まります（NEC IX の ACL にオブジェクトグループは無く、グループを外すと許可が広がるため）。グループを行に分けて書いてください |
| 外側の静的 NAT（outside_static）、ルートマップで選ぶ NAT | NEC IX での書き方を確かめていないので、理由を付けて止まります |
| NetFlow の監視（IF に当てたもの） | NEC IX には NetFlow がありません（sFlow はありますが、置き換えません）。理由を付けて止まります。IF に当てていない記録の形・送り先・監視は G-602 |
| 機器あての通信の QoS ポリシー（CoPP） | 当たる設定が無いので、理由を付けて止まります |
| スイッチポートの PoE・IP ソースガード・ARP の上限・802.1X、L2 の全体設定の残り、固定の MAC アドレス、IP サービスのその他の列 | 書きません（値があれば G-602） |

## 経路・ポリシーの残り（別紙 A 3.31。仕様書 14.33.4。2026-12-02）

Cisco の読める行を増やしたときに足した列のうち、CRM（ver.10.11 対応 第1.1版）で同じことが書けると確かめたものを、取り込み・生成します。見本は `tests/import/routing_rest/`・`tests/render/routing_rest/`。

| 列 | この機種の行 | 出典 |
|---|---|---|
| OSPF「RFC 1583 と同じ経路の選び方」 | 有効なら `compatible rfc1583`。資料の既定は「なし」なので、空と無効は行を書きません（取り込みでは、行があれば有効） | CRM p.10-27 |
| OSPF「再配布の既定のメトリック」 | `default-metric <数>` | CRM p.10-27 |
| OSPF の IF「MTU の違いを無視」「再送の間隔（秒）」「送信の遅れ（秒）」 | `ip ospf mtu-ignore`、`ip ospf retransmit-interval <秒>`、`ip ospf transmit-delay <秒>` | CRM p.10-30〜10-32 |
| BGP「クラスタ ID」「再配布の既定のメトリック」 | `cluster-id <値>`、`default-metric <数>`（BGP コンフィグモード。VRF ごとの値は無いので、VRF の行にあれば止まります） | CRM p.10-56 |
| BGP のネイバー「自分からつなぎにいかない」 | `neighbor <アドレス> passive` | CRM p.10-60 |

- **置き換え（adapt.yaml。G-614 で知らせます）**: 回線監視の「正常とみなす条件」ip_routing（Cisco の `track … interface … ip routing`）は、IF の監視（`interface-down`）として書きます。アドレスのある IF では同じ動きです
- **止まるもの（G-601）**: OSPF の IF の認証 key_chain（この機種は IF に鍵を書く形だけです。md5 にして鍵番号と鍵を書いてください）
- **書けない列（値があれば G-602）**: ほかの足した列と、4 つの新しい表（OSPF 外部経路の集約・BFD のひな形・キーチェーン・BFD のインタフェース）。CRM の本文に当たる語がありません（`max-metric`・`graceful-restart`・BFD・`local-as`・`allowas-in`・`ttl-security`・`remove-private-as`・`as-override`・`bestpath`・`always-compare-med`・`deterministic-med`・`dampening`・`table-map`・`confederation`・`fast-external-fallover`・`key chain`・`match length`・`verify-availability` を文字で探しました）。形が違って置き換えると動きが変わるものも、ここに入れました: SPF の計算の待ち（この機種の `timers delay … hold …` は秒の 2 つ。p.10-35）、等コストで使う経路の数（`multipath` は eBGP と iBGP を分けません。p.10-57）


## 機種固有の設定（M32。別紙 A 3.35。仕様書 14.34.3）

表「機種固有の設定」（platform_lines）は、その機種だけの行を、機器の書き方のまま持つ表です。「書き方のメーカー」の列が、どのメーカーの書き方かを言います。

- **NEC IX の行（書き方のメーカー `nec_ix`。2026-12-04。仕様書 14.41）**: 取り込みが、ほかのメーカーに同じ設定の無い行を入れます（`import/16_platform.yaml` の `plt.ntp`・`plt.ufs`・`plt.max_route`・`plt.ike_passthru`、`import/20_interfaces.yaml` の `plt.if.ikev2_prefrag`、`import/50_services.yaml` の `wg.action.more`・`wg.more`・`wg.nm.more` とまとめる規則 `track.platform`・`track.route.platform`・`track.vrrp.platform`）。行は「対応一覧」の「機種固有の行」と「回線監視」です。生成はそのまま書きます: いちばん上の行は節 `platform`（`templates/platform.j2`。管理の後ろ）、IF の行は IF の `shutdown` の前（`if_platform.j2`）、かたまり `watch-group <名前>` の行は回線監視（`tracking.j2`）が、その名前の監視グループの中に書きます（`action` はパックが作る `action` の後ろに番号を振り直して、ほかの行は `action` の前、`network-monitor <名前> …` は `network-monitor <名前> enable` の後ろ）。`action` の番号は表に持たず（行は `action ipsec clear-sa Tunnel0.0` の形）、「順番」が元の番号 + 1 です。置けない行（かたまりの最初の行が無い・IF が表に無い・その名前の監視グループを書かない）は止まります（G-601）。見本は `tests/import/unread_more`、`tests/render/unread_more`・`unread_more_failed`
- **ほかのメーカーの行**（Cisco のライセンス・冗長・Call Home・スタック・機器あての通信の既定のポリシーなど）: NEC IX に同じ行は無いので、書きません。外して、機器ごとに 1 件、行の数と、いちばん上の行のはじめの 10 個を知らせます（G-614。`adapt.yaml` の `plt.adapt.tell`・`plt.adapt.drop`）。同じ働きが要るものは、NEC IX の設定を追加コンフィグに書いてください
- 「機器あての通信の QoS ポリシー（受信）」が `system-cpp-policy`（Catalyst が初めから持つポリシー）のときは、外して知らせます（`plt.adapt.copp`。NEC IX は、ほかの名前のポリシーなら今までどおり止まります）
- インタフェースの「MOP を使う」「MOP の識別の通知を送る」: NEC IX に MOP はありません。無効は黙って外し、有効は外して知らせます（`plt.adapt.mop`・`plt.adapt.mop.off`）
- IF の下の行に「かたまり」は書けません（止まります）
- **IKEv2 の残りの行・プロファイル（2026-12-04。仕様書 14.43）**: `anti-replay`・`cert …`・`nonce-size`・`outgoing-interface`・`suppress`・`initial-contact` は、トンネルごとに IF → 割り当てたプロファイル → 既定のプロファイルの順に選んだ行を、トンネル IF の下の行（`ikev2 …`）として持ち、IF の下に書きます（パックはトンネルごとにプロファイルを作り直すので、同じ働きを IF の書き方で書きます）。IF やプロファイルの同じ行に隠れて、どのトンネルにも効かないプロファイルの行は「読んだ行」とし、表には残しません（書き戻さなくても動きは同じです）。どのトンネルにも割り当てていないプロファイル・IKEv2 のトンネルが無い機器の既定のプロファイルは、そのまま持って書き戻します
- **行の中の IF 名**: 書き換え（旧 → 新）で、行の中の語が IF 名なら、新旧対照表（ポート）に従って置き換わります（`action ipsec clear-sa Tunnel0.0`、`ntp server dhcpv6 … source <IF>`、`ikev2 outgoing-interface <IF>`、`fe80::1%<IF>` など。別紙 A の `if_words`）。外す IF（`-`）の名前は変えません
## 読まないと分かっていた行を読む（仕様書 14.44.1。2026-12-04）

この README の「読まない行」に挙げていた行を、なるべく全部読むようにしました。表の列に当たる行は表に、当たらない行は表「機種固有の設定」（platform_lines。書き方のメーカー `nec_ix`）に機器の書き方のまま入れ、NEC IX へは書き戻します。別メーカーへは、今までの機種固有の設定と同じく外して知らせます（G-614）。構文は CRM（ver.10.11 第1.1版）で 1 行ずつ確かめました。見本は `tests/import` と `tests/render` の `unread_ike`・`unread_ntp`・`unread_sys`・`unread_if`・`unread_dev`・`unread_ppp`・`unread_blk`（と `unread_ike_failed`）です。

| 行（CRM の頁） | 入る所 |
|---|---|
| IKE 版 1・IPsec の機器全体の調整: `[no] ike commit-bit`・`send-delete`・`suppress-dangling`・`initial-contact always｜payload`、`ike retransmit-count｜retransmit-interval <数>`、`ike rekey remaining-lifetime default second <秒>`、`[no] ipsec commit-bit`・`anti-replay`・`interoperability deny-pfs-missmatch`・`rekey unconditional-rekeying`・`sa-autorefresh`・`delete-notify [<数> <秒>]`、`ipsec poller queue-length <数>…`、`ipsec rekey remaining-lifetime default second <秒>`（p.13-24〜13-46） | 機種固有の設定（いちばん上の行） |
| マップか IKE ポリシーを名前で指す調整: `[no] ipsec anti-replay <マップ>`、`ipsec commit-bit <マップ> [quick-mode]`、`ipsec rekey remaining-lifetime policy <マップ> second <秒>`、`ipsec rekey unconditional-rekeying policy <マップ>`、`ike commit-bit｜suppress-dangling <ポリシー>`、`ike interoperability unprotected-aggressive-mode policy <ポリシー>`、`ike rekey remaining-lifetime policy <ポリシー> second <秒>`、IF の `ipsec source-address [<マップ>] <アドレス｜IF>`（p.13-33。実行モードはインタフェース） | 機種固有の設定。**名前は、生成がその行に付ける名前に直して入れます**（トンネル IF Tunnel<n>.0 のマップは `ipsec-<n>`・IKE ポリシーは `ike-<n>`、方式 policy の k 番目の行のマップはその行の名前・IKE ポリシーは `ike-p<k>`）。往復しても同じ行になります。IPsec の表の行にならないマップ・ポリシーを指す行は「読めなかった」のままです |
| `ipsec policy` の `in`・`out`・`df-bit …`・`with-id-payload`・`without-id-payload`・`pre-fragment`（p.13-30） | IPsec の行は今までどおり作り、行の全体を IF の下の機種固有の設定にも入れます（マップの名前は上と同じく直します）。生成は、その行があればパックの `ipsec policy …` の行の代わりに書きます（`templates/if_own_line.j2`） |
| `ipsec autokey-map`・`ipsec dynamic-map` の `esp-level｜ah-level use｜require`（p.13-24、13-26） | 語だけを、かたまり `ipsec autokey-map <生成のマップ名>`（相手が any なら `ipsec dynamic-map …`）の行として入れ、生成はマップの行に付けて書きます。そのマップを書かないときは止まります（G-601） |
| `ike keepalive <ポリシー>`（秒の無い形。p.13-41） | 相手監視の間隔 10 秒（機器の既定）として読みます |
| NTP: `ntp interval <秒>`（16〜999999）、`ntp ip access-list｜ipv6 access-list <リスト>`、`ntp ipv6 enable`（p.26-3、26-4） | 機種固有の設定（Cisco の `maxpoll` は 2 のべき乗でサーバごと、`ntp access-group` は種類ごとで、意味がそろいません）。範囲の外の値は「読めなかった」 |
| syslog: `syslog [vrf <VRF>] ip host <アドレス> port <番号>`、`syslog ipv6 host <アドレス> port <番号>`（p.32-25、32-27） | ログ転送先の「送り方」udp・「ポート」 |
| syslog の `match｜unmatch nat-access-log｜utm-security-log`、リンクローカルの宛先 `fe80::…%<IF>`、`[no] syslog ip｜ipv6 enable` | 転送先の行は今までどおり作り、行の全体を機種固有の設定にも入れます（生成は、その行があればパックの行の代わりに書きます）。リンクローカルと `enable` は機種固有の設定だけ |
| SNMP: `snmp-agent ip community <名前> view <ビュー> …`、`snmp-agent ipv6 community <名前> [view <ビュー>] [<IPv6 のリスト>] [ro｜rw]`（p.22-14、22-17） | SNMP コミュニティの「見せるビュー」「接続元の制限（IPv6）」 |
| `logging subsystem <対象> include｜exclude <番号>…`（p.32-18）、ほかの行と VRF が違う `ip name-server`、`ipv6 name-server <リンクローカル>%<IF>` | 機種固有の設定 |
| `no ip proxy-arp`（p.8-13。既定は無効） | IF の「代理 ARP」の無効（生成も `no ip proxy-arp` と書きます。前は止まっていました） |
| `ip filter｜ipv6 filter … suppress-logging`（p.13-3） | フィルタは今までどおり表に読み、行は生成が振る番号（1、2、3 …）に直して IF の下の機種固有の設定にも入れます（生成は、その行があればパックの行の代わりに書きます） |
| `idle-time <秒> inbound｜outbound`（p.3-4）、`bridge-group <番号> permanent-address <MAC>`（p.6-5）、`ip proxy-arp <リスト>`・`ip local-proxy-arp <リスト>`、ブリッジの `bridge ip｜ipv6 filter …`・`tcp adjust-mss`（6 章）、`tunnel outgoing-interface`・`tunnel adjust-mtu`・`tunnel v6pv url`（12 章）、IPv6 の IF の行（`ipv6 nd ns-interval`・`dad-attempts`・`static-neighbor`・`local-proxy`、`ipv6 interface-identifier`・`unnumbered`、`ipv6 nd ra linkmtu`・`cur-hoplimit`・`reachable-time`・`retrans-timer`・`domain-name`・`[no] import-prefix`。9 章）、RIP の `ip rip neighbor`・`send unicast`・`send-default`・`receive-default`・`originate-default <ネクストホップ>`（10 章）、`ipv6 ospf neighbor｜retransmit-interval｜transmit-delay`、`vrrp <番号> timers delay <秒>`（p.16-5）、`ip igmp upstream｜downstream` | IF の下の機種固有の設定 |
| 機器全体の行: `system interfaces tunnel｜loopback｜null <数>`（2 章）、8 章・9 章の残り（`ip cache-size`・`icmp error-interval`・`forced-fragment`・`multipath`・`reassembly buffers`・`source-routing`、`ipv6 hop-limit`・`autoselect …`・`cache-size`・`forced-reassembly`・`icmp error-interval`・`multipath`・`nd garbage-time`・`nd max-neighbors`・`reassembly buffers`・`traffic-class`）、`sflow agent｜collector｜max-…`（22 章）、`l2tp hello-interval`・`retransmit`・`history max-records`（12 章）、`snmpv3 engine-id`・`trap`・`no-password enable`・`engineboots`（22 章）、`ip pim accept-join-prune`・`message-interval`・`register-checksum`・`register-rate-limit`、`ip mroute`（11 章）、`ip｜ipv6 access-list dynamic cache`・`ip access-list dynamic timer global-timeout`・時間 0 の `timer`、プロトコルを書く動的フィルタ `ip｜ipv6 access-list dynamic <名前> ftp｜tftp｜http｜dns｜telnet｜sip …`、`ip｜ipv6 access-list cache [timeout] …`・`<名前> option nocache｜optimize`（24 章）、`ipv6 dhcp duid-list`・`ipv6 dhcp code`（9 章） | 機種固有の設定（いちばん上の行）。同じ形を IF の下でも読みます（実行モードがどちらでも、書かれていた所へ書き戻すため） |
| `device` の下の `connector-type`・`[no] ifspeed-change`・`keepalive`・`output-buffer`・`igmp-snooping …`・`sflow polling-interval｜sampling-rate`（3 章・11 章・14 章・22 章） | かたまり `device <名前>` の機種固有の設定。生成は `device` のかたまりの中に書きます（その機器の IF が表に無ければ止まります）。`shutdown` は 2026-12-10 から、ポートの行の「有効」です（「ポートと基本 IF」の節） |
| かたまりの中の行: `router bgp` の `originate-default [always]`・`multipath`・`[no] redistribute-internal`・`bgp listen limit`・`neighbor … connect-interval｜outgoing-interface｜send-capability`（p.10-55〜10-66）、`ip router ospf` の `distance … nssa-external`・`area … virtual-link` の `authentication`・`retransmit-interval`・`transmit-delay`（鍵の無い形）、`ipv6 router ospf` の `redistribute ospf`・`originate-default` の `metric-type｜route-map｜tag`・`distance`・`timers`、`route-map` の `match ip url-offload`（p.29-9）、`ppp profile` の `authentication request … callin`・`authentication list`・`ipcp provide-ip-address <アドレス>`・アドレスの無い `ipcp provide-remote-dns`（7 章） | かたまり（`router bgp <AS>`・`ip router ospf <番号>`・`ipv6 router ospf <番号>`・`route-map <名前> <動作> <番号>`・`ppp profile <名前>`）の機種固有の設定。生成は、表から書いたかたまりの後ろ（節 `platform`）で、同じかたまりにもう一度入って書きます（機器は同じかたまりに入り直して行を足します） |
| `ipv6 route … [metric <数>] [tag <数>]`（p.9-16） | IPv6 の経路の「タグ」。`metric` は IPv6 の経路の表に列が無いので、行の全体を機種固有の設定にも入れます（生成は、その行があればパックの行の代わりに書きます） |

**2 回目（同じ日。依頼者「読まないと分かっているものは全部」）**: 1 回目に残した 3 種類（秘密の値を含む行・リストの中の 1 行・表の行と組で動く行）も読むようにしました。見本は `tests/import` と `tests/render` の `unread_secret`・`unread_list`・`unread_url`・`unread_wg`・`unread_nat`・`unread_tun`・`unread_sec`・`unread_v2`・`unread_misc` です。

| 行 | 入る所 |
|---|---|
| 秘密の値を含む行: 固定鍵 `ipsec manualkey …`（p.13-28）と `ipsec manualkey-map …`・それを指す `ipsec policy`、`area … virtual-link … authentication-key｜message-digest-key …`、`tunnel v6pv user <名前> password｜secret-password <パスワード>`（p.12-6）、表に当たらない `snmpv3 user …`（sha224 など）、表に入らない IPsec の `ike policy`・`ikev2 authentication psk …` | 機種固有の設定。秘密の語は「行の中の秘密」（列 secret。伏せる列）に分け、行の中は `<secret-1>`・`<secret-2>` … にします（別紙 A 3.35。生成はフィルタ `secrets` で戻して書きます） |
| PPP の `authentication secret-password 0｜1 <名前> <パスワード>`（p.7-5） | PPPoE・L2TP の接続パスワード。`1`（暗号化した形）は「secret <値>」（別紙 A 3.26 の形）。生成は `secret <値>` を `authentication secret-password 1 …` で書きます |
| アクセスリストの 1 行が表に入らないとき（ドメイン・ワイルドカード・`linkmgr`・TCP のフラグを並べた形など、IPv6 の `sequence-mode`） | **リストをまるごと**、機器の書き方のまま順番どおりに機種固有の設定にし、その行は表から外します（ACL の行は残します。フィルタなどが名前で指すため）。生成はリストの表の行の後ろ（`policy.j2`）に書きます |
| `url-list` の `deny`・`ip`・`any`、`*` が頭以外にあるドメイン | リストをまるごと機種固有の設定にします。LAC が使うリストなら、LAC の行は今までどおりドメインを読み、生成はドメインから作る行の代わりに、まるごとの行を書きます（`l2tp.j2`） |
| 回線監視の表の行にならない監視グループ（ほかの種類の event・`sub` の混ざった event・`network-monitor <名前> enable` の無いグループ） | グループをまるごと、`watch-group <名前> <番号>` のかたまりと `network-monitor <名前> …` の行で機種固有の設定にします |
| 表のトンネルの種類に当たらない `tunnel mode`（`gre ipsec`・`6-over-6`・`mgre …`・`hostname` の付いた形）、IPsec の表の行を作れないトンネル（IKE の版 1・版 2・EtherIP） | トンネルの行をまるごと IF の下の機種固有の設定にし、トンネルの表から外します（`tunnel mode` を先に書きます。モードを変えると、ほかのトンネルの行が消えるため。CRM p.12-5）。`tunnel keepalive … recoveries`・`tunnel df-bit`・`tunnel vsid` も機種固有の設定 |
| IKE の版 1・IPsec で、表の行にならないもの（IPv6 の相手、`ngn-dynamic`、相手が any のポリシーが 2 つ、どの IF も指さないマップ、上限を超えたプロポーザル、`/32`・IPv6 の ID） | その IKE ポリシー・プロポーザル・マップ・ID と、マップを指す IF の行を、機器の書き方のまま（自分の名前のまま）機種固有の設定にします。表の行になるマップ・ポリシーの ID の行は、生成がそのマップ・ポリシーに付ける名前に直します |
| IKEv2 で、表の行にならないトンネル（IPv6 の相手、`peer-ngn-dynamic`、証明書・EAP、ダイナミック VPN の `mgre`・`nhrp …`）と、どの行にも使われない鍵 | トンネルの IKEv2 の行をまるごと IF の下の機種固有の設定にし、鍵の行は秘密を分けて持ちます。表に入らない行（範囲のトラフィックセレクタなど）は、トンネルが表の行になるときも IF の下に残します。そのトンネルが割り当てのない既定のプロファイルを使うなら、既定のプロファイルも残します |
| NAT・NAPT の残り（とびとびの `ip nat pool` とそれを使う `ip nat dynamic list`、`ip napt service` の icmp・any・範囲、`ip napt static` のプロトコル番号・範囲・IF、`ip napt address <IF>`、長さの違う `ip nat static network`） | 機種固有の設定（ほかの NAT の行が無い IF の `ip nat enable` も） |
| `scheduler timetable` の、表の予定に当たらない形（`*`・年・曜日と月） | 機種固有の設定。生成はコマンドリストの後ろ（`kron.j2`）に書きます |
| PPPoE のクライアントのプロファイルの `lcp pfc`・`lcp acfc`・`ipcp ip-compression` | かたまり `ppp profile <名前>` の機種固有の設定 |
| `ip(v6) access-list dynamic <名前> access <ACL> in <ACL> [out <ACL>]`、IPv6 の `ipv6 access-list dynamic <名前> access <ACL>`、`ip rip summary-address … send-all`、`pppoe access-concentrator <名前>`、2 つ目のリンクローカルの `vrrp <番号> ipv6 fe80::…` | 機種固有の設定 |

**3 回目（同じ日）**: 2 回目に残した、表の行と組で動く行も読むようにしました。本体は、取り込みのテンプレートの `each` からパックのテンプレートを include できるようにしました（別紙 B 3.6 の書きぶりどおり。adapt と同じ読み込み口）。見本は `tests/import` と `tests/render` の `unread_ra`・`unread_pppx`・`unread_dhcp6`・`unread_qos`、`unread_blk`・`unread_v2`・`unread_if` の追加分、`dhcp6_pd`・`bgp_more`・`m30`・`qos_more`・`rip`・`vrrp3` の期待です。

| 行 | 入る所 |
|---|---|
| DHCPv6 のプロファイルの `ia-option`・`client-identifier`・`no auto-default`・`no reconfigure-accept`・`dns-server autoconfig`・`ia-pd static`・`ia-pd redistribute-static`・`no auto-static`、頭からでない配り直しのプレフィックス（p.9-33〜9-40） | プロファイルのかたまり（`ipv6 dhcp client-profile <名前>`・`server-profile <名前>`。クライアントは生成が付ける名前: プレフィックスをもらうならその名前、ほかは `dhcpv6-<IF の順番>`）の機種固有の設定。生成は、表から書いたかたまりの後ろで同じかたまりにもう一度入って書きます |
| BGP のピアグループの `passive`・`connect-interval`・`send-capability`、`listen range`、メンバーの無いグループ、アドレスファミリの `originate-default` | `passive` はメンバーの列「自分からつなぎにいかない」に、`connect-interval`・`send-capability` はメンバーごとの `neighbor <アドレス> …` の行として `router bgp` のかたまりに。`listen range` のあるグループ・メンバーの無いグループは、まるごと `router bgp <AS>` の中の 2 段のかたまりに（パスワードは「行の中の秘密」）。`originate-default` は `address-family ipv4 unicast` の 2 段のかたまりに |
| QoS の `match access-list <MAC のリスト>`（class-map の中）、`shape ngn <IF> [<NGN のクラス>]`（policy-map の class の中。p.14-11）、利用者のクラスの名前が `default`・`local`・`dynamic` の class-map と policy-map の class | class-map のかたまり（生成が書く `class-map match-<all｜any> <名前>`）・policy-map の中の 2 段のかたまりの機種固有の設定。名前が機器のクラスと同じものは、表の決まったクラスと混ざらないよう、まるごと持ちます |
| RA の `ipv6 prefix … infinity`、`ipv6 nd ra prefix-advertisement <名前> expire`（p.9-14、9-15） | `infinity` は 4294967295 秒として表に。`expire` は、生成がプレフィックスに付ける名前（`ra<番号>`）の行として IF の下に持ち、生成はその行をパックの行の代わりに書きます |
| PPPoE のクライアントの、受ける方式と違う `authentication request`、LAC を通さずに自分で終える PPPoE サーバ | クライアントは受ける方式で表に読み、`authentication request` をプロファイルのかたまりに持ちます（生成は自分の request の行を書きません）。表の行にも L2TP にも使われないプロファイル・IF の PPP の行は、まるごと機器の書き方のまま（パスワードは「行の中の秘密」） |
| VRRP の IPv4 のグループの `timers advertisement csec`、IPv6 のグループの `authentication`、2 つ目のリンクローカル | IF の下の機種固有の設定（鍵は「行の中の秘密」） |
| RIP を有効にしていない IF の RIP の行 | IF の下の機種固有の設定（`ip rip authentication text` の鍵は「行の中の秘密」） |
| 割り当てたプロファイル・既定のプロファイルの中の、表に入らない行（範囲のトラフィックセレクタなど） | そのプロファイルが効くトンネルごとに、IF の書き方（`ikev2 …`）で IF の下に（既定のプロファイルの行は、割り当てたプロファイルが同じ設定を言わないときだけ） |

決めたこと:

- **行の代わりに書く行**: 表の行と機種固有の設定の行の両方に入る行（`ipsec policy … df-bit …`、`ip filter … suppress-logging`、`syslog … match …`、`ipv6 route … metric …`、`tunnel keepalive … recoveries`）は、生成がパックの行の頭の語で機種固有の設定を探し、あればパックの行を書かずに、機種固有の設定の行を書きます。表の値は使ったことにします
- **秘密の値は「行の中の秘密」に分けます**（2 回目。本体の変更: 別紙 A 3.35 の列 secret と、別紙 B 5.3 のフィルタ `secrets`）。コンフィグチェックの画面や Excel では伏せて見えます
- **リストはまるごと**: リストの中の 1 行だけを機種固有の設定にすると、生成でリストの中の順番が変わり、合う行が変わります。表に入らない行が 1 つでもあれば、そのリストの全部の行を、機器の書き方のまま順番どおりに持ちます
- **表の行にならないものは、まるごと自分の名前のまま**: 監視グループ・トンネル・IPsec の部品は、表の行になれば表に、なれなければ全部の行を機器の書き方のまま持ちます。どちらにも入らない行が残らないように、作業用の表の値はそこで読んだことにします

## SNMPv3（別紙 A 3.34。仕様書 14.34.2。M32）

CRM（ver.10.11 第1.1版）の 22 章で、2026-12-02 に確かめました。取り込みは `import/13_snmp3.yaml`、生成は `templates/snmp3.j2`（節 `snmp3`。`services.j2` の後ろ）。見本は `tests/import/snmp3`・`tests/render/snmp3`・`tests/render/snmp3_failed`（架空の値）。

| 行 | 表・列 | 書けない形（理由を付けて止めます） |
|---|---|---|
| `snmp-agent view <名前> <OID>` | snmp_views（見せる枝だけ） | 隠す枝（excluded）、番号でない枝（`system` などの名前） |
| `snmp-agent message-size <バイト>` | mgmt_settings の「SNMP のパケットの最大の大きさ」 | — |
| `snmpv3 group <名前> noauth\|auth\|priv [read <ビュー>] [notify <ビュー>] [<ACL>]` | snmp_groups（版 3） | 版 1・2c のグループ、コンテキスト・書けるビュー・IPv6 の制限、同じ名前の 2 行 |
| `snmpv3 user <名前> <グループ> [auth md5\|sha1\|sha256\|sha384\|sha512 plain\|secret <鍵> [priv des\|aes [plain\|secret] <鍵>]]` | snmp_users（`secret` の鍵は「secret <値>」。sha1 は sha、aes は aes128） | 版 1・2c のユーザ、ユーザごとの制限・書けるビュー、des・aes128 でない暗号化、別メーカーの暗号化した鍵、段に合わない鍵 |
| `snmpv3 [vrf <VRF>] ip host <アドレス> <ユーザ>`、`snmpv3 ipv6 host <アドレス> <ユーザ>` | snmp_hosts（版 3。コミュニティの列にユーザ名。段はユーザから写します） | ユーザの行が無い、段がユーザの段と違う（IX の通知はユーザの段で送ります）、IPv6 の通知先の VRF |

- ユーザがあれば `snmp-agent ip enable` も書きます（SNMPv3 も、この行で応答します）
- グループの行が無いユーザは、`adapt.yaml` でグループの行を作ります。ユーザの値がグループと違えば止めます（Cisco と同じ）
- SNMP のエンジン ID は、IX の形（文字の ID）と Cisco の形（16 進）が違うので、外して知らせます（G-614。IX が自分で決めます）
- sha224 の行は表の値に無いので「読めなかった」に残ります。`snmpv3 engine-id`・`snmpv3 trap`・`snmpv3 no-password enable`・`snmpv3 engineboots` は、機種固有の設定として読みます（2026-12-04。仕様書 14.44.1）
- そのほかの M32 の列と表（ログインの守り・SSH・Web の管理・ログ・NTP・TCP・service・DNS・メモリと CPU・別名・権限の段・メニュー・SSH の公開鍵・線の残り、ユーザ・NTP・syslog に足した列）は、IX の書き方を確かめていないので書きません。値があれば「使われなかった値」（G-602）。kron・EEM・証明書の置き場所は下の「kron・EEM・証明書の置き場所」

## 経路の残り（2 回目。別紙 A 3.36。仕様書 14.34.4。2026-12-02）

Cisco の読める行を増やしたときに足した表・列のうち、CRM（ver.10.11 対応 第1.1版）で同じことが書けると確かめたものを、取り込み・生成します。見本は `tests/import/routing_rest2/`・`tests/import/mcast/`、`tests/render/routing_rest2/`・`routing_rest2_failed/`・`mcast/`・`mcast_failed/`。

| 列 | この機種の行 | 出典 |
|---|---|---|
| 経路の全体設定「マルチキャストを転送する」 | `ip multicast-routing` | CRM p.11-4 |
| インタフェース「マルチキャストの経路制御（PIM）」 | `ip pim sparse-mode`（IF。IGMP も一緒に動きます） | CRM p.11-29〜11-30 |
| マルチキャストの集合点（RP） | `ip pim rp-address <アドレス> [<グループ/長さ>]`（グループは「受け持つグループ（範囲）」）。VRF ごとの RP がありません。VRF のある行は止まります。「受け持つグループ（ACL）」「自動で知った RP より優先する」は下の「マルチキャストの 2 回目」 | CRM p.11-27 |
| インタフェース「IGMP の版」「端末がいなくても流すグループ」 | `ip igmp version 1\|2`、`ip igmp static-group <グループ>`（IF）。`*`（全部のグループ）は止まります。版 3 と `notify` は下の「マルチキャストの 2 回目」 | CRM p.11-9〜11-10 |
| 経路の全体設定「BSR に名乗り出る IF」とマスク長・優先度、「集合点に名乗り出る IF」と受け持つグループ（範囲）・優先度 | `ip pim bsr-candidate <IF> [priority <数>] [hashlen <数>]`、`ip pim rp-candidate <IF> [priority <数>] [group <グループ/長さ>]`。受け持つグループを ACL で書いた行は、下の「マルチキャストの 2 回目」 | CRM p.11-27〜11-29 |

- **止まるもの（G-601。外すと動きが変わるため）**: 回線監視の新しい方法（tcp・udp_echo・udp_jitter・http・dns）とまとめ方（percentage・weight）、「IPv4 の経路を交換する」が無効の BGP ネイバー（書くと IPv4 の経路を交換してしまいます）、backdoor の広告経路（書くと広告してしまいます）、PIM の sparse_dense・dense（この機種の PIM はスパースモードだけ）、「加われるグループ（ACL）」（当たる行が無く、外すとどのグループにも加われます）、Auto-RP（名乗る・配る。この機種に無く、外すとほかのルータが集合点を知れません。BSR に設計し直してください）
- **黙って外すもの**: BGP の「ネイバーは IPv4 の経路を自動で交換する」（この機種はどのネイバーも交換するので、どのネイバーも交換する限り動きは同じです。交換しないネイバーは上のとおり止まります）
- **置き換え（G-614 で知らせます）**: プレフィックスリストの説明は外します（動きは変わりません）
- **対応していない機能（`unsupported`。G-607）**: BGP の VPN の経路（BGP VPN ネイバー。VPNv4・VPNv6）、EIGRP メトリックの上乗せ、EIGRP 集約経路のメトリック、MSDP の相手、マルチキャストの静的な経路（この機種の `ip mroute` はグループごとに上流の IF を決める別の設定なので、置き換えません）
- **書けない列（値があれば G-602）**: ほかの足した列と表（拡張コミュニティのリスト、BFD の直結でない相手、MPLS、OSPF・BGP・EIGRP・HSRP・VRF・経路制御の方針の残りの列）。CRM の本文に当たる語がありません（`vpnv4`・`send-label`・`unsuppress`・`backdoor`・`scan-time`・`use-bia`・`demand-circuit`・`flood-reduction`・`ttl-security`・`pacing`・`lsa arrival`・`path-mtu`・`slow-timer`・`extcommunity`・`offset-list`・`export map`・`subnet-zero`・`responder` を文字で探しました）。MPLS は、CRM に MIB の名前のほかに出てきません。マルチキャストでは「機器が自分で加わるグループ」「MSDP で名乗る IF」「マルチキャストを分散して転送する」が G-602 です（`join-group`・`autorp`・`msdp`・`dense` は CRM の 11 章にありません）

### マルチキャストの 2 回目（RP の決め方を全部。2026-12-03）

2026-12-03 に、NEC のマニュアルの一覧とサポートの View ページで新しい版を探しました。公開されている最新は今も ver.10.11 対応（CRM 第1.1版・FD 第1.1版・設定事例集 10.11a）です。FD 2.23 と CRM 11 章を読み直しました。**BSR による RP の冗長（`ip pim bsr-candidate`・`ip pim rp-candidate`）と `ip pim rp-override` は Ver.10.4 からの機能です**（CRM 11 章の「Version 10.4 コマンド変更情報」、FD 2.23.5）。機器の表の「生成先の OS 版」に 10.4 より前の版を書くと、チェック G-615 が止めます（下の「OS の版」）。FD 2.23.5 の制限事項 は「PIM-SM v1、PIM-SSM、PIM-DM は未サポート」「MSDP は未サポート」「RP に VRRP 仮想 IP アドレスは使用できません」と書きます。IGMP は版 2 までです（FD 2.23.3 (b)・2.23.8 の制限事項）。見本は `tests/import/mcast/`、`tests/render/mcast/`・`mcast2/`・`mcast_failed/`・`mcast2_failed/`。

| 列 | この機種の行 | 出典 |
|---|---|---|
| マルチキャストの集合点「自動で知った RP より優先する」 | `ip pim rp-override`（グローバルに 1 行。全部の固定の RP に効くので、全部の行が有効のときだけ書きます。混ざれば止まります）。取り込みは、この行があれば RP の全部の行を有効にします | CRM p.11-28 |
| インタフェース「新しい版の IGMP の端末にすぐ版を知らせる」 | `ip igmp version 1\|2 notify` | CRM p.11-10 |
| インタフェース「IGMP の問い合わせの間隔（秒）」「IGMP の問い合わせへの応答を待つ時間（秒）」 | `ip igmp query-interval <2〜65535>`、`ip igmp query-max-response-time <1〜25>` | CRM p.11-9 |

- **置き換え（G-614 で知らせます）**: IGMP の版 3 は、版 2 ＋ `notify` にします（版 3 の端末は版 2 で参加します。送信元を選んで受ける使い方はできなくなります）。RP・候補 RP の「受け持つグループ（ACL）」は、標準 ACL が permit 1 行なら範囲にします。その ACL がマルチキャストのグループだけを言い、RP・候補 RP からだけ使われていれば、ACL そのものは書きません（この機種に標準 ACL はありません）
- **外して知らせるもの（G-614）**: PIM の代表ルータ（DR）の優先度（この機種はアドレスのいちばん大きいルータが DR。FD 2.23.5 の基本設定）、PIM の Hello の間隔（30 秒固定。30 なら黙って外します）、送信元の木へ移る速さ（この機種は近い道があればすぐ移ります。0 なら黙って外します）、集合点への登録の送信元 IF、集合点への登録の上限（この機種はパケット数とバーストで、Cisco と単位が違います）
- **止まるもの（G-601）**: SSM、「Auto-RP の知らせを通す」（前は G-602 でした）、「集合点が受け付ける登録（ACL）」「参加を受け付ける集合点」、IGMP の上限（機器・IF）、「PIM の隣になれるルータ（ACL）」「BSR の知らせを通さない」「PIM を受け身にする」「マルチキャストの境目（ACL）」、permit 1 行にできないグループの ACL、VRRP の仮想アドレスの RP、「自動で知った RP より優先する」が行で混ざっているとき。どれも外すと、通るものが増えるか、集合点が分からなくなります
- **対応していない機能（`unsupported`）は変わりません**: MSDP の相手（Anycast-RP の MSDP の形も）、マルチキャストの静的な経路
- **機種固有の設定として読む行**（2026-12-04。仕様書 14.44.1）: `ip pim accept-join-prune`・`message-interval`・`register-checksum`・`register-rate-limit`、IGMP プロキシ（`ip igmp upstream`・`downstream`）、`ip mroute`（グループごとの静的な転送）。Cisco に当たる列がありません

## PPP・Dialer の残り（M32。別紙 A 3.37。仕様書 14.34.5）

CRM（ver.10.11 第1.1版）の 7 章「PPP」で確かめました。出典は開発用の控え（公開していません）の「PPP・Dialer の残り（M32）」。

| 表と列（PPP の細かい設定） | NEC IX の行（PPP プロファイルの下） | 出典 |
|---|---|---|
| 設定の求めを送る回数 | `lcp config-retry <1〜100>` | CRM p.7-10 |
| 設定の断りを送る回数 | `lcp nak-retry <1〜100>` | CRM p.7-11 |
| 切断の求めを送る回数 | `lcp terminate-retry <1〜100>` | CRM p.7-12 |
| 応答を待って送り直すまでの時間（秒） | `lcp retry-timer <ミリ秒>`（200〜30000。秒を 1000 倍して書きます） | CRM p.7-12 |

- **書く所**: PPPoE の行の論理 IF と同じ IF の「PPP の細かい設定」の行を、その PPPoE の PPP プロファイルの下に書きます（`templates/ppp_profile_more.j2`。`pppoe.j2` が読み込む）。取り込みも足しました（`import/50_services.yaml` の `ppp2.profile.…`、`import/79_ppp_rest.yaml`）。`lcp retry-timer` が秒の倍数でない行は「読めなかった」です（表の列は秒）
- **止まるもの（G-601）**: 回数が 100 を超える、時間が 1〜30 秒でない
- **黙って外す（機器が何もしなくても同じ。adapt.yaml）**: PPPoE の IF の「DNS サーバのもらい方」request（`ipcp request-local-dns` は既定で有効。CRM p.7-9）、「つなぎっぱなしにする」（待ち・回数なし。PPPoE の IF は既定で `auto-connect`。「通信があるときだけつなぐ」の行では外しません）
- **置き換え（adapt.yaml。G-614 で知らせます）**: PPPoE の IF の「つながったらデフォルト経路を作る」は、その IF 向きのスタティックのデフォルト経路（`ip route default <IF>`）として書きます。同じ経路がもうあれば、黙って外します
- **書けない列・表（値があれば G-602）**: PPP の細かい設定のほかの列（認証の並びと細かい指定、CHAP・PAP を断る、WINS・マスク・相手のアドレスの扱い、MTU の自動、LCP の待ち、認証・無通信・NCP の時間、Multilink PPP、つなぎ直しの待ち・回数、かける番号、回線の見張りの番号）と、PPPoE の行の無い IF の行、表「回線の見張り」「PPPoE の受け口」。CRM に同じ働きの行を確かめていません（Multilink PPP の行〈`multilink …`〉は CRM の PPP プロファイルにありますが、PPPoE の IF で同じ働きになるかを確かめていないので書きません）

### スイッチ・802.1X・携帯の回線ほか（M32。別紙 A 3.37）

- 802.1X の新しい形・機器追跡・IPv6 の守り・RADIUS の細かい設定（M32。別紙 A 3.37 の 7 表と switchports の足した列）は書かない（G-602）。IX の 802.1X（CRM 5 章）は IF ごとの設定で、Cisco のスイッチのポートからどの IF に写すかと、既定（認証の単位など）の違いを確かめていない
- スパニングツリーの値（UplinkFast の更新の上限・MST のホップ数の上限・BPDU の送信の数・ブリッジアシュアランス・ポートの VLAN ごとのコストと優先度）は、この機器にスパニングツリーがないので書かずに知らせる（G-614。`sw3.stp.global`・`sw3.stp.port`）
- IGMP スヌーピング・DHCP スヌーピングの残り・ARP の ACL と ARP 検査の ACL・VLAN のアクセスマップ・MAC の ACL・LAG の IF の設定・リンク状態の連動・プライベート VLAN のトランク・自動の QoS・PoE の残り・ミラーの残りは、CRM で同じ働きの行を確かめていないので「使われなかった値」（G-602）。l2_settings の行を消す `sw.l2.empty` の条件に、M32 の列を足した（値があれば行を残して G-602 にする）
- 携帯の回線のモデム・接続先、PPPoE でない回線の無通信の時間・つなぐきっかけ・`pulse-time`、古い NetFlow、DHCP のクラス（M32。別紙 A 3.37）は書かない（G-602）。IX の携帯の回線は USB のデータ通信端末（CRM 4 章 USB-WAN の `mobile cid … pdp ip apn …`・`mobile number`・`auto-connect`・`idle-time`）で、Cisco の内蔵モデムとの対応（IF・端末・PPP プロファイルの認証）を確かめていない。古い NetFlow は IX になく（sFlow）、DHCP のクラスに当たる行は CRM で確かめていない

## kron・EEM・証明書の置き場所（別紙 B 12.4.2。2026-12-03）

CRM（ver.10.11 第1.1版）の 13 章 PKI・17 章 ネットワークモニタ・18 章 スケジューラ・19 章 コマンドリストと、FD（ver.10.11 第1.1版）の 2.29（スケジューラ機能）・2.28.4 の 12（コマンドリストの実行）・2.38.8（デジタル署名認証）・2.43（HTTPS）・7.2.2（秘密鍵の操作）で、2026-12-03 に確かめました。取り込みは `import/14_kron.yaml`、生成は `templates/kron.j2`（節 `kron`。いちばん後ろ）、置き換えは `adapt.yaml` の `mg3.*`（計画は `templates/eem_plan.j2`・`kron_plan.j2`）。見本は `tests/import/kron`・`tests/render/kron_adapt`・`tests/render/kron_failed`（架空の値）。

| 行 | 表・列 |
|---|---|
| `command-action list <名前>`（Ver.9.2 までの `scheduler list <名前>` も）の下の `command <番号> <コマンド>` | kron_policies（番号の順に 1・2・3…。書き方のメーカーは nec_ix） |
| `scheduler timetable <リスト> datetime <時> <分> [<日か曜日> [<月>]]` | kron_occurrences（`at <時>:<分 2 桁>[ <月> <日> \| <日> \| <曜日>]`、recurring。名前は「リスト名-<そのリストの何番目の予定か>」） |
| `scheduler timetable <リスト> interval [hour <時>] [minute <分>]` | kron_occurrences（`in <時>:<分 2 桁>`、recurring） |

- **打つコマンド**: Cisco の行（書き方のメーカー cisco_ios）は、CRM で同じコマンドを確かめたものだけを NEC IX のコマンドにします（`write memory`・`write`・`copy running-config startup-config` → `write memory`、`show ip interface brief` → `show ip interface`、`show running-config`・`show startup-config`・`show version`・`show clock`・`show interfaces`・`show ip interface`・`show ip route`・`show tech-support`・`clear counters`・`reload` はそのまま。コマンドリストはグローバルコンフィグモードで動き、これらはそのモードで打てます）。直したものは G-614 で知らせます。ほかのコマンドと `show logging`（コマンドリストで打てない。FD 2.29.6）は、理由を付けて止めます。人が NEC IX のコマンドに書き直し、「書き方のメーカー」を nec_ix にした行はそのまま書きます
- **予定**: `at` の予定を `datetime`、`in` の予定（24 時間まで）を `interval` で書きます。1 回だけ（oneshot。年が要る）・起動のとき（system-startup）・日と曜日の両方は止めます。予定の名前は NEC IX に無いので、2 つ以上のコマンドの名前を持つ予定は名前ごとに分けて書き（知らせない）、比べるときは中身で行を合わせます（auto_name）。動かすユーザ・「誤りが出たら止める」は外して知らせます
- **EEM**: 時刻で動く手順（`event timer cron`・`watchdog`・`countdown`）と手で動かす手順（`event none`）を、決まった時刻に打つコマンドと予定に置き換えて書きます（手順ごとに G-614）。cron の範囲・並び・刻みは、24 件までの予定に展開します。`action … cli command` を打つコマンドに、`action … reload` を `reload` にし、`enable`・説明・syslog の知らせ・`maxrun`・名前の後ろの指定は外し、変数（`$<名前>`）は値を入れて外します。syslog・SNMP・回線監視（track）などの出来事で動く手順は止めます（ネットワークモニタのコマンドリストの実行〈`action … command-action-list`〉は、出来事が続く間くり返すので、1 回だけ打つ EEM と動きが違います。CRM 17-4）
- **証明書の置き場所**: NEC IX は証明書と鍵を設定に持たず、操作（`pki cert import`・`pki pkcs12 import`・`pki private-key generate rsa`）で機器に入れます。行は書かずに外し、入れ方を知らせます（G-614）。失効の確かめ方が crl・ocsp・空（Cisco の既定の crl）の行は、NEC IX に確かめる設定が見当たらず、失効した証明書も受け入れることになるので止めます（自分で署名する置き場所は除きます） Web の管理（HTTPS）の証明書の置き場所は、失効の確かめ方があっても止めません（機器が見せる証明書で、相手の証明書を確かめないため。お知らせに書きます）。
- **読まない行**: `scheduler timetable … datetime` の時か分が `*`（毎時・毎分）の行、年まで書いた行（1 回だけ）、曜日と月の行（表の予定に当たる形がありません）。`scheduler execute`・`command-action execute` などは操作で、設定ではありません
- **確かめていないこと**: `show running-config` に出る `scheduler timetable` の位置と字下げ（FD の例ではグローバルの行）、`command` の行の字下げ（FD の例では 2 つ）。実機の出力では確かめていません

## OS の版（M32。2026-12-03。仕様書 14.34.7・別紙 B 6.1）

NEC IX は、OS の版で使える機能が違います。このパックが書く機能のうち、公開資料に「この版から」とあるものを、機種の定義（`models.yaml`）の `since` に並べました。機器の表の「生成先の OS 版」に版（例 `10.4`。`Ver.10.4.16` のようにも書けます）を書くと、それより新しい版で入った機能を使う行をチェック G-615（エラー）が止めます。空のままなら、版で入った機能を書いたことを G-616（情報）が機器に 1 件で知らせます。全部の機種に当たります。

- 資料: CRM ver.10.11 対応 第1.1版の各章の「■ Version x.y コマンド変更情報」（追加コマンド一覧）と、FD ver.10.11 対応 第1.1版の本文の「Ver.x 以降」。版は資料の書き方そのままです
- 資料に版の記述が無い機能は、全部の版で使えるとみなします。CRM の「変更コマンド一覧」に載るだけ（何が変わったかを書かない）のオプションも同じです。FD は「Ver9.0 以前の対応バージョンは明記しません」と書きます（1.2.1）。CRM の変更情報は Version 2.0 からあります
- 式は、パックの置き換え（`adapt.yaml`）の前の設計データで調べます。ゾーンのファイアウォールの置き換えが使う動的フィルタ（`ip access-list dynamic`）は Version 2.0 からです
- FD 2.42 は「Ver9.6 以降では HTTP サーバの有効化設定はインタフェースコンフィグモード」と書きますが、このパックは今までどおり全体の `http-server ip enable` を書きます

| 版 | 機能 | 表 | 当たる行 |
|---|---|---|---|
| 10.9 | BGP の受け身のネイバー | `bgp_neighbors` | `row.passive == true` |
| 10.9 | IKEv2 の DH グループ MODP-3072 | `ipsec_tunnels` | `row.ike_version == '2' and (row.ike_dh == 'dh15' or row.pfs == 'dh15')` |
| 10.8 | 標準プロビジョニング方式（DS-Lite・IPIP の自動設定） | `tunnels` | `row.type in ['auto_ds_lite', 'auto_ipip']` |
| 10.5 | IKEv2 の AES-GCM | `ipsec_tunnels` | `row.ike_version == '2' and (row.esp_encryption in ['aes128gcm', 'aes256gcm'] or row.ike_encryption in ['aes128gcm', 'aes256gcm'])` |
| 10.5 | 2.5・5 Gbps の速度 | `interfaces` | `row.speed in ['2500', '5000']` |
| 10.4 | BSR の候補 | `routing_settings` | 列 `pim_bsr_candidate_if` に値 |
| 10.4 | RP の候補 | `routing_settings` | 列 `pim_rp_candidate_if` に値 |
| 10.4 | 固定の RP を優先する（rp-override） | `pim_rps` | `row.override == true` |
| 10.4 | SNMPv3 のグループ | `snmp_groups` | 全部の行 |
| 10.4 | SNMPv3 のユーザ | `snmp_users` | 全部の行 |
| 10.4 | SNMPv3 の通知先 | `snmp_hosts` | `row.version == '3'` |
| 10.2 | MAP-E の OCN バーチャルコネクト | `tunnels` | `row.type == 'map_e' and row.provider == 'ocn'` |
| 10.2 | PPPoE だけをブリッジする | `bridge_groups` | `row.bridge_only_pppoe == true` |
| 10.1 | MAP-E | `tunnels` | `row.type == 'map_e'` |
| 10.0 | ND プロキシ | `ipv6_interfaces` | 列 `nd_proxy` に値 |
| 10.0 | RA で DNS サーバを配る | `ipv6_interfaces` | 列 `ra_dns` に値 |
| 9.7 | L2TPv2 の LAC | `l2tp_groups` | `row.role == 'lac'` |
| 9.6 | VRF の BGP | `bgp_processes` | 列 `vrf` に値 |
| 9.5 | VRF | `vrfs` | 全部の行 |
| 9.5 | IF の VRF | `interfaces` | 列 `vrf` に値 |
| 9.4 | 10 Gbps の速度 | `interfaces` | `row.speed == '10000'` |
| 9.4 | サブ IF の数の上限 | `interfaces` | 列 `max_subinterfaces` に値 |
| 9.4 | ログに機器の名前を付ける | `devices` | `row.log_origin == 'hostname'` |
| 9.3 | ポートで覚える MAC の数 | `interfaces` | 列 `bridge_table_size` に値 |
| 9.2 | IKEv2 のトランスポートモード | `ipsec_tunnels` | `row.ike_version == '2' and row.ipsec_mode == 'transport'` |
| 9.2 | IKEv2 の NAT 越え | `ipsec_tunnels` | `row.ike_version == '2' and row.nat_traversal == true` |
| 9.2 | EtherIP の宛先の名前（FQDN） | `tunnels` | `row.type == 'etherip' and row.destination_fqdn != ''` |
| 9.2 | IF の断の監視 | `tracks` | `row.type == 'interface'` |
| 9.1 | GRE の IPv6 でのカプセル化 | `tunnels` | `row.type == 'gre' and row.destination_v6 != ''` |
| 8.11 | BVI の数 | `l2_settings` | 列 `bvi_count` に値 |
| 8.10 | L2TPv2 の LNS | `l2tp_groups` | `row.role == 'lns'` |
| 8.9 | 経路制御の方針のコミュニティ（条件） | `route_policies` | 列 `match_community` に値 |
| 8.9 | 経路制御の方針のコミュニティ（付ける） | `route_policies` | 列 `set_community` に値 |
| 8.9 | 経路制御の方針のコミュニティ（外す） | `route_policies` | 列 `set_community_delete` に値 |
| 8.9 | ループ検出 | `interfaces` | `row.loop_detect == true or row.loop_detect_action != ''` |
| 8.9 | ループ検出 | `l2_settings` | `row.loop_detect_interval != '' or row.loop_detect_threshold != '' or row.loop_detect_window != ''` |
| 8.9 | DHCPv6-PD のプレフィックスの再配布 | `ipv6_interfaces` | 列 `dhcp_pd_from` に値 |
| 8.9 | DHCPv6-PD のプレフィックスの再配布 | `ipv6_interfaces` | 列 `dhcp_pd_pool` に値 |
| 8.8 | IKEv2 の相手の名前（FQDN） | `ipsec_tunnels` | `row.ike_version == '2' and row.peer_address != '' and not ((row.peer_address ~ '/32') is cidr) and not ((row.peer_address ~ '/128') is cidr)` |
| 8.8 | リンクアグリゲーション | `lags` | 全部の行 |
| 8.8 | ローカルプロキシ ARP | `interfaces` | `row.local_proxy_arp == true` |
| 8.8 | BVI の VRRP | `fhrp` | `row.if_name is startingwith('BVI')` |
| 8.8 | NGN のトンネルの条件 | `qos_class_matches` | 列 `ngn_if` に値 |
| 8.7 | つながっている間だけ有効な経路 | `static_routes` | `row.connected_only == true` |
| 8.7 | IKEv2 | `ipsec_tunnels` | `row.ike_version == '2'` |
| 8.7 | SSH の AAA のリスト | `remote_access` | `row.auth_list != '' and 'ssh' in row.protocols` |
| 8.6 | HMAC-SHA2 | `ipsec_tunnels` | `row.esp_hash in ['sha256', 'sha384', 'sha512'] or row.ike_hash in ['sha256', 'sha384', 'sha512'] or row.ah_hash in ['sha256', 'sha384', 'sha512']` |
| 8.6 | ブリッジの保護ポート | `interfaces` | `row.bridge_protected == true` |
| 8.6 | IPv6 の VRRP | `ipv6_fhrp` | 全部の行 |
| 8.5 | 回線監視で VRRP の優先度を変える | `fhrp` | 列 `track` に値 |
| 8.5 | 回線監視の待ち時間（ミリ秒） | `tracks` | `row.timeout and row.timeout % 1000 != 0` |
| 8.5 | 回線監視をまとめる | `tracks` | `row.type == 'list'` |
| 8.5 | 監視断のとき IF を止める | `tracks` | 列 `shutdown_ifs` に値 |
| 8.4 | PIM-SM | `interfaces` | 列 `pim_mode` に値 |
| 8.4 | PIM-SM の RP | `pim_rps` | 全部の行 |
| 8.4 | IGMP の静的なグループ | `interfaces` | 列 `igmp_static_groups` に値 |
| 8.4 | MDI/MDI-X の固定 | `interfaces` | 列 `mdi` に値 |
| 8.3 | 内蔵スイッチのスケジューラ | `interfaces` | 列 `switch_qos_scheduler` に値 |
| 8.3 | ポートミラー | `mirror_sessions` | 全部の行 |
| 8.1 | BGP のデフォルト経路の広告 | `bgp_neighbors` | `row.default_originate == true` |
| 8.1 | AES-CBC 192・256 bit | `ipsec_tunnels` | `row.esp_encryption in ['aes192', 'aes256'] or row.ike_encryption in ['aes192', 'aes256']` |
| 8.1 | RA を受けてアドレスを自動設定 | `ipv6_interfaces` | `row.autoconfig == true` |
| 8.0 | BGP のクラスタ ID | `bgp_processes` | 列 `cluster_id` に値 |
| 8.0 | BGP のルートリフレクタ | `bgp_neighbors` | `row.route_reflector_client == true` |
| 7.5 | IKE の NAT 越え | `ipsec_tunnels` | `row.ike_version != '2' and row.nat_traversal == true` |
| 7.5 | Web の管理（HTTP） | `devices` | `row.http_server == true` |
| 7.5.50 | DHCP の起動のファイル名 | `dhcp_pools` | 列 `bootfile` に値 |
| 7.5.50 | DHCP の起動のサーバ | `dhcp_pools` | 列 `next_servers` に値 |
| 7.4 | SNMP のパケットの大きさ | `mgmt_settings` | 列 `snmp_packet_size` に値 |
| 7.4 | OSPF の受信の絞り込み（プレフィックスリスト） | `ospf_processes` | 列 `filter_in_prefix_list` に値 |
| 7.4 | OSPF の受信の絞り込み（経路制御の方針） | `ospf_processes` | 列 `filter_in_policy` に値 |
| 7.4 | OSPF の NSSA | `ospf_areas` | `row.type in ['nssa', 'totally_nssa']` |
| 7.3 | 優先して送る（LLQ） | `qos_policies` | `row.priority == true` |
| 7.2 | EtherIP | `tunnels` | `row.type == 'etherip'` |
| 7.2 | syslog の IPv6 のサーバ | `syslog_servers` | `':' in row.server` |
| 7.1 | SNMP の IPv6 の通知先 | `snmp_hosts` | `':' in row.host` |
| 6.3 | OSPFv3 | `ospfv3_processes` | 全部の行 |
| 6.3 | OSPFv3 | `ospfv3_interfaces` | 全部の行 |
| 6.3 | OSPFv3 | `ospfv3_areas` | 全部の行 |
| 6.3 | OSPFv3 | `ospfv3_redistribute` | 全部の行 |
| 6.2 | BGP の MD5 認証 | `bgp_neighbors` | 列 `password` に値 |
| 6.2 | ブリッジ | `bridge_groups` | 全部の行 |
| 6.2 | IF のブリッジグループ | `interfaces` | 列 `bridge_group` に値 |
| 6.2 | ブリッジと L3 の併用 | `l2_settings` | `row.bridge_irb == true` |
| 6.2 | DHCPv6-PD でプレフィックスをもらう | `ipv6_interfaces` | 列 `pd_request` に値 |
| 6.2 | QoS グループを付ける | `qos_policies` | 列 `set_qos_group` に値 |
| 6.2 | QoS グループの条件 | `qos_class_matches` | 列 `qos_group` に値 |
| 6.2 | NTP サーバとして動く | `devices` | `row.ntp_serve == true` |
| 6.2 | NTP の親として動く | `devices` | 列 `ntp_master` に値 |
| 6.0 | AAA | `devices` | `row.aaa == true` |
| 6.0 | AAA の方式 | `aaa_methods` | 全部の行 |
| 6.0 | RADIUS のサーバ | `aaa_servers` | 全部の行 |
| 6.0 | RADIUS のサーバグループ | `aaa_server_groups` | 全部の行 |
| 6.0 | コンソールの AAA のリスト | `devices` | 列 `console_auth_list` に値 |
| 6.0 | Telnet の AAA のリスト | `remote_access` | `row.auth_list != '' and 'telnet' in row.protocols` |
| 6.0 | パスワードを暗号化して保存 | `devices` | 列 `password_encryption` に値 |
| 6.0 | ネットワーク単位の静的 NAT | `nat_rules` | `row.type == 'static_network'` |
| 5.2 | BGP のネイバーの経路制御（受信） | `bgp_neighbors` | 列 `filter_in` に値 |
| 5.2 | BGP のネイバーの経路制御（送信） | `bgp_neighbors` | 列 `filter_out` に値 |
| 5.2 | GRE | `tunnels` | `row.type == 'gre'` |
| 5.2 | 802.1Q の最小フレーム長 | `interfaces` | 列 `dot1q_min_frame` に値 |
| 5.2 | IF の帯域幅 | `interfaces` | 列 `bandwidth` に値 |
| 5.2 | CoS を付ける | `qos_policies` | 列 `set_cos` に値 |
| 5.2 | CoS の条件 | `qos_class_matches` | 列 `cos` に値 |
| 5.2 | 機器内にログを溜める | `devices` | `row.log_buffer == true` |
| 5.1 | マルチキャストの転送 | `routing_settings` | `row.multicast_routing == true` |
| 5.1 | IGMP の版 | `interfaces` | 列 `igmp_version` に値 |
| 5.1 | IGMP の問い合わせの間隔 | `interfaces` | 列 `igmp_query_interval` に値 |
| 5.1 | IGMP の応答を待つ時間 | `interfaces` | 列 `igmp_query_max_response_time` に値 |
| 5.0 | 802.1Q のサブ IF | `interfaces` | 列 `encap_vlan` に値 |
| 5.0 | 回線監視 | `tracks` | 全部の行 |
| 4.3 | 内蔵スイッチの VLAN グループ | `switchports` | `row.mode != 'routed'` |
| 4.2 | 転送のキャッシュ | `devices` | `row.forward_cache == true` |
| 4.2 | 転送のキャッシュ（IPv6） | `devices` | `row.forward_cache_ipv6 == true` |
| 4.2 | DHCP のオプション | `dhcp_options` | 全部の行 |
| 4.0 | 経路制御の方針の AS パスに足す AS | `route_policies` | 列 `set_as_path_prepend` に値 |
| 4.0 | 経路制御の方針のローカルプリファレンス | `route_policies` | 列 `set_local_preference` に値 |
| 4.0 | 経路制御の方針のオリジン | `route_policies` | 列 `set_origin` に値 |
| 4.0 | OSPF の受動 IF | `ospf_interfaces` | `row.passive == true` |
| 4.0 | RIP・RIPng のプロセス | `rip_processes` | 全部の行 |
| 4.0 | IF の説明 | `interfaces` | 列 `description` に値 |
| 4.0 | プロキシ ARP | `interfaces` | `row.proxy_arp == true` |
| 4.0 | TCP MSS の調整 | `interfaces` | 列 `tcp_mss` に値 |
| 4.0 | IPv6 の TCP MSS の調整 | `ipv6_interfaces` | 列 `tcp_mss` に値 |
| 4.0 | RTP のポートの条件 | `qos_class_matches` | 列 `rtp_port_start` に値 |
| 4.0 | IF のシェーピング | `qos_bindings` | 列 `shape_bps` に値 |
| 3.0 | ICMP リダイレクト | `interfaces` | 列 `icmp_redirects` に値 |
| 3.0 | IPv6 の MTU | `ipv6_interfaces` | 列 `mtu` に値 |
| 3.0 | IPv6 の ICMP リダイレクト | `ipv6_interfaces` | 列 `icmp_redirects` に値 |
| 3.0 | クラスごとのシェーピング | `qos_policies` | 列 `shape_bps` に値 |
| 2.0 | DHCP サーバ | `dhcp_pools` | 全部の行 |
| 2.0 | 動的フィルタ | `acls` | `row.type == 'stateful'` |
| 2.0 | 動的フィルタ（ゾーンのファイアウォールの置き換え） | `fw_zone_pairs` | 全部の行 |

## 同梱の基本ルール

`rules.yaml` に、NEC の公開ページの注意事項から作った行のルールがあります（別紙 C 4.7）。使うのは新規コンフィグのチェックだけで、指摘は N-903・N-904 として出ます。止めるときは `project.yaml` の `checks.disable` に ID か `B-*`、重さは `checks.severity` で変えます。

根拠にした資料（NEC の UNIVERGE IX シリーズの技術情報。2026-12-03 に読みました）:

| 略号 | 資料 |
|---|---|
| SEC | 「HTTPサーバやtelnetサーバの外部インターネット公開に関する注意事項」（2017-12-22 初版。https://jpn.nec.com/univerge/ix/Support/Security-Info/cyber-security.html ） |
| NV25 | 「脆弱性レポート（NV25-005）」（2025-09-17 初版、2025-10-03 改版。https://jpn.nec.com/univerge/ix/Support/Security-Info/NV25-005.html ） |
| JVN | 「脆弱性レポート（JVN#53958863）」（2024-11-29 初版、2025-09-02 改版。https://jpn.nec.com/univerge/ix/Support/Security-Info/JVN/JVN53958863.html ） |

| ID | 題名 | 重さ | 見る行 | 根拠 |
|---|---|---|---|---|
| B-201 | Web の管理（HTTP サーバ）が動いている | 警告 | `http-server ip enable`・`http-server ipv6 enable` | NV25・JVN の「回避策」（`no http-server ip enable`・`no http-server ipv6 enable` で HTTP(S) サーバを止める。止められなければ、フィルタで接続元を絞る）、SEC の「はじめに」 |
| B-202 | Telnet のサーバが動いている（接続元を絞っているか確かめる） | 警告 | `telnet-server ip enable` | SEC の「はじめに」「IXルータにおける防御について」「アクセスリストによる防御例」（`telnet-server ip access-list`） |
| B-203 | SSH のサーバの接続元をアクセスリストで絞っていない | 情報 | `ssh-server ip access-list <名前>` が無ければ | SEC の「アクセスリストによる防御例」 |

- 行のルールは、ほかの行があるかどうかを条件にできません。そのため B-202 は、アクセスリストで絞っていても、トンネル IF の下に書いた形（SEC の L2TP/IPsec の例）でも指摘します。確かめたうえで承認してください。B-203 は、SSH を使わない機器にも出ます（情報）
- 入れなかったもの: コマンドリファレンスの「パスワード長は 8 文字以上に設定することを推奨」（2 章 `username`・`password`）は、コンフィグにはハッシュしか出ないため、行では確かめられません。`service password-encryption` は、資料に推奨の記述が見つからなかったため入れていません

## 実機で確かめたこと（2026-12-03）

生成の試験の見本（架空の値）を、NEC IX シリーズの検証機 1 機種の設定モードに流しました（保存はせず、確かめた後に再起動で元に戻しています）。

**誤りと分かり、直したもの**

| 設定 | 今まで書いていた形 | 機器が受け付ける形 |
|---|---|---|
| OSPF のエリアの種類・集約・仮想リンク | `network … area <n>` より前に `area <n> …` | `network … area <n>` を先に書く（エリアは、IF を入れて初めてできます） |
| GRE のトンネル | `tunnel mode gre` | `tunnel mode gre ip`（相手が IPv6 なら `tunnel mode gre ipv6`）。取り込みはどちらも読みます |
| OSPF への BGP の再配布 | `redistribute bgp …` | `redistribute bgp <AS 番号> …`（BGP の表の AS 番号を書きます。無ければ G-601） |
| BGP への OSPF の再配布 | `redistribute ospf …`（プロセス番号なし） | `redistribute ospf <プロセス番号> …`。空のときは、OSPF のプロセスが 1 つならその番号を入れて G-614 で知らせます。決められなければ G-601 |
| QoS の優先のクラス | `priority` だけ | `priority <kbps>`・`priority percent <%>`。帯域が無ければ G-601 で知らせます |
| 回線監視（IPv4 の到達性） | `event <n> ip unreach-host <宛先>` | `event <n> ip unreach-host <宛先> <出口の IF> …`。「監視の出口の IF」が空のときは、監視先と同じネットワークの IF、無ければ送信元の IF を出口にして書き、G-614 で知らせます（別メーカーのコンフィグには出口の IF が無いため）。どちらも無ければ G-606 で知らせます |
| OSPF の簡易認証の鍵・VRRP の認証の鍵 | 長さを見ていなかった | 8 文字まで。9 文字以上は G-601 で知らせます |

**機器が保存する書き方に合わせたもの**（見本を 1 件ずつ流し、機器が保存した文面を読み戻して、送った行と比べました。生成する文面と取り込みの規則の両方を、機器の書き方にしています）

| 設定 | 今までの形 | 機器が保存する形 |
|---|---|---|
| 再配布（OSPF・OSPFv3・RIP） | `… tag <n> route-map <名前>` | `… route-map <名前> tag <n>` |
| OSPF の仮想リンク | `… dead-interval <n> hello-interval <n>` | `… hello-interval <n> dead-interval <n>` |
| IPsec の `autokey-map` | `… peer <相手> pfs <群> <提案>` | `… peer <相手> <提案> pfs <群>` |
| IPsec の動的なマップ | `ipsec dynamic-map <名前> <ACL> ike <方針> <提案>` | `ipsec dynamic-map <名前> <ACL> <提案> ike <方針>`（`ike-binding` も同じ。取り込みはどちらも読みます） |
| 静的経路 | `… metric <n> distance <n>` | `… distance <n> metric <n>` |
| BGP の集約 | `aggregate-address <宛先> as-set summary-only` | `aggregate-address <宛先> summary-only as-set` |
| 動的フィルタのタイマ | `tcp-idle-time`・`udp-idle-time` | `tcp-idle-timeout`・`udp-idle-timeout`（取り込みはどちらも読みます） |
| トンネルの監視（既定の 10 秒・3 回） | `tunnel keepalive period 10 retries 3` | `tunnel keepalive` だけ（取り込みは 10 秒・3 回と読みます） |
| OSPF・OSPFv3 のエリアの集約（広告する） | `area <n> range <宛先> advertise` | OSPFv3 は `advertise` を省いて保存します（取り込みは、無ければ広告すると読みます） |
| SNMP の設置場所・連絡先 | 空白入りもそのまま書いていた | 1 語だけ。空白から後ろは機器が黙って落とします。空白は `-` に置き換えて書き、G-614 で知らせます |
| DHCPv6-PD で配るプレフィックスの時間（有効・推奨とも無期限） | `ia-pd prefix … life-time infinity infinity` | `life-time` を省いて保存します（無期限が既定値）。生成も省きます。ほかの値（`infinity 1200`・`600 600`・`1200 600`）は書いたまま保存されました（2026-12-04） |

機器は、ほかにも既定値を省いたり足したりして保存します（アクセスリストの `sport any`・`dport any`、`encapsulation dot1q <n> tpid 8100`、`match … normal`、`ike keepalive <名前> <n> 3` など）。これらは取り込みが読めることを確かめました。IPsec の動的なマップ・スケジュールなどの名前は、大文字で入れても**小文字で保存**されます。

**検証機の版（資料より古い）が受け付けなかったもの**（資料の版にはあるため、そのままにしています。古い版の機器へ流すときは気を付けてください）

SNMPv3（`snmpv3 …`）、PIM の BSR・RP 候補（`ip pim bsr-candidate`・`rp-candidate`・`rp-override`）、IKE の鍵の形の指定（`key-type hex`・`secret`）、IKEv2 の AES-GCM、BGP の `neighbor … passive`、`system subinterfaces`、`loop-detection`、ポートの `description` と `speed 2500`、`tunnel mode v6pv …`。

**機器の決まりとして分かったこと**: OSPF のプロセスは 1 台に 1 つ。DHCPv6-PD の `life-time` は 有効 → 推奨 の順で、推奨を有効より長くは書けません。
