package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/key"

	"github.com/carloslimasis/skald/internal/model"
)

// categoryFilterBinding builds the 1..n hotkey binding for however many
// categories are active (capped at 9 by model.MaxCategories).
func categoryFilterBinding() key.Binding {
	n := len(model.AllCategories())
	if n > model.MaxCategories {
		n = model.MaxCategories
	}
	if n < 1 {
		n = 1
	}
	keys := make([]string, n)
	for i := range keys {
		keys[i] = fmt.Sprintf("%d", i+1)
	}
	help := "1"
	if n > 1 {
		help = fmt.Sprintf("1-%d", n)
	}
	return key.NewBinding(
		key.WithKeys(keys...),
		key.WithHelp(help, "filtrar categoria"),
	)
}

// keyMap is the app-level keybinding set. The bubbles/list component owns its
// own navigation and filtering keys; these are the actions layered on top.
type keyMap struct {
	Open        key.Binding
	Add         key.Binding
	Edit        key.Binding
	Delete      key.Binding
	Dashboard   key.Binding
	Export      key.Binding
	FilterCat   key.Binding
	FilterClear key.Binding
	Sort        key.Binding
	Save        key.Binding
	Back        key.Binding
	Refresh     key.Binding
	Help        key.Binding
	Quit        key.Binding

	// Confirmation prompt.
	Confirm key.Binding
	Cancel  key.Binding
}

func defaultKeyMap() keyMap {
	return keyMap{
		Open: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "abrir"),
		),
		Add: key.NewBinding(
			key.WithKeys("a"),
			key.WithHelp("a", "adicionar"),
		),
		Edit: key.NewBinding(
			key.WithKeys("e"),
			key.WithHelp("e", "editar"),
		),
		Delete: key.NewBinding(
			key.WithKeys("d"),
			key.WithHelp("d", "excluir"),
		),
		Dashboard: key.NewBinding(
			key.WithKeys("s"),
			key.WithHelp("s", "painel"),
		),
		Export: key.NewBinding(
			key.WithKeys("x"),
			key.WithHelp("x", "exportar"),
		),
		FilterCat: categoryFilterBinding(),
		FilterClear: key.NewBinding(
			key.WithKeys("0"),
			key.WithHelp("0", "limpar filtro"),
		),
		Sort: key.NewBinding(
			key.WithKeys("o"),
			key.WithHelp("o", "ordenar"),
		),
		Save: key.NewBinding(
			key.WithKeys("s"),
			key.WithHelp("s", "salvar .md"),
		),
		Back: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "voltar"),
		),
		Refresh: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "recarregar"),
		),
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "ajuda"),
		),
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q", "sair"),
		),
		Confirm: key.NewBinding(
			key.WithKeys("y", "enter"),
			key.WithHelp("y", "confirmar"),
		),
		Cancel: key.NewBinding(
			key.WithKeys("n", "esc"),
			key.WithHelp("n", "cancelar"),
		),
	}
}

// listShortHelp is the compact help shown on the list view.
func (k keyMap) listShortHelp() []key.Binding {
	return []key.Binding{k.Open, k.Add, k.Edit, k.Delete, k.FilterCat, k.Sort, k.Dashboard, k.Export, k.Help, k.Quit}
}

// listFullHelp is the expanded help shown on the list view.
func (k keyMap) listFullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Open, k.Add, k.Edit, k.Delete},
		{k.FilterCat, k.FilterClear, k.Sort, k.Dashboard, k.Export, k.Refresh},
		{k.Help, k.Quit},
	}
}

// detailHelp is the help for read-only overlay views (detail, dashboard).
func (k keyMap) detailHelp() []key.Binding {
	return []key.Binding{k.Back, k.Quit}
}

// exportHelp is the help for the export-preview view, which can also save.
func (k keyMap) exportHelp() []key.Binding {
	return []key.Binding{k.Save, k.Back, k.Quit}
}
