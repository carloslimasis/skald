package cli

import (
	"time"

	"github.com/carloslimasis/skald/internal/model"
)

// jsonLink is the serialized form of a model.Link.
type jsonLink struct {
	Label string `json:"label,omitempty"`
	URL   string `json:"url"`
}

// jsonCategory is the serialized form of a model.CategoryInfo.
type jsonCategory struct {
	Slug     string   `json:"slug"`
	Label    string   `json:"label"`
	Position int      `json:"position"`
	Aliases  []string `json:"aliases,omitempty"`
}

// jsonBackup is the full backup document (format version 2). Older backups
// were a bare array of entries; import accepts both shapes.
type jsonBackup struct {
	Version    int            `json:"version"`
	Categories []jsonCategory `json:"categories,omitempty"`
	Entries    []jsonEntry    `json:"entries"`
}

func toJSONCategory(ci model.CategoryInfo) jsonCategory {
	return jsonCategory{
		Slug:     string(ci.Slug),
		Label:    ci.Label,
		Position: ci.Position,
		Aliases:  ci.Aliases,
	}
}

func (jc jsonCategory) toCategoryInfo() model.CategoryInfo {
	return model.CategoryInfo{
		Slug:     model.Category(jc.Slug),
		Label:    jc.Label,
		Position: jc.Position,
		Aliases:  jc.Aliases,
	}
}

// jsonEntry is the stable on-disk / interchange representation of an entry,
// shared by the backup (export) and import commands.
type jsonEntry struct {
	ID          int64      `json:"id,omitempty"`
	Title       string     `json:"title"`
	Description string     `json:"description,omitempty"`
	OccurredAt  string     `json:"occurred_at"`
	Category    string     `json:"category"`
	Impact      string     `json:"impact,omitempty"`
	Project     string     `json:"project,omitempty"`
	Tags        []string   `json:"tags,omitempty"`
	Links       []jsonLink `json:"links,omitempty"`
}

// toJSONEntry converts a domain entry into its serializable form.
func toJSONEntry(e model.Entry) jsonEntry {
	links := make([]jsonLink, 0, len(e.Links))
	for _, l := range e.Links {
		links = append(links, jsonLink{Label: l.Label, URL: l.URL})
	}
	je := jsonEntry{
		ID:          e.ID,
		Title:       e.Title,
		Description: e.Description,
		OccurredAt:  e.OccurredAt.Format(dateLayout),
		Category:    string(e.Category),
		Impact:      e.Impact,
		Project:     e.Project,
		Tags:        e.TagNames(),
		Links:       links,
	}
	if len(je.Tags) == 0 {
		je.Tags = nil
	}
	if len(je.Links) == 0 {
		je.Links = nil
	}
	return je
}

// toEntry converts a serialized entry back into a domain entry, resolving the
// date and category. It does not set ID/timestamps — those belong to the store.
func (je jsonEntry) toEntry() (model.Entry, error) {
	e := model.Entry{
		Title:       je.Title,
		Description: je.Description,
		Impact:      je.Impact,
		Project:     je.Project,
		Tags:        tagsFromNames(je.Tags),
	}

	if je.OccurredAt != "" {
		t, err := parseDate(je.OccurredAt)
		if err != nil {
			return model.Entry{}, err
		}
		e.OccurredAt = t
	} else {
		e.OccurredAt = time.Now()
	}

	cat, err := model.ParseCategory(je.Category)
	if err != nil {
		return model.Entry{}, err
	}
	e.Category = cat

	for _, l := range je.Links {
		e.Links = append(e.Links, model.Link{Label: l.Label, URL: l.URL})
	}
	return e, nil
}
