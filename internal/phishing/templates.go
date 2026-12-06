// Package phishing provides phishing kit functionality for the WUZENGO C2 server.
package phishing

import (
	"embed"
	"html/template"
	"io/fs"
)

//go:embed templates/*.tmpl
var templateFS embed.FS

// TemplateNames returns the list of available phishing template names.
func TemplateNames() ([]string, error) {
	entries, err := fs.ReadDir(templateFS, "templates")
	if err != nil {
		return nil, err
	}

	var names []string
	for _, entry := range entries {
		if !entry.IsDir() {
			name := entry.Name()
			// Remove .tmpl extension
			if len(name) > 5 && name[len(name)-5:] == ".tmpl" {
				names = append(names, name[:len(name)-5])
			}
		}
	}
	return names, nil
}

// GetTemplate returns a parsed template for the given target name.
// The target should be the template name without .tmpl extension.
func GetTemplate(target string) (*template.Template, error) {
	return template.ParseFS(templateFS, "templates/"+target+".tmpl")
}

// MustGetTemplate returns a parsed template or panics if not found.
func MustGetTemplate(target string) *template.Template {
	tmpl, err := GetTemplate(target)
	if err != nil {
		panic("phishing template not found: " + target + " - " + err.Error())
	}
	return tmpl
}

// ListTemplates returns a map of template names to their parsed templates.
func ListTemplates() (map[string]*template.Template, error) {
	names, err := TemplateNames()
	if err != nil {
		return nil, err
	}

	result := make(map[string]*template.Template)
	for _, name := range names {
		tmpl, err := GetTemplate(name)
		if err != nil {
			return nil, err
		}
		result[name] = tmpl
	}
	return result, nil
}
