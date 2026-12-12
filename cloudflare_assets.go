package rodlog

import (
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/rodkisten/rodlog/ui"
)

type cloudflareAssetGroup struct {
	first   cloudflarePrettyConsole
	host    string
	count   int
	bytes   uint64
	formats map[string]int
}

type cloudflareAsset struct {
	host   string
	format string
	bytes  uint64
}

// parseCloudflareAsset accepts only losslessly aggregatable successes.
func parseCloudflareAsset(
	entry cloudflarePrettyConsole,
) (cloudflareAsset, bool) {
	if entry.Event != "preview.image" {
		return cloudflareAsset{}, false
	}

	properties, ok := parseCloudflareProperties(entry.Payload)

	if !ok || classifyCloudflareConsole(
		entry.Level, properties,
	) != cloudflareOutcomeSuccess {
		return cloudflareAsset{}, false
	}

	var asset cloudflareAsset
	seen := make(map[string]bool)

	for _, property := range properties {
		if seen[property.Key] {
			return asset, false
		}
		seen[property.Key] = true

		switch property.Key {
		case "reason":
			if property.Value != "success" {
				return asset, false
			}
		case "host":
			asset.host = property.Value
		case "type":
			if !strings.HasPrefix(property.Value, "image/") {
				return asset, false
			}
			asset.format = strings.ToUpper(
				strings.TrimPrefix(property.Value, "image/"),
			)
		case "bytes":
			value, err := strconv.ParseUint(
				property.Value, 10, 64,
			)
			if err != nil {
				return asset, false
			}
			asset.bytes = value
		default:
			// Unknown metadata must never disappear.
			return asset, false
		}
	}

	return asset, asset.host != "" &&
		asset.format != "" &&
		seen["bytes"] &&
		seen["reason"]
}

func (sp *streamProcessor) flushCloudflareAssets() error {
	group := sp.cloudflareAssets
	sp.cloudflareAssets = cloudflareAssetGroup{}

	if group.count == 0 {
		return nil
	}

	if group.count == 1 {
		return sp.emitPrism(wrapViewport(
			renderCloudflarePrettyConsole(group.first, sp.opts),
			sp.opts.ViewportWidth,
		))
	}

	var formats []string

	for format := range group.formats {
		formats = append(formats, format)
	}

	sort.Slice(formats, func(i, j int) bool {
		a, b := formats[i], formats[j]
		if group.formats[a] == group.formats[b] {
			return a < b
		}
		return group.formats[a] > group.formats[b]
	})

	var parts []string

	for _, format := range formats {
		parts = append(parts,
			strconv.Itoa(group.formats[format])+" "+format,
		)
	}

	symbol, times, separator := "✓", "×", " · "

	if sp.opts.ASCIISymbols {
		symbol, times, separator = "+", "x", " | "
	}

	out := "  " +
		prismLogText(sp.opts, symbol, ui.Success) + " " +
		prismLogText(sp.opts, group.first.Event, ui.Info) + " " +
		prismLogText(sp.opts,
			times+strconv.Itoa(group.count), ui.Muted) + "\n" +
		"    " + prismLogText(sp.opts,
		strings.Join(parts, separator), ui.Info) + "\n" +
		"    " + prismLogText(sp.opts, group.host, ui.Info) +
		separator + prismLogText(sp.opts,
		cloudflareHumanBytes(
			strconv.FormatUint(group.bytes, 10),
		), ui.Muted) + "\n"

	return sp.emitPrism(wrapViewport(
		out, sp.opts.ViewportWidth,
	))
}

func (sp *streamProcessor) bufferCloudflareAsset(
	entry cloudflarePrettyConsole,
) (bool, error) {
	asset, ok := parseCloudflareAsset(entry)

	if !ok {
		return false, sp.flushCloudflareAssets()
	}

	group := &sp.cloudflareAssets

	if group.count > 0 &&
		(group.host != asset.host ||
			group.count >= 1000 ||
			group.bytes > math.MaxUint64-asset.bytes) {
		if err := sp.flushCloudflareAssets(); err != nil {
			return true, err
		}
	}

	if group.count == 0 {
		group.first = entry
		group.host = asset.host
		group.formats = make(map[string]int)
	}

	group.count++
	group.bytes += asset.bytes
	group.formats[asset.format]++

	return true, nil
}
