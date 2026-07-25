# rigitup — Increment 1: `init` für das uv-Profil

Datum: 2026-07-25
Status: Entwurf zur Umsetzung

## 1. Ziel

`rigitup` ist ein Go-CLI, das ein bestehendes GitHub-Repository mit einer
getesteten CI/CD-Konfiguration ausstattet: Dateien schreiben **und** die
GitHub-Seite konfigurieren, in einem interaktiven Durchlauf.

Vorbild und Quelle der Meinung ist `leonweimann/github-actions-playground` und
dessen `docs/devops-template-guide.md`. Dieses Runbook beschreibt auf 1.149
Zeilen, was heute von Hand getan wird. rigitup automatisiert davon den Teil, der
automatisierbar ist, und weist präzise auf den Rest hin.

Primärer Nutzer ist der Autor. Teilbarkeit mit anderen ist ein späteres Ziel und
darf das Design beeinflussen, aber nicht bestimmen.

## 2. Abgrenzung

Drei Projektformen sind mittelfristig relevant:

| Profil  | Form                                                |
| ------- | --------------------------------------------------- |
| `uv`    | reines Python-Repository mit uv                     |
| `next`  | reines pnpm-Repository mit einer Next.js-Anwendung   |
| `turbo` | pnpm-Turborepo mit beliebig vielen uv- und Next-Apps |

Der Schnitt ist **vertikal**: ein Profil vollständig durch, statt Schicht für
Schicht über alle Profile. Nach Increment 1 richtet rigitup ein uv-Repository
tatsächlich fertig ein.

```text
Phase 0     uv-Referenz von Hand bauen              (kein Go)
Increment 1 rigitup init für uv, end-to-end         ← dieses Spec
Increment 2 Profil next
Increment 3 Profil turbo
```

### Phase 0 ist Voraussetzung

Ein Standalone-uv-Setup existiert nirgends. Der Playground enthält uv nur als
`apps/api` **innerhalb** des Turborepos: mit `package.json`-Wrapper, damit Turbo
die uv-Tasks orchestrieren kann, mit `pnpm release patch` als Release-Auslöser
und mit einer Pfadfilterung, die für ein Single-Package-Repository weitgehend
sinnlos ist.

Das uv-Profil ist deshalb keine Extraktion, sondern eine Neuableitung: ohne
Turbo-Cache, ohne Docker-Matrix, ohne pnpm-Release-Auslöser, mit
Versionssynchronisierung über `pyproject.toml` und `uv.lock` statt über mehrere
`package.json`.

Ein Template lässt sich nicht für etwas schreiben, das nie gebaut wurde. Phase 0
erzeugt diese Referenz von Hand und ist gleichzeitig der erste konkrete
Anwendungsfall.

### Nicht in Increment 1

Profile `next` und `turbo` · `rigitup update` und Drift-Erkennung über Dateien ·
`rigitup.lock.yaml` · Erzeugen von Branch und Bootstrap-PR (und damit jegliche
`git`-Nutzung) · Dokploy-Provisionierung · Erzeugen der GitHub App oder des
GPG-Schlüssels · `audit` als CI-Komponente, JSON-Ausgabe, Release-Binary ·
Windows, GitHub Enterprise Server.

## 3. Entscheidungen und ihre Begründung

### 3.1 Die CI-Logik lebt in Reusable Workflows

Ein zentrales, öffentliches Repository — Arbeitstitel
`leonweimann/rigitup-workflows` — enthält die eigentliche Logik als
`workflow_call`-Workflows, Composite Actions und Shell-Skripte. rigitup schreibt
ins Ziel-Repository nur dünne Aufrufer, auf einen vollen Commit-SHA gepinnt:

```yaml
jobs:
  ci:
    uses: leonweimann/rigitup-workflows/.github/workflows/uv-ci.yaml@a1b2c3d… # v1.4.0
    with:
      app: api
      port: 8000
    secrets: inherit
```

