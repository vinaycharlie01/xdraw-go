package web

import "html/template"

var librariesPage = template.Must(template.New("libraries").Parse(`<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>Xdraw libraries</title>
    <style>
      body { margin: 0 auto; max-width: 64rem; padding: 2rem 1rem; font: 1rem/1.5 system-ui, sans-serif; color: #1b1b1f; background: #fff; }
      a { color: #6965db; }
      ul { display: grid; gap: 1.5rem; padding: 0; list-style: none; grid-template-columns: repeat(auto-fill, minmax(min(100%, 19rem), 1fr)); }
      li { display: flex; flex-direction: column; gap: 0.5rem; padding: 1rem; border: 1px solid #ced4da; border-radius: 0.5rem; overflow-wrap: anywhere; }
      h2, p { margin: 0; }
      h2 { font-size: 1.125rem; }
      img { width: 100%; height: 12rem; object-fit: contain; background: #fff; border-radius: 0.25rem; }
      .by { font-size: 0.875rem; }
      .text { flex: 1; white-space: pre-line; }
      .waiting { padding: 0.25rem 0.5rem; border-radius: 0.25rem; color: #5c4000; background: #ffec99; }
      .add { padding: 0.5rem; border-radius: 0.5rem; text-align: center; text-decoration: none; color: #fff; background: #6965db; }
      .dark { color: #e3e3e8; background: #121212; }
      .dark a:not(.add) { color: #a8a5ff; }
      .dark li { border-color: #3d3d3d; }
    </style>
  </head>
  <body{{if .Dark}} class="dark"{{end}}>
    <h1>Xdraw libraries</h1>
    <p>
      {{- if .Single}}<a href="/libraries">All libraries</a>
      {{- else}}Shapes that others made for their drawings. To add yours, publish it from the library menu of <a href="{{.App}}">Xdraw</a>.
      {{- end}}</p>
    {{- if .Libraries}}
    <ul>
      {{- range .Libraries}}
      <li>
        <img src="/libraries/{{.ID}}/preview" alt="" loading="lazy" />
        {{- if not .Approved}}
        <p class="waiting">Waiting for approval</p>
        {{- end}}
        <h2><a href="/libraries/{{.ID}}">{{.Name}}</a></h2>
        <p class="by">
          by {{if .Website}}<a href="{{.Website}}" rel="nofollow noopener noreferrer" target="_blank">{{.Author}}</a>{{else}}{{.Author}}{{end}}
          {{- if .GitHub}} · <a href="https://github.com/{{.GitHub}}" rel="nofollow noopener noreferrer" target="_blank">GitHub</a>{{end}}
          {{- if .Twitter}} · <a href="https://x.com/{{.Twitter}}" rel="nofollow noopener noreferrer" target="_blank">X</a>{{end}}
          · {{.Items}} {{if eq .Items 1}}item{{else}}items{{end}} · <time>{{.Submitted.Format "2006-01-02"}}</time>
        </p>
        <p class="text">{{.Description}}</p>
        <a class="add" href="{{.Add}}"{{if $.Target}} target="{{$.Target}}"{{end}}>Add to Xdraw</a>
      </li>
      {{- end}}
    </ul>
    {{- else}}
    <p>There are none yet.</p>
    {{- end}}
  </body>
</html>
`))
