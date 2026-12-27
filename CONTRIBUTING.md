# Contributing to PDM

Thank you for helping. Issues and pull requests are welcome in English or Turkish.

## Reporting a problem

Open an [issue](https://github.com/mehmetonurlu/personal-download-manager/issues/new/choose) and mention
your PDM version (Preferences → About), what kind of link it was and the text of the error. Security
problems go the way described in [SECURITY.md](SECURITY.md), not into a public issue.

## Changing the code

1. Install [Go](https://go.dev/dl/) 1.24 or newer. Nothing else is needed; all dependencies are in `third_party/`.
2. Read [DEVELOPMENT.md](DEVELOPMENT.md): the folder layout, how the engine works, common changes.
3. For anything bigger than a fix, open an issue first, so that nobody works for nothing.
4. The interface can be developed in a browser on any system:

   ```
   go run ./cmd/devserver
   ```

5. Before you send a pull request:

   ```
   gofmt -l cmd internal
   ```

   ```
   go test ./internal/...
   ```

What helps a pull request get merged:

- One topic per pull request.
- A test for a fixed bug or a new behaviour in `internal/` (see the `*_test.go` files there).
- No new dependency unless there is no reasonable way around it.
- Texts are written in English and translated in `ui/i18n.js` (interface), `internal/core/i18n.go`
  (tray, notifications, installer) and `extension/_locales/` (extension).
- PDM never uploads anything and collects no data. Changes must keep it that way.

## Translations

A new language needs entries in the three places above. If you only want to correct a translation,
an issue with the wrong and the right text is enough.

## License

PDM is licensed under [GPL-3.0](LICENSE) with the additional terms in [NOTICE.md](NOTICE.md). By sending a
contribution you agree that it is published under the same terms.