Begründung: Bei drei Profilen, die sich Metadaten-Workflow, Release-Logik,
Signierung und Dokploy-Deployment teilen, würde vollständiges Rendering dieselbe
Korrektur dreimal in Templates erzwingen, die man nicht ausführen und nicht
linten kann. Die Template-Fläche sinkt von rund 3.000 auf rund 200 Zeilen pro
Profil, und ein Upgrade wird zu einem SHA-Wechsel in vier Dateien statt zu einem
Neu-Rendern von 25 Dateien mit Konfliktbehandlung.

Preis: zwei Repositories beim Debuggen, das Ziel-Repository ist nicht mehr
selbsterklärend, und Phase 0 bekommt einen Nachlauf — das inline gebaute
uv-Setup muss nach Grünwerden ins Workflow-Repository umziehen.

**Eject-Option (später, nicht in Increment 1):** `init` erhält ein Flag, das
stattdessen alle Dateien vollständig ins Ziel-Repository schreibt. Damit das
später fast nichts kostet, gilt schon jetzt:

- rigitup bettet zur Build-Zeit eine Kopie der Workflow-Dateien ein (`embed`);
  daraus speisen sich beide Modi.
- Die eingebettete Kopie und der gepinnte SHA gehören zusammen und werden
  gemeinsam versioniert.
- Die Reusable Workflows werden so geschrieben, dass sie auch inline
  funktionieren, also ohne Konstrukte, die nur über `workflow_call` erreichbar
  sind.

**Bekannte Fallgrube:** Bei Reusable Workflows meldet GitHub den Check als
`<Aufrufer-Job> / <Job im Reusable Workflow>`, nicht als `CI OK`. Das
Branch-Ruleset verlangt aber exakt `CI OK`. Lösung: Der Aufrufer definiert einen
eigenen Abschluss-Job mit stabilem Namen, der die Ergebnisse des Reusable
Workflows zusammenfasst. Diese Konstruktion muss in Phase 0 verifiziert werden,
bevor rigitup Rulesets setzt, die auf den Namen zeigen.

### 3.2 Der Wizard schreibt nur Konfiguration

**`init` schreibt ausschließlich `rigitup.yaml`. Alles danach liest
ausschließlich `rigitup.yaml`.**

`init` fragt, schreibt die Datei, ruft dann `apply`. Wer keinen Wizard möchte,
schreibt die Datei selbst und ruft `apply` direkt.

Begründung: Die Interaktion bleibt eine dünne Schale über einem deterministischen
Kern. Ein interaktives Werkzeug, dessen Logik nur über ein TTY erreichbar ist,
lässt sich nicht sinnvoll testen.

### 3.3 Die Meinung liegt im Binary, nicht in der Konfiguration

`rigitup.yaml` enthält nur Projektspezifisches. Label-Namen, Ruleset-Regeln,
Actions-Permissions und Merge-Settings sind eingebaut.

Begründung: Läge die Meinung in der Konfigurationsdatei, wäre jedes Upgrade ein
Umschreiben einer Datei, die dem Nutzer gehört — mit Konflikten in dessen
eigenen Anpassungen. So bleibt die Datei bei rund 25 Zeilen, und ein Upgrade ist:
neue Version installieren, `rigitup plan`, Diff lesen, `apply`.

### 3.4 Zustandsmodell statt Prozedur

`plan`, `apply` und `audit` teilen sich einen Mechanismus: Ist-Zustand lesen,
gegen Soll-Zustand diffen, Änderungen ausgeben beziehungsweise anwenden.

Begründung: Zwei getrennte Codepfade für „prüfen" und „herstellen" laufen
zwangsläufig auseinander. Bei einem Werkzeug, das Branch-Protection setzt, ist
das die gefährlichste Klasse von Fehlern.

### 3.5 Zwei Konzepte: Resources und Preconditions

Ein Teil des Runbooks ist nicht automatisierbar. Eine GitHub App anlegen ist
Web-UI. Einen GPG-Schlüssel erzeugen und im GitHub-Konto registrieren ebenso.

