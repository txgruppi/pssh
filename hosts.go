package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/goccy/go-yaml"
	"github.com/jszwec/csvutil"
	"github.com/pelletier/go-toml/v2"
	"github.com/titanous/json5"
)

type TagList []string

func (t *TagList) UnmarshalCSV(text []byte) error {
	if len(text) == 0 {
		*t = nil
		return nil
	}
	*t = strings.Split(string(text), ",")
	return nil
}

type Host struct {
	Name         string  `json:"name"`
	Addr         string  `json:"addr"`
	User         string  `json:"user"`
	SudoPassword string  `json:"sudo_password" toml:"sudo_password"`
	Tags         TagList `json:"tags"`
}

type Hosts []Host

func (t Hosts) FilterByTag(tag string) Hosts {
	res := make(Hosts, 0, len(t))
	for _, h := range t {
		if slices.Contains(h.Tags, tag) {
			res = append(res, h)
		}
	}
	return res
}

func (t Hosts) FilterByTags(tags []string) Hosts {
	res := t
	for _, tag := range tags {
		res = res.FilterByTag(tag)
	}
	return res
}

func loadHostsFromFile(filepath string) (Hosts, error) {
	var hosts Hosts
	file, err := os.Open(filepath)
	if err != nil {
		return hosts, fmt.Errorf("error opening hosts file %s: %w", filepath, err)
	}
	defer file.Close()

	ext := strings.ToLower(path.Ext(filepath))
	switch ext {
	case ".json":
		{
			decoder := json.NewDecoder(file)
			if err := decoder.Decode(&hosts); err != nil {
				return hosts, fmt.Errorf("error decoding hosts file %s: %w", filepath, err)
			}
		}

	case ".json5":
		{
			decoder := json5.NewDecoder(file)
			if err := decoder.Decode(&hosts); err != nil {
				return hosts, fmt.Errorf("error decoding hosts file %s: %w", filepath, err)
			}
		}

	case ".jsonl":
		{
			var host Host
			decoder := json.NewDecoder(file)
			for decoder.More() {
				if err := decoder.Decode(&host); err != nil {
					return hosts, fmt.Errorf("error decoding hosts file %s: %w", filepath, err)
				}
				hosts = append(hosts, Host{
					Name:         host.Name,
					Addr:         host.Addr,
					User:         host.User,
					SudoPassword: host.SudoPassword,
					Tags:         slices.Clone(host.Tags),
				})
			}
			return hosts, nil
		}

	case ".yaml", ".yml":
		{
			decoder := yaml.NewDecoder(file)
			if err := decoder.Decode(&hosts); err != nil {
				return hosts, fmt.Errorf("error decoding hosts file %s: %w", filepath, err)
			}
		}

	case ".toml":
		{
			var doc struct{ Hosts Hosts }
			decoder := toml.NewDecoder(file)
			if err := decoder.Decode(&doc); err != nil {
				return hosts, fmt.Errorf("error decoding hosts file %s: %w", filepath, err)
			}
			hosts = doc.Hosts
		}

	case ".csv":
		{
			decoder, err := csvutil.NewDecoder(csv.NewReader(file), "name", "addr", "user", "sudo_password", "tags")
			if err != nil {
				return hosts, fmt.Errorf("error creating CSV decoder: %w", err)
			}
			decoder.Tag = "json"
			if err := decoder.Decode(&hosts); err != nil {
				return hosts, fmt.Errorf("error decoding hosts file %s: %w", filepath, err)
			}
			if len(hosts) > 0 && isHostWithCSVHeaderNames(&hosts[0]) {
				hosts = slices.Delete(hosts, 0, 1)
			}
			return hosts, nil
		}

	default:
		return hosts, fmt.Errorf("unsupported file extension %s", ext)
	}

	return hosts, nil
}

func isHostWithCSVHeaderNames(host *Host) bool {
	return host.Name == "name" && host.Addr == "addr" && host.User == "user" && host.SudoPassword == "sudo_password" // this is enough, no need to check tags
}
