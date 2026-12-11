package generator

import "strings"

const sourceModule = "github.com/de2z/go-starter"

func rewriteImports(content, tmpl, module string) string {
	content = strings.ReplaceAll(content, "\""+sourceModule+"/templates/"+tmpl+"/", "\""+module+"/")
	content = strings.ReplaceAll(content, "\""+sourceModule+"/", "\""+module+"/")
	return content
}

func rewriteGoMod(content, module string) string {
	return strings.Replace(content, "module "+sourceModule+"\n", "module "+module+"\n", 1)
}