Solche Punkte werden **nicht** als Ressourcen modelliert — sie würden dauerhaft
Abweichung melden und nie konvergieren. Sie sind **Preconditions**: nur prüfbar,
und ihr Fehlerfall enthält die Handlungsanweisung.

Secrets sind ein dritter Fall: Werte sind nicht auslesbar. Ein Secret erscheint
im Plan nur als „fehlt" oder „vorhanden, Wert ungeprüft", nie als Wertänderung.

### 3.6 Phasen statt getrennter Kommandos

Rulesets dürfen erst aktiv werden, wenn GitHub die Check-Namen `CI OK` und
`Issue and PR metadata` kennt — also nach dem ersten grünen Bootstrap-Lauf.

Statt eines separaten `finalize`-Kommandos trägt jede Ressource eine Phase:

| Phase     | Inhalt                                                                     |
| --------- | -------------------------------------------------------------------------- |
| `setup`   | Labels, Merge-Settings, Actions-Permissions, Variablen, Secrets, Environment |
| `protect` | Branch-Ruleset, Tag-Ruleset, Immutable Releases                            |

`apply` wendet immer alles an, was anwendbar ist, und berichtet den Rest als
übersprungen samt Grund. `finalize` ist damit schlicht ein zweites `apply`.

Begründung: Die Sicherheitsregel wird zu einer Eigenschaft der Ressource statt
zu einer Anweisung im Handbuch, die man vergessen kann.

### 3.7 Unbekannte Ressourcen werden nicht gelöscht

Pro Ressourcenart steuert `exclusive` das Verhalten; Standard ist `false`.

- `false` — rigitup legt an und korrigiert, löscht nie. Unbekanntes wird
  gemeldet, gilt aber nicht als Abweichung.
- `true` — der Soll-Zustand ist vollständig. Unbekanntes ist Abweichung, `audit`
  schlägt an, `apply` löscht nach Bestätigung.

Die Einstellung gehört in die Konfiguration und nicht auf die Kommandozeile,
weil `audit` sie braucht: Ein Flag kann nicht beantworten, ob fremde Labels
Abweichung oder Absicht sind.

Praktische Folge: Ein frisches GitHub-Repository bringt neun Default-Labels mit
(`bug`, `documentation`, `duplicate`, `enhancement`, `good first issue`,
`help wanted`, `invalid`, `question`, `wontfix`). Bei `exclusive: false` bleiben
sie liegen und werden nur gemeldet. `documentation` ist in beiden Mengen
enthalten und wird lediglich auf Farbe und Beschreibung korrigiert.

### 3.8 `gh` als Transport

rigitup ruft `gh api` über `os/exec` auf, hinter einem Interface.

Begründung: Authentifizierung, Keyring-Zugriff und Paginierung sind gelöste
Probleme, die nicht noch einmal gelöst werden müssen. Secrets gehen über
`gh secret set` von stdin und erscheinen damit nie in `argv`.

Preis: Fehlerdetails kommen als Text statt als Statuscode, und jeder Aufruf ist
ein Prozessstart. Beides ist bei rund einem Dutzend Aufrufen pro Lauf
unerheblich.

## 4. Konfigurationsmodell

`rigitup.yaml` liegt im Ziel-Repository und wird eingecheckt.

```yaml
apiVersion: rigitup.dev/v1alpha1
kind: Installation

repository: leonweimann/example-api
defaultBranch: main
profile: uv

automation:
  botLogin: platform-automation[bot]
  botClientId: Iv23li…
  tagSigner:
    login: leonweimann
    name: Example Release Automation
    email: releases@example.com

images:
  policy: release # release | push
  cosign: true

apps:
  - name: api
    port: 8000
    healthPath: /health
    productionUrl: https://api.example.com

deployment:
  enabled: false # PRODUCTION_DEPLOY_ENABLED — Killswitch
  provider: dokploy
  baseUrl: https://deploy.example.com
  composeId: abc123

labels:
  exclusive: false
```

