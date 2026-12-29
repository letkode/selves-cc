package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"root.invalid_option_v":         "invalid option: %v",
		"root.run_s_help":               "run %s --help",
		"root.s_takes_no_arguments_got": "%s takes no arguments (got %q)",
		"root.shows_the_help":           "shows the help",
		"root.shows_the_help_of_a":      "Shows the help of a command",
		"root.short":                    "Folder-aware Claude Code profiles",
		"root.unknown_command_q":        "unknown command or profile %q",
		"root.options_placeholder":      "[options]",
		"root.help_command":             "help [command]",
		"version.short":                 "Shows the version",
		"root.usage_if_runnable_useline_end": `Usage:{{if .Runnable}}
  {{useLine .}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [command]{{end}}{{if gt (len .Aliases) 0}}

Aliases:
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

Examples:
{{.Example}}{{end}}{{if .HasAvailableSubCommands}}

Commands:{{range .Commands}}{{if .IsAvailableCommand}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

Options:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

Global options:
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableSubCommands}}

Use "{{.CommandPath}} [command] --help" for more information about a command.{{end}}
`,
	})
	register(i18n.Es, map[string]string{
		"root.invalid_option_v":         "opción inválida: %v",
		"root.run_s_help":               "ejecuta %s --help",
		"root.s_takes_no_arguments_got": "%s no recibe argumentos (recibió %q)",
		"root.shows_the_help":           "muestra la ayuda",
		"root.shows_the_help_of_a":      "Muestra la ayuda de un comando",
		"root.short":                    "Perfiles de Claude Code según la carpeta",
		"root.unknown_command_q":        "comando o perfil desconocido %q",
		"root.options_placeholder":      "[opciones]",
		"root.help_command":             "help [comando]",
		"version.short":                 "Muestra la versión",
		"root.usage_if_runnable_useline_end": `Uso:{{if .Runnable}}
  {{useLine .}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [comando]{{end}}{{if gt (len .Aliases) 0}}

Alias:
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

Ejemplos:
{{.Example}}{{end}}{{if .HasAvailableSubCommands}}

Comandos:{{range .Commands}}{{if .IsAvailableCommand}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

Opciones:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

Opciones globales:
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableSubCommands}}

Usa "{{.CommandPath}} [comando] --help" para más información sobre un comando.{{end}}
`,
	})
}
