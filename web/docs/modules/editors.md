# `editors` (`github.com/krewire/ui/web/editors`)

Editor support for `.kiw` files: a TextMate grammar (`scopeName:
"text.html.kiw"`) packaged as a VS Code extension in `web/editors/vscode`, and
a Go test package that keeps the grammar loadable and its sample valid. The
package has no non-test Go code; its test imports `pkg.krewire.com/go/kiw`.

## Files (`web/editors/vscode`)

| File | Content |
|---|---|
| `package.json` | Extension `kiw` ("Krewire .kiw"), publisher `krewire`, version `0.1.0`, VS Code `^1.80.0`; registers the `kiw` language for `.kiw` files and the grammar, with embedded YAML, CSS, JavaScript, TypeScript, Markdown and Go template scopes |
| `syntaxes/kiw.tmLanguage.json` | Repository rules `frontmatter`, `blocks`, `interpolation`, `template-action`, `component-tag`, `html-tag`, `attributes`, `expression`, `style`, `script`, `markdown`, `comment` |
| `language-configuration.json` | Brackets, auto-closing pairs, and folding markers for HTML elements (which covers `<if>`/`<for>` blocks) and comments; it still also lists the legacy `{#if}`/`{#each}` markers |
| `samples/Sample.kiw` | A `.kiw` file exercising the grammar |

The grammar is plain TextMate JSON, so other editors that load TextMate
grammars can use `kiw.tmLanguage.json` directly.

## Install in VS Code

From a checkout of this repository:

```bash
ln -s "$PWD/web/editors/vscode" ~/.vscode/extensions/krewire.kiw-0.1.0
```

Or build a `.vsix` with the VS Code packaging tool:

```bash
cd web/editors/vscode
npx @vscode/vsce package
code --install-extension kiw-0.1.0.vsix
```

## Tests (`editors_test.go`)

- `TestGrammar`: parses the grammar, checks `scopeName`, compiles every
  `match`, `begin` and `end` pattern, requires the rules `frontmatter`,
  `blocks`, `interpolation`, `template-action`, `component-tag`, `style`,
  `script` and `markdown`, and validates `package.json` and
  `language-configuration.json`.
- `TestSampleLintsClean`: runs `kiw.Lint` and `kiw.ParseKiw` on
  `samples/Sample.kiw`.

```bash
cd web
go test ./editors/...
```