Eigenschaften:

- **Secrets kommen nicht vor**, weder Werte noch Namen. Welche Secrets nötig
  sind, leitet rigitup aus der Konfiguration ab (siehe 5.2). Damit gibt es keine
  Liste, deren Pflege man vergessen kann.
- **`defaultBranch` ist eine Behauptung, keine Einstellung.** rigitup ändert den
  Default-Branch nicht, sondern prüft ihn als Precondition und bricht bei
  Abweichung ab. Ein Werkzeug, das Rulesets setzt, darf sich beim Branch nicht
  irren.
- **`apps` trägt in Increment 1 nur die Environment-Variablen** — aus
  `name: api` folgt `PRODUCTION_API_URL`. Die Struktur ist so gewählt, dass sie
  später Docker-Matrix und Release-Manifest speisen kann.
- **`overrides:`** erlaubt, einzelne Ressourcen abzuschalten
  (`overrides: { rulesets.branch: skip }`). Kein Mechanismus für beliebige
  eigene Regeln, sondern ein Ausweg für Repositories, in denen eine
  Organisationsrichtlinie eine Einstellung bereits setzt.

## 5. Was rigitup verwaltet

### 5.1 Resources

| Ressource               | Phase     | Endpunkt                                             |
| ----------------------- | --------- | ---------------------------------------------------- |
| Labels                  | `setup`   | `/repos/{r}/labels`                                  |
| Merge- und PR-Settings  | `setup`   | `PATCH /repos/{r}`                                   |
| Actions-Permissions     | `setup`   | `/repos/{r}/actions/permissions` und `…/workflow`    |
| Repository-Variablen    | `setup`   | `/repos/{r}/actions/variables`                       |
| Repository-Secrets      | `setup`   | `/repos/{r}/actions/secrets` (nur Existenz)          |
| `production`-Environment | `setup`  | `/repos/{r}/environments/production` inkl. Vars/Secrets |
| Branch-Ruleset          | `protect` | `/repos/{r}/rulesets`                                |
| Tag-Ruleset             | `protect` | `/repos/{r}/rulesets`                                |
| Immutable Releases      | `protect` | Repository-Einstellung                               |

Zwei Endpunkte sind bei der Umsetzung zu verifizieren, bevor darauf gebaut wird:
das Erzwingen von SHA-Pinning für Actions und das Aktivieren von Immutable
Releases. Beides sind vergleichsweise neue Einstellungen; ob und wie sie über
die REST-API gesetzt werden können, ist zu prüfen. Falls nicht, werden sie zu
Preconditions mit Anleitung statt zu Ressourcen.

Die Label-Menge stammt aus Runbook-Abschnitt 4.1: `feature`, `performance`,
`fix`, `revert`, `documentation`, `tooling`, `maintenance`, `dependencies`,
`ignore-for-release`, `deployment`. Das Runbook nennt im Fließtext neun, die
Tabelle listet zehn — diese Unstimmigkeit ist in Phase 0 aufzulösen, damit
`.github/release.yaml`, der Metadaten-Workflow und rigitup dieselbe Menge
kennen.

### 5.2 Abgeleitete Secrets

| Secret                | Bedingung           | Ort           |
| --------------------- | ------------------- | ------------- |
| `BOT_PRIVATE_KEY`     | immer               | Repository    |
| `TAG_GPG_PRIVATE_KEY` | Releases aktiv      | Repository    |
| `TAG_GPG_PASSPHRASE`  | Releases aktiv      | Repository    |
| `DOKPLOY_API_KEY`     | `deployment` gesetzt | `production` |

### 5.3 Preconditions

| Precondition                       | Fehlerfall enthält                                  |
| ---------------------------------- | --------------------------------------------------- |
| `gh` vorhanden und authentifiziert | Hinweis auf `gh auth login`                          |
| Repository existiert, Admin-Rechte | benötigte Berechtigung                               |
| Default-Branch stimmt              | Ist- und Soll-Wert                                   |
| App installiert, `BOT_LOGIN` passt | Schritte aus Runbook-Abschnitt 5                     |
| Check-Namen registriert            | Hinweis, zuerst den Bootstrap-PR grün werden zu lassen |

