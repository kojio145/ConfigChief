package ops

import "testing"

// A router with PIM sparse mode, a static RP that wins over BSR, a candidate
// BSR and RP and IGMP goes from one vendor to the other, both ways (appendix
// A 3.36, spec 14.34.4; made-up values). Nothing is left for a person to
// write: the packs write the groups of an RP in their own way (an access
// list of one "permit" or a prefix), and what the new vendor does not have
// in the same form is left out and told.
func TestCrossVendorMulticast2(t *testing.T) {
	crossSites(t, "mcast2", []site{
		{
			old: "rt-m51.txt", oldHost: "rt-m51", newHost: "ix-m51", pack: "nec_ix",
			ifs: map[string]string{"GigabitEthernet0/0": "GigaEthernet0.0", "GigabitEthernet0/1": "GigaEthernet1.0", "Loopback0": "Loopback0.0"},
			first: 8,
			notes: []string{
				"「受け持つグループ（ACL）」50 を、NEC IX の書き方の範囲（233.252.0.0/25）にして書きます",
				"「名乗り出て受け持つグループ（ACL）」51 を、NEC IX の書き方の範囲（233.252.0.128/25）にして書きます",
				"ACL 50: マルチキャストのグループを言うだけの標準 ACL なので",
				"ACL 51: マルチキャストのグループを言うだけの標準 ACL なので",
				"GigaEthernet1.0: NEC IX の IGMP は版 2 までなので",
				"GigaEthernet0.0: NEC IX は PIM の代表ルータ（DR）の優先度を持たず",
				"「送信元の木へ移る速さ（kbps）」infinity を外して書きます",
				"「集合点への登録の送信元 IF」Loopback0.0 を外して書きます",
			},
		},
		{
			old: "ix-m51.txt", oldHost: "ix-m51", newHost: "rt-m51", pack: "cisco_ios",
			ifs: map[string]string{"GigaEthernet0.0": "GigabitEthernet0/0", "GigaEthernet1.0": "GigabitEthernet0/1", "Loopback0.0": "Loopback0"},
			first: 3,
			notes: []string{
				"「受け持つグループ（範囲）」233.252.0.0/25 を、Cisco の書き方の標準 ACL MC-RP-192-0-2-52（permit 1 行）にして書きます",
				"「名乗り出て受け持つグループ（範囲）」233.252.0.128/25 を、Cisco の書き方の標準 ACL MC-RP-CANDIDATE（permit 1 行）にして書きます",
				"GigabitEthernet0/1: 「新しい版の IGMP の端末にすぐ版を知らせる」（NEC IX の notify）は Cisco にないので",
			},
		},
	})
}
