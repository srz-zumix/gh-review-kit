package attestation

import (
	"fmt"

	"github.com/srz-zumix/gh-review-kit/internal/output"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

// Render writes tags using r, one "key=value" line per tag, or as exported
// data (e.g. JSON) when r has an exporter configured via --format/--jq.
func Render(r *render.Renderer, tags []Tag) error {
	if r.HasExporter() {
		return r.RenderExportedData(tags)
	}
	return output.Text(r, func(line func(string)) {
		writeTags(line, tags)
	})
}

func RenderEmbedResult(r *render.Renderer, result *EmbedResult) error {
	if r.HasExporter() {
		return r.RenderExportedData(result.Tags)
	}
	return output.Text(r, func(line func(string)) {
		line(fmt.Sprintf("Wrote %s", result.Output))
		writeTags(line, result.Tags)
	})
}

func writeTags(line func(string), tags []Tag) {
	for _, tag := range tags {
		line(fmt.Sprintf("%s=%s", tag.Key, tag.Value))
	}
}

// RenderPRAssets renders assets found while scanning a pull request
// (attestation view --pr) as one "key=value" block per file, separated by
// blank lines, or as exported data (e.g. JSON) when r has an exporter
// configured. Assets with no embedded attestation or a read error are noted
// instead of listing tags.
func RenderPRAssets(r *render.Renderer, assets []*PRAsset) error {
	if r.HasExporter() {
		return r.RenderExportedData(assets)
	}
	return output.Text(r, func(line func(string)) {
		for i, asset := range assets {
			if i > 0 {
				line("")
			}
			line(fmt.Sprintf("%s (%s)", asset.Filename, asset.locationLabel()))
			if asset.LocationURL != "" {
				line(fmt.Sprintf("location_url=%s", asset.LocationURL))
			}
			switch {
			case asset.Error != "":
				line(fmt.Sprintf("error=%s", asset.Error))
			case !asset.Attested:
				line("no attestation found")
			default:
				writeTags(line, asset.Tags)
			}
		}
	})
}

// RenderAssetUpdates renders the outcome of re-embedding and re-uploading a
// pull request or issue's attachments (attestation set --pr/--issue) as one
// block per asset, separated by blank lines, or as exported data (e.g. JSON)
// when r has an exporter configured.
func RenderAssetUpdates(r *render.Renderer, updates []*AssetUpdate) error {
	if r.HasExporter() {
		return r.RenderExportedData(updates)
	}
	return output.Text(r, func(line func(string)) {
		for i, update := range updates {
			if i > 0 {
				line("")
			}
			line(fmt.Sprintf("%s (%s)", update.Filename, update.locationLabel()))
			switch {
			case update.Error != "":
				line(fmt.Sprintf("error=%s", update.Error))
			case update.Skipped != "":
				line(fmt.Sprintf("skipped=%s", update.Skipped))
			default:
				line(fmt.Sprintf("old_url=%s", update.OldURL))
				line(fmt.Sprintf("new_url=%s", update.NewURL))
				if update.Output != "" {
					line(fmt.Sprintf("output=%s", update.Output))
				}
				writeTags(line, update.Tags)
			}
		}
	})
}

// assetLocationLabel formats an asset location as "body",
// "issue_comment#<id>", or "review_comment#<id>" for text display.
func assetLocationLabel(location AssetLocation, locationID int64) string {
	if locationID == 0 {
		return string(location)
	}
	return fmt.Sprintf("%s#%d", location, locationID)
}

// locationLabel formats the asset's location as "body",
// "issue_comment#<id>", or "review_comment#<id>" for text display.
func (a *PRAsset) locationLabel() string {
	return assetLocationLabel(a.Location, a.LocationID)
}

// locationLabel formats the update's location the same way PRAsset does.
func (a *AssetUpdate) locationLabel() string {
	return assetLocationLabel(a.Location, a.LocationID)
}