Die letzte ist die Precondition der Phase `protect`.

Fehlende Secrets sind **keine** Precondition, sondern das Ergebnis der
Secret-Ressource aus 5.1: Sie erscheinen als `Change` mit Aktion `Create` und
dem passenden `gh secret set`-Aufruf als Hinweis, den rigitup nicht selbst
ausführen kann. So gibt es genau eine Stelle, die über Secrets Auskunft gibt.

## 6. Architektur

```text
cmd/rigitup/          Cobra: init, plan, apply, audit, release
internal/config/      rigitup.yaml — Typen, Laden, Validieren
internal/detect/      Projektform erkennen
internal/wizard/      Fragen → config.Installation
internal/render/      embed + text/template → Dateien im Arbeitsbaum
internal/github/      Transport hinter einem Interface
internal/state/       Resource, Precondition, Change, Plan, Apply
internal/ui/          Plan darstellen, Bestätigung einholen
templates/uv/         eingebettete Aufrufer-Workflows
```

Drei Abstraktionen, mehr nicht:

```go
type Resource interface {
	Name() string
	Phase() Phase
	Plan(ctx context.Context, c *config.Installation) ([]Change, error)
	Apply(ctx context.Context, changes []Change) error
}

type Precondition interface {
	Name() string
	Check(ctx context.Context, c *config.Installation) error // Fehler = Anleitung
}

type API interface { // internal/github
	Get(ctx context.Context, path string, out any) error
	Send(ctx context.Context, method, path string, body any, out any) error
}
```

`Change` trägt Ressourcenname, Aktion (`Create` | `Update` | `Delete`), Feld
sowie Ist- und Soll-Wert zur Anzeige.

Eine neue Ressource ist eine neue Datei in `internal/state/`, die in einer
Registry eingetragen wird. Sonst ändert sich nichts.

## 7. Ablauf

### 7.1 Erkennung

`pyproject.toml` und `uv.lock` vorhanden, kein `package.json` im
Wurzelverzeichnis → `uv`. Andere Formen werden erkannt und mit „Profil noch
nicht unterstützt" abgelehnt, statt still etwas Falsches zu tun.

### 7.2 `rigitup init`

```text
  Repository   leonweimann/example-api   (aus gh repo view)
  Projektform  uv                        (pyproject.toml + uv.lock, kein package.json)

? Anwendungsname            api
? Port                      8000
? Container nach GHCR       Ja
? Signierte Releases        Ja
? Dokploy-Deployment        Später

  Dateien
    + .github/workflows/ci.yaml
    + .github/workflows/metadata.yaml
    + .github/workflows/version-bump.yaml
    + rigitup.yaml
    + justfile

  Auf GitHub
    + 10 Labels
    ~ Merge-Settings: nur Squash, Auto-Merge an, Branches löschen
    ~ Actions: read-only, keine PR-Freigabe durch Actions
    + 8 Variablen

  Übersprungen
    – Rulesets: "CI OK" ist GitHub noch nicht bekannt

  Von Hand nötig
    ! GitHub App anlegen und installieren    → Schritte
    ! GPG-Signaturschlüssel erzeugen         → Schritte
    ! Secret BOT_PRIVATE_KEY fehlt           → gh secret set …

? Fortfahren (y/N)
```

Die Prompts nutzen `charmbracelet/huh`. Dateien werden direkt in den Arbeitsbaum
geschrieben; Committen, Pushen und den Bootstrap-PR öffnet der Nutzer selbst.
Deshalb braucht Increment 1 kein `git`-Modul.

### 7.3 Danach

```sh
git add . && git commit && git push        # Bootstrap-PR, CI wird grün
rigitup apply                              # zweiter Lauf: Rulesets greifen
rigitup audit                              # muss grün sein
```

