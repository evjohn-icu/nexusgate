package api

import (
	"strings"
	"testing"
)

func TestServedPagesCarryBranding(t *testing.T) {
	pages := []string{libraryIndexHTML, progressHTML, providersHTML, settingsHTML, workersPageHTML, tagsHTML, repurposeWorkspaceHTML, libraryRootsHTML, setupHTML, workerSetupPageHTML}
	for _, page := range pages {
		served := shelledPage(page, localeZhCN)
		if !strings.Contains(served, `<span class="brand">NexusGate</span>`) {
			t.Errorf("served page missing NexusGate brand")
		}
		if !strings.Contains(served, `data-app-shell`) {
			t.Errorf("served page missing shell header")
		}
	}
}
