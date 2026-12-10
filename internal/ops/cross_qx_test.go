package ops

import "testing"

// A switch goes from one vendor to the other, both ways: VLANs, access and
// trunk ports, a LAG, the interface of a VLAN, spanning tree and the
// management settings. A person only decides the names of the interfaces
// (the interface map); what the new pack writes in another way is told
// (G-614), and nothing is left to mend.
func TestCrossVendorQX(t *testing.T) {
	ports := map[string]string{
		"GigabitEthernet1/0/1": "GigabitEthernet1/0/1", "GigabitEthernet1/0/2": "GigabitEthernet1/0/2", "GigabitEthernet1/0/3": "GigabitEthernet1/0/3",
		"GigabitEthernet1/0/23": "GigabitEthernet1/0/23", "GigabitEthernet1/0/24": "GigabitEthernet1/0/24",
	}
	with := func(more map[string]string) map[string]string {
		out := map[string]string{}
		for k, v := range ports {
			out[k] = v
		}
		for k, v := range more {
			out[k] = v
		}
		return out
	}
	crossSites(t, "qx", []site{
		{
			old: "sw-c01.txt", oldHost: "sw-c01", newHost: "sw-q01", pack: "nec_qx",
			ifs:   with(map[string]string{"Port-channel1": "Bridge-Aggregation1", "Vlan10": "Vlan-interface10"}),
			first: 8,
			notes: []string{
				"「スパニングツリーを使う」が空なので、有効にして書きます",
				"「拡張システム ID」は書きません",
				"VTP の設定（transparent）は書きません",
				"「デフォルトゲートウェイ」192.0.2.126 を、デフォルト経路として書きます",
				"GigabitEthernet1/0/2: 「アクセスポートをすぐ転送にする」（全体の既定）は QX にないので、このポートに stp edged-port を書きます",
				"GigabitEthernet1/0/2: ストーム制御 5.00% を、5% として書きます",
				"GigabitEthernet1/0/3: トランクの「許可 VLAN」が空なので、all として書きます",
				"ユーザ admin: 「使える接続方式」が空なので、terminal・ssh・telnet で書きます",
			},
		},
		{
			// The other way: what only this device says (spanning tree
			// switched on, a description of a VLAN, what a user may log in
			// by) is left out, and told. A list that counts from 0 is
			// counted anew.
			old: "sw-q11.txt", oldHost: "sw-q11", newHost: "sw-c11", pack: "cisco_ios",
			ifs:   with(map[string]string{"Bridge-Aggregation1": "Port-channel1", "Vlan-interface10": "Vlan10"}),
			first: 4,
			notes: []string{
				"ACL sample-in: 順番が 0 から始まっています（Cisco の順番は 1 以上です）。同じ並びのまま、10・20・30 … と振り直して書きます",
				"「スパニングツリーを使う」の「有効」は書きません",
				"ユーザ admin: 「使える接続方式」（ssh・terminal）は書きません",
				"VLAN 10 の説明「sample office floor」は書きません",
			},
		},
		{
			// A layer-3 switch with what the second round reads: numbered
			// access lists (the pack gives them numbers of the new device,
			// in the lists and in what names them), a remark, a filter that
			// drops what no entry matches, a watch of the line, a routing
			// policy with a community, port security, banners and the
			// console.
			old: "l3-c31.txt", oldHost: "l3-c31", newHost: "l3-q31", pack: "nec_qx",
			ifs:   map[string]string{"GigabitEthernet1/0/1": "GigabitEthernet1/0/1", "GigabitEthernet1/0/24": "GigabitEthernet1/0/24", "Vlan10": "Vlan-interface10"},
			first: 10,
			notes: []string{
				"ACL 10: 番号を QX の番号 2010 に付け替えて書きます",
				"ACL 110: 番号を QX の番号 3010 に付け替えて書きます",
				"ACL 3010 の 10 番: 注記の行を、次の行（20 番）の注記として書きます",
				"ACL 3010: IF に当てていますが、最後の行が「すべての通信」の行ではありません",
				"「スパニングツリーを使う」が空なので、有効にして書きます",
				"ポートセキュリティを使うポートがあるので、port-security enable を書きます",
				"覚えた MAC アドレスを設定に残します",
				"違反のときの動作 restrict を、protect として書きます",
				"回線監視 1: 「断と判断する回数」が空なので、1 回として書きます",
				"ユーザ admin: 「使える接続方式」が空なので、terminal・ssh・telnet で書きます",
			},
		},
		{
			// The other way: a hybrid port that is a trunk in effect, a
			// filter whose rest is passed (said in full by the import),
			// secrets the device saved (they stop the run until a person
			// writes them anew). A rate of storm suppression is written
			// as a rate.
			old: "l3-q41.txt", oldHost: "l3-q41", newHost: "l3-c41", pack: "cisco_ios",
			ifs: map[string]string{"GigabitEthernet1/0/1": "GigabitEthernet1/0/1", "GigabitEthernet1/0/24": "GigabitEthernet1/0/24", "Vlan-interface10": "Vlan10"},
			stops: []string{
				"SNMP コミュニティに、別メーカーの機器が暗号化した形の値があります",
				"の認証の鍵は、別メーカーの機器が暗号化した形です",
			},
			// The version and the key of VRRP and how often a probe may fail
			// have no line in the pack of the new vendor. (The comment tied
			// to an entry of a list has one: a remark with the number of the
			// entry.)
			unused: []string{"版", "断と判断する回数"},
			// The two steps that stop make the configuration one that is
			// not whole: it is not read back, so the round trip tells
			// nothing of the lines written from the rows as they were.
			first: 11,
			mend: [][5]string{
				{"SNMP コミュニティ", "コミュニティ", "cipher $c$3$sampleSampleSampleSampleSample", "コミュニティ", "example-ro"},
				{"冗長化（VRRP・HSRP）", "グループ番号", "10", "認証の鍵", ""},
				{"冗長化（VRRP・HSRP）", "グループ番号", "10", "認証", ""},
				{"冗長化（VRRP・HSRP）", "グループ番号", "10", "版", ""},
				{"回線監視", "番号・名前", "1", "断と判断する回数", ""},
			},
			notes: []string{
				"ACL 2000: 順番が 0 から始まっています",
				"ACL 3000: 順番が 0 から始まっています",
				"ACL 2000: この番号は、Cisco の standard の ACL の番号ではないので",
				"名前 ACL-3000 に付け替えて書きます",
				"「スパニングツリーを使う」の「有効」は書きません",
				"GigabitEthernet1/0/1: モード hybrid を、trunk として書きます",
				"ユーザ admin: 「使える接続方式」（ssh）は書きません",
			},
		},
		{
			// What the two vendors name alike since the columns were made
			// one (appendix A 3.22 and 3.24): the region and the instances
			// of MST, the timers and the root of the common tree, the
			// guards, the cost and the priority of a port, storm control as
			// a rate, the short LACP timeout, DHCP snooping, a port mirror.
			old: "sw-q51.txt", oldHost: "sw-q51", newHost: "sw-c51", pack: "cisco_ios",
			ifs:   with(map[string]string{"Bridge-Aggregation1": "Port-channel1"}),
			first: 2,
			notes: []string{
				"「スパニングツリーを使う」の「有効」は書きません",
				"「ルートブリッジの指定（機器全体）」primary を、MST のインスタンス 0（共通の木）の指定として書きます",
			},
		},
		{
			// A switch with what M32 writes on NEC QX (spec 14.34.6): AAA
			// with a RADIUS server group, summer time, SSH, NTP as a
			// reference clock and the list of who may ask it, ARP
			// inspection, IP source guard, 802.1X with MAC authentication,
			// a protected port, a static MAC address, LLDP. Nothing is
			// left to mend: what the device takes another way is told.
			old: "sw-c61.txt", oldHost: "sw-c61", newHost: "sw-q61", pack: "nec_qx",
			ifs:   map[string]string{"GigabitEthernet1/0/1": "GigabitEthernet1/0/1", "GigabitEthernet1/0/2": "GigabitEthernet1/0/2", "Vlan10": "Vlan-interface10"},
			first: 12,
			notes: []string{
				"802.1X: QX は、何も書かなければ EAP を自分で終わらせ、サーバには CHAP で問い合わせます",
				"「スパニングツリーを使う」が空なので、有効にして書きます",
				"ユーザ admin: 「使える接続方式」が空なので、terminal・ssh・telnet で書きます",
				"ACL 10: 番号を QX の番号 2010 に付け替えて書きます",
				"AAA の方式（authentication・login）のリスト LIST-SAMPLE-CON は書きません",
				"方式 if_authenticated（認証が済んでいれば通す）は書きません",
				"AAA のサーバ RAD-SAMPLE-1: 名前をアドレス（192.0.2.21）にして書きます",
				"RADIUS のサーバグループ RAD-SAMPLE: 「サーバへ送るユーザ名」が空なので、入力したとおりに送るように書きます",
				"QX のコンソールは、何も書かなければ確かめずに入れます",
				"「DHCP スヌーピングの VLAN」（10）は書きません",
				"GigabitEthernet1/0/1: 「ARP の上限を見る長さ（秒）」は書きません",
				"GigabitEthernet1/0/1: 「認証を試す順」「認証の優先順」は書きません",
			},
		},
		{
			// PoE ports and a RADIUS server group (spec 14.34.6, the
			// addition of 2026-12-03): the priorities, a limit, static as
			// the priority critical, a port without power. What QX has no
			// line for is told; the user name goes to the server as it was
			// typed, the way the old device sent it.
			old: "sw-c62.txt", oldHost: "sw-c62", newHost: "sw-q62", pack: "nec_qx",
			ifs:   map[string]string{"GigabitEthernet1/0/1": "GigabitEthernet1/0/1", "GigabitEthernet1/0/2": "GigabitEthernet1/0/2", "GigabitEthernet1/0/3": "GigabitEthernet1/0/3", "GigabitEthernet1/0/4": "GigabitEthernet1/0/4", "Vlan20": "Vlan-interface20"},
			first: 7,
			notes: []string{
				"RADIUS のサーバグループ RAD-SAMPLE-B: 「サーバへ送るユーザ名」が空なので、入力したとおりに送るように書きます",
				"AAA のサーバ RAD-SAMPLE-2: 名前をアドレス（198.51.100.21）にして書きます",
				"「スパニングツリーを使う」が空なので、有効にして書きます",
				"GigabitEthernet1/0/2: 次の PoE の設定は書きません（NEC QX のコマンドマニュアルの PoE の説明に当たる行がありません。QX は、上限より多くの電力を求める機器には給電しません）: PoE の使いすぎを止める",
				"GigabitEthernet1/0/3: 次の PoE の設定は書きません（NEC QX のコマンドマニュアルの PoE の説明に当たる行がありません。QX は、上限より多くの電力を求める機器には給電しません）: 電源が戻ったらすぐ給電する（Fast PoE）",
				"GigabitEthernet1/0/3: PoE の static（先に電力を取っておく）は、優先度 critical（電力を保証して取っておき、止めない）として書きます。「PoE の優先度」（high）は、critical に含まれるので書きません",
				"ユーザ admin: 「使える接続方式」が空なので、terminal・ssh・telnet で書きます",
			},
		},
		{
			// The limits of the ports of an older Catalyst as rates (spec
			// 14.34.5, the second round of 2026-12-03): a FastEthernet port
			// moved to a Gigabit Ethernet port keeps the rate of the old
			// port (the speed of its kind goes with the row), a port with a
			// fixed speed, a queue served first; the power budgeted and
			// Perpetual PoE, which QX does without a line.
			old: "sw-c63.txt", oldHost: "sw-c63", newHost: "sw-q63", pack: "nec_qx",
			ifs:   map[string]string{"FastEthernet0/1": "GigabitEthernet1/0/1", "FastEthernet0/2": "GigabitEthernet1/0/2", "GigabitEthernet0/1": "GigabitEthernet1/0/25", "Vlan20": "Vlan-interface20"},
			first: 6,
			notes: []string{
				"「スパニングツリーを使う」が空なので、有効にして書きます",
				"GigabitEthernet1/0/1: 出力の上限 50% を 50000 kbps（qos lr outbound）、待ち行列 3 の上限 1/3 を 33328 kbps（qos gts queue 2）にして書きます。換算したポートの速さは 100 Mbps です（元のポートの種類の最大の速さ。速度は相手と決めるので、遅い速さでつながると、元の機器より多く通ります）。kbps は 8 きざみに切り下げました",
				"GigabitEthernet1/0/25: 待ち行列 2 の上限 1/8 を 12496 kbps（qos gts queue 1）にして書きます。待ち行列 1 の上限 1/25 は、優先して送る待ち行列なので元の機器でも使われず、書きません。換算したポートの速さは 100 Mbps です（「速度」の値）。kbps は 8 きざみに切り下げました",
				"GigabitEthernet1/0/1: 次の PoE の設定は書きません（NEC QX のコマンドマニュアルの PoE の説明に当たる行がありません。QX は、上限より多くの電力を求める機器には給電しません）: PoE の使いすぎを記録する・PoE の見込みの電力（6300 mW）",
				"「再起動の間も給電を続ける（Perpetual PoE）」（GigabitEthernet1/0/2）は書きません。NEC QX は行が無くても、reboot で再起動する間は給電を続けます（無停止給電。電源の抜き差し・瞬断、BootMenu でのソフトウェアの更新、PoE のファームウェアの更新のときは止まります）",
				"「PoE の見込みの電力（既定）」（7000 mW）は書きません（NEC QX のコマンドマニュアルの PoE の説明に当たる行がありません）",
			},
		},
	})
}