## 8. Sicherheitsregeln

- `plan` und `audit` verändern nichts.
- `apply` zeigt immer erst den Plan und fragt nach Bestätigung, außer bei
  `--yes`.
- Secret-Werte erscheinen nie in Argumenten, Logs oder Fehlermeldungen; sie
  werden ausschließlich über stdin an `gh secret set` gereicht.
- Löschungen finden nur bei `exclusive: true` statt und werden im Plan
  gesondert ausgewiesen.
- Wiederholte Ausführung ist idempotent: Ein zweiter Lauf ohne zwischenzeitliche
  Änderung erzeugt einen leeren Plan.
- rigitup ändert weder den Default-Branch noch pusht es auf ihn.
- Rulesets werden nie vor dem ersten grünen Bootstrap-Lauf aktiviert.

## 9. Tests

Kein Test spricht mit echtem GitHub.

- **`internal/state`** — tabellengetrieben gegen einen Fake hinter `API`:
  Ist-Zustand plus Konfiguration ergibt erwartete `Change`-Liste. Das ist der
  Kern und bekommt die dichteste Abdeckung.
- **`internal/render`** — Golden Files unter `testdata/`. Wo `actionlint`
  verfügbar ist, läuft es zusätzlich über das Rendering-Ergebnis: Go-Templates
  lassen sich nicht linten, ihr Ergebnis schon.
- **`internal/detect`** — Testverzeichnisse unter `testdata/` je Projektform,
  einschließlich mehrdeutiger Fälle.
- **`internal/config`** — Laden, Defaults, Validierungsfehler.
- **Manuell**, nicht automatisiert: ein vollständiger Durchlauf gegen ein
  Wegwerf-Repository.

## 10. Fertig, wenn

- [ ] `rigitup init` führt in einem frischen uv-Repository interaktiv durch und
      schreibt `rigitup.yaml` sowie die gepinnten Aufrufer-Workflows.
- [ ] Labels, Merge-Settings, Actions-Permissions, Variablen und das
      `production`-Environment sind danach korrekt gesetzt.
- [ ] Rulesets und Immutable Releases werden mit nachvollziehbarer Begründung
      übersprungen und von einem zweiten `rigitup apply` nach dem ersten grünen
      CI-Lauf nachgezogen.
- [ ] Ein Wiederholungslauf erzeugt einen leeren Plan.
- [ ] Fehlende Preconditions führen zu einer Meldung, die den nächsten Schritt
      benennt, nicht zu einem Stacktrace.
- [ ] Secret-Werte erscheinen in keiner Ausgabe und in keinem Prozessargument.
- [ ] `rigitup plan` und `rigitup audit` verändern nichts.
- [ ] Das so eingerichtete Repository durchläuft einen vollständigen Release bis
      zum Deployment.

## 11. Bewusst offen

- Versionierung des Workflow-Repositories und wie rigitup den eingebetteten
  Stand und den gepinnten SHA gemeinsam aktuell hält.
- Verhalten bei Organisationsrichtlinien, die eine Einstellung erzwingen: Der
  `overrides:`-Block ist der vorgesehene Ausweg, aber die Erkennung solcher
  Konflikte ist noch nicht entworfen.
- Ob `rigitup release` später echte Vorprüfungen bekommt (kein offener
  Release-PR, Manifeste synchron, sauberer Arbeitsbaum) und das
  `justfile`-Target darauf umgestellt wird. In Increment 1 ist es ein reiner
  Alias für `gh workflow run`; das `justfile` ruft `gh` direkt, damit kein
  eingerichtetes Repository rigitup zum Betrieb braucht.

Zwei Punkte, die vorher hier standen, beantwortet inzwischen das Zielbild
(`2026-07-25-rigitup-zielbild.md`): `audit` in CI und die Ablösung der
Shell-Skripte durch rigitup-Unterkommandos sind erklärte Fernziele, aber nicht
Teil der ersten drei Increments.
