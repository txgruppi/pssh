package main

import "testing"

func TestHostsFromJSON(t *testing.T) {
	hosts, err := loadHostsFromFile("tests/assets/hosts.json")
	if err != nil {
		t.Fatalf("error loading hosts from JSON: %v", err)
	}
	if len(hosts) != 1 {
		t.Fatalf("expected 1 host, got %d", len(hosts))
	}
	compareHosts(
		t,
		hosts[0],
		Host{
			Name:         "host1",
			Addr:         "127.0.0.1",
			User:         "jsonuser",
			SudoPassword: "jsonpass",
			Tags:         []string{"json"},
		},
	)
}

func TestHostsFromJSON5(t *testing.T) {
	hosts, err := loadHostsFromFile("tests/assets/hosts.json5")
	if err != nil {
		t.Fatalf("error loading hosts from JSON5: %v", err)
	}
	if len(hosts) != 1 {
		t.Fatalf("expected 1 host, got %d", len(hosts))
	}
	compareHosts(t, hosts[0], Host{
		Name:         "host2",
		Addr:         "127.0.0.1",
		User:         "json5user",
		SudoPassword: "json5pass",
		Tags:         []string{"json5"},
	})
}

func TestHostsFromJSONL(t *testing.T) {
	hosts, err := loadHostsFromFile("tests/assets/hosts.jsonl")
	if err != nil {
		t.Fatalf("error loading hosts from JSONL: %v", err)
	}
	if len(hosts) != 2 {
		t.Fatalf("expected 2 hosts, got %d", len(hosts))
	}
	compareHosts(t, hosts[0], Host{
		Name:         "host3",
		Addr:         "127.0.0.1",
		User:         "jsonluser",
		SudoPassword: "jsonlpass",
		Tags:         []string{"jsonl"},
	})
	compareHosts(t, hosts[1], Host{
		Name:         "host4",
		Addr:         "127.0.0.1",
		User:         "jsonluser2",
		SudoPassword: "jsonlpass2",
		Tags:         []string{"jsonl2"},
	})
}

func TestHostsFromYAML(t *testing.T) {
	hosts, err := loadHostsFromFile("tests/assets/hosts.yaml")
	if err != nil {
		t.Fatalf("error loading hosts from YAML: %v", err)
	}
	if len(hosts) != 1 {
		t.Fatalf("expected 1 host, got %d", len(hosts))
	}
	compareHosts(t, hosts[0], Host{
		Name:         "host5",
		Addr:         "127.0.0.1",
		User:         "yamluser",
		SudoPassword: "yamlpass",
		Tags:         []string{"yaml"},
	})
}

func TestHostsFromYML(t *testing.T) {
	hosts, err := loadHostsFromFile("tests/assets/hosts.yml")
	if err != nil {
		t.Fatalf("error loading hosts from YML: %v", err)
	}
	if len(hosts) != 1 {
		t.Fatalf("expected 1 host, got %d", len(hosts))
	}
	compareHosts(t, hosts[0], Host{
		Name:         "host6",
		Addr:         "127.0.0.1",
		User:         "ymluser",
		SudoPassword: "ymlpass",
		Tags:         []string{"yml"},
	})
}

func TestHostsFromTOML(t *testing.T) {
	hosts, err := loadHostsFromFile("tests/assets/hosts.toml")
	if err != nil {
		t.Fatalf("error loading hosts from TOML: %v", err)
	}
	if len(hosts) != 1 {
		t.Fatalf("expected 1 host, got %d", len(hosts))
	}
	compareHosts(t, hosts[0], Host{
		Name:         "host7",
		Addr:         "127.0.0.1",
		User:         "tomluser",
		SudoPassword: "tomlpass",
		Tags:         []string{"toml"},
	})
}

func TestHostsFromCSV(t *testing.T) {
	hosts, err := loadHostsFromFile("tests/assets/hosts.csv")
	if err != nil {
		t.Fatalf("error loading hosts from CSV: %v", err)
	}
	if len(hosts) != 1 {
		t.Fatalf("expected 1 host, got %d", len(hosts))
	}
	compareHosts(t, hosts[0], Host{
		Name:         "host8",
		Addr:         "127.0.0.1",
		User:         "csvuser",
		SudoPassword: "csvpass",
		Tags:         []string{"c", "s", "v"},
	})
}

func compareHosts(t *testing.T, actual Host, expected Host) {
	t.Helper()
	if expected.Name != actual.Name {
		t.Fatalf("expected name %s, got %s", expected.Name, actual.Name)
	}
	if expected.Addr != actual.Addr {
		t.Fatalf("expected addr %s, got %s", expected.Addr, actual.Addr)
	}
	if expected.User != actual.User {
		t.Fatalf("expected user %s, got %s", expected.User, actual.User)
	}
	if expected.SudoPassword != actual.SudoPassword {
		t.Fatalf("expected sudo password %s, got %s", expected.SudoPassword, actual.SudoPassword)
	}
	if len(expected.Tags) != len(actual.Tags) {
		t.Fatalf("expected %d tags, got %d", len(expected.Tags), len(actual.Tags))
	}
	for i, tag := range expected.Tags {
		if tag != actual.Tags[i] {
			t.Fatalf("expected tag %s, got %s", tag, actual.Tags[i])
		}
	}
}
