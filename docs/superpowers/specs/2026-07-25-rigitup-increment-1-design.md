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
`git`-Nutzung) · Dokploy-Provisionierung · `release.trigger: github-app` und
`release.signTags: true` (Felder existieren, Werte werden abgelehnt) ·
Verwaltung von `Dockerfile` und `compose.dokploy.yaml` · `audit` als
CI-Komponente, JSON-Ausgabe, Release-Binary · automatisierter E2E-Canary ·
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

  deploy:
    needs: release
    uses: leonweimann/rigitup-workflows/.github/workflows/deploy-dokploy.yaml@a1b2c3d…
    with:
      environment: production
```

Secrets werden **benannt** weitergegeben, nie über `secrets: inherit`. Der
übliche Einwand gegen benannte Secrets ist der Pflegeaufwand — der entfällt
hier vollständig, weil rigitup den Aufrufer generiert. Die Liste kostet nichts
und macht die Datei zur lesbaren Auskunft darüber, welche Credentials die
Pipeline überhaupt anfasst. `inherit` gäbe dagegen jedes erreichbare
Repository-, Organisations- und Environment-Secret an einen Workflow weiter, der
in einem anderen Repository liegt.

Im Standardfall braucht der CI-Aufrufer gar kein Secret: `GITHUB_TOKEN` genügt
für GHCR, Tag und Release, und Cosign signiert keyless über OIDC.

**Environment-Secrets sind ein Sonderfall.** Ein Job, der einen Reusable
Workflow aufruft, darf kein `environment:` setzen — der Schlüssel ist für
`uses:`-Jobs nicht erlaubt. `secrets.DOKPLOY_API_KEY` im Aufrufer würde deshalb
ins Leere greifen, weil der aufrufende Job keinem Environment angehört. Das
Secret kann nur *innerhalb* des aufgerufenen Workflows gelesen werden, in einem
Job, der selbst `environment:` deklariert. Der Playground macht das bereits so:
`deploy.yaml` setzt `environment: production` und liest `secrets.DOKPLOY_API_KEY`
direkt. Der Aufrufer übergibt daher nur den Environment-*Namen* als Input.

**In Phase 0 gemessen: Es gilt weiterhin.** Zwei Trockenläufe desselben
Workflows, die sich in genau einer Zeile unterschieden:

| Aufrufer                | Schritt „Require the API key"               |
| ----------------------- | ------------------------------------------- |
| ohne `secrets:`-Block   | **rot** — `DOKPLOY_API_KEY is empty`         |
| mit `secrets: inherit`  | grün, das Secret erscheint im Log als `***`  |

Dass der aufgerufene Job das Environment mit `environment:` selbst betritt,
genügt also **nicht**. Ohne Vererbung sieht ein aufgerufener Workflow überhaupt
keine Secrets des Aufrufers — auch keine, die erst über das Environment
dazukämen. Der Environment-Weg ersetzt die Vererbung nicht, er ergänzt sie.

Die Regel bekommt damit die vorgesehene Ausnahme: `secrets: inherit` **nur** am
Deploy-Aufrufer, nicht am CI-Aufrufer.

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
Workflows zusammenfasst.

**In Phase 0 gemessen, Konstruktion bestätigt.** `GET …/check-runs` lieferte am
Umzug der CI nach `rigitup-workflows`:

| Check-Name              | Herkunft                          |
| ----------------------- | --------------------------------- |
| `CI OK`                 | Job im Aufrufer                   |
| `ci / Python`           | Job im Reusable Workflow          |
| `Issue and PR metadata` | Sammelcheck-Job im Aufrufer       |

Das Präfix ist der Anzeigename des aufrufenden Jobs; ohne `name:` steht dort
seine Job-ID. Die Regel gilt für **jeden** Required Status Check, nicht nur für
`CI OK`: Auch `Issue and PR metadata` braucht seinen Sammelcheck im Aufrufer,
sonst hieße er `metadata / Classify and assign`. Aufrufer-Templates bestehen
damit aus zwei Teilen — dem `uses:`-Job und einem Sammelcheck, dessen `name:`
exakt dem Ruleset-Eintrag entspricht.

**Ebenfalls gemessen:** Verlangt ein Job im Reusable Workflow mehr
Berechtigungen als der Aufrufer gewährt, schlägt der **gesamte** Lauf mit
`startup_failure` fehl — kein Job startet, und die Meldung nennt keine
Berechtigungen. Die geforderten Rechte gehören deshalb zur Schnittstelle eines
Workflows wie seine Inputs, und rigitup muss sie im Aufrufer mitgenerieren.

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

### 3.5 Drei Konzepte: Resource, Precondition, ManualRequirement

Ein Teil des Runbooks ist nicht automatisierbar. Einen GPG-Schlüssel erzeugen
und im GitHub-Konto registrieren ist lokale und Web-UI-Arbeit; ein Secret setzen
kann rigitup nur, wenn ihm jemand den Wert gibt.

Solche Punkte als Ressourcen zu modellieren wäre falsch: Sie würden dauerhaft
Abweichung melden und nie konvergieren. Es gibt deshalb drei Typen:

| Typ                 | Kann konvergieren | Blockiert | Beispiel                              |
| ------------------- | ----------------- | --------- | ------------------------------------- |
| `Resource`          | ja                | nein      | Labels, Rulesets, Variablen           |
| `Precondition`      | nein              | ja        | `gh` authentifiziert, Repo-Adminrecht |
| `ManualRequirement` | nein              | nein      | Secrets, GPG-Schlüssel registriert    |

Der Unterschied zwischen den letzten beiden ist wichtig: Eine `Precondition`
bricht `apply` ab, weil ohne sie nichts Sinnvolles passieren kann. Ein
`ManualRequirement` wird berichtet, hält den Lauf aber nicht auf — ein fehlendes
`DOKPLOY_API_KEY` verhindert nicht, dass Labels gesetzt werden.

**Secrets sind `ManualRequirement`, nicht `Resource`.** Sie als Ressource mit
einer `Create`-Änderung zu führen, wie es ein früherer Entwurf tat, verletzt
Invariante 4 des Zielbilds: Der Plan verspräche etwas, das `apply` nicht
einlösen kann. Ihr Zustand ist `fehlt` oder `vorhanden, Wert ungeprüft` — nie
eine Wertänderung, weil Werte nicht auslesbar sind.

### 3.6 Phasen statt getrennter Kommandos

Rulesets dürfen erst aktiv werden, wenn GitHub die Check-Namen `CI OK` und
`Issue and PR metadata` kennt — also nach dem ersten grünen Bootstrap-Lauf.

Statt eines separaten `finalize`-Kommandos trägt jede Ressource eine Phase:

| Phase     | Inhalt                                                                                       |
| --------- | -------------------------------------------------------------------------------------------- |
| `setup`   | Labels, Merge-Settings, Actions-Permissions, Variablen, Environment, Tag-Ruleset, Immutable Releases |
| `protect` | Branch-Ruleset                                                                               |

**Nur das Branch-Ruleset gehört in `protect`**, weil nur es auf Check-Namen
zeigt. Das Tag-Ruleset und Immutable Releases hängen von nichts ab; sie
gemeinsam mit dem Branch-Ruleset zu verschieben wäre bequem gruppiert, aber
sachlich falsch — und bei Immutable Releases sogar schädlich, weil die
Einstellung bereits veröffentlichte Releases nicht rückwirkend schützt. Früh ist
dort besser als spät.

Der Grund für die Verzögerung des Branch-Rulesets ist präzise: Es verlangt
`CI OK` und `Issue and PR metadata`. Aktiviert man es vor dem Bootstrap-PR,
kennt GitHub diese Namen noch nicht — und der Bootstrap-PR selbst könnte nie
gemergt werden, weil ein Check gefordert wird, den nichts erzeugt.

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

### 3.8 Release ohne GitHub App, Tags ohne Signatur

Der Standardpfad kommt **ohne GitHub App und ohne Signierschlüssel** aus.
`scripts/release.sh` läuft lokal: Version anheben, Commit mit der eigenen
Git-Signatur, Branch pushen, Pull Request öffnen, Auto-Merge aktivieren.

Begründung: Ein Pull Request, den `GITHUB_TOKEN` erstellt, führt nicht zu einem
Lauf, der von selbst durchläuft — er entsteht entweder gar nicht oder nur
freigabepflichtig. In beiden Fällen wird `CI OK` ohne menschlichen Klick nicht
grün, und Auto-Merge zündet nie. Die genaue Mechanik hat GitHub über die Jahre
verändert; für dieses Design zählt allein die unveränderte Folge: **Die
PR-Erstellung braucht eine Identität, die keine Actions-Identität ist** —
entweder der Mensch oder eine App.

Alles Übrige (Tag pushen, Release anlegen, Notes schreiben) kommt mit
`GITHUB_TOKEN` aus; im Playground steht dort ein App-Token aus Gründen der
Attribution, nicht der Notwendigkeit.

„Ohne Signierschlüssel" heißt **ohne Schlüssel im Repository**. Der lokale
Release-Commit setzt weiterhin eine funktionierende lokale Signierkonfiguration
voraus — GPG, SSH oder S/MIME —, weil das Branch-Ruleset signierte Commits
verlangt. `scripts/release.sh` prüft das vorab, statt am Push zu scheitern.

Der Preis ist ehrlich zu benennen: Die Klassifizierung des Release-Commits
verliert ihren Identitätsanker. `classify-release.sh` prüft heute
`author == BOT_LOGIN` und beweist damit, dass der PR mechanisch entstand. Ohne
Bot muss der Beweis aus dem Inhalt kommen — Branch `release/vX.Y.Z`, exakter
Titel, `deployment`-Label, ausschließlich Manifest- und Lockdateien geändert,
Versionen konsistent. Die Aussage wird schwächer: „mechanisch korrekt" statt
„unberührt".

**In Phase 0 gemessen: Der inhaltsbasierte Ansatz trägt.** Belegt an zwei
aufeinanderfolgenden Läufen auf `main` — ein gewöhnlicher Commit setzt nur
`is_release=false` und bricht danach ab, der Release-Commit setzt zusätzlich
`part`, `version`, `tag` und `pr_number`. Was ohne Bot allein trägt: Merge-SHA
gleich dem klassifizierten Commit, Branchmuster, Titelmuster, Übereinstimmung
beider Versionen, die Pfad-Allowlist und `pyproject.toml` mit exakt der
deklarierten Version; das `deployment`-Label wirkt als Vorfilter.

Zwei Randbedingungen, die dabei sichtbar wurden:

- Der Squash-Commit-Titel auf `main` lautet `release(patch): v0.0.2 (#12)` —
  GitHub hängt die PR-Nummer an, trotz `squash_merge_commit_title=PR_TITLE`.
  Folgenlos, weil die Prüfung den **PR**-Titel über die API liest; jede
  künftige Prüfung am Commit-Titel muss den Zusatz einkalkulieren.
- Die Version darf nicht mit einem Whitespace-Muster aus `pyproject.toml`
  gelesen werden. Ein Formatter, der Zuweisungen ausrichtet, erzeugt
  `version         = "0.0.1"` und macht jedes solche Muster wertlos. Tragfähig
  sind `uv version --short --color never` oder ein Parser, der die Tabelle
  `[project]` kennt.

**Ebenfalls gemessen: Der lokale Release-Pfad trägt unter Signaturpflicht.** Ein
mit SSH signierter Commit (`gpg.format=ssh`) kommt durch `required_signatures`;
`gh pr merge --auto --squash --match-head-commit` führt den Merge selbst aus.
Der Tag entsteht anschließend unsigniert über die API — das Tag-Ruleset lässt
das zu, weil es `creation` nicht blockiert. Acht Releases sind so durchgelaufen,
der letzte mit auf `v0.1.0` gepinnten Aufrufern, jeweils mit unveränderlichem
Release, `release-manifest.json` und auf `X.Y.Z`, `X.Y`, `X` und `latest`
promotetem Digest.

Tags werden standardmäßig **nicht signiert**. Der Tag entsteht zwangsläufig in
CI, weil er auf den Squash-Merge-Commit zeigt, den es beim Öffnen des PRs noch
nicht gibt. Ihn zu signieren kostet zwei Secrets, drei Variablen, eine
Schlüsseldatei im Repository und ein Ablaufdatum, das Releases still bricht.
Ohne Signatur bleiben Tag-Ruleset, Immutable Releases und Cosign auf den
Image-Digests — signiert ist damit, was deployt wird.

Beides ist in `rigitup.yaml` zuschaltbar, nicht per Flag, weil `audit` die Wahl
kennen muss. **Increment 1 implementiert nur den Standardpfad**; die
Konfigurationsfelder sind so geschnitten, dass die Optionen ohne Bruch
dazukommen.

### 3.9 Dateibesitz

rigitup ändert nur Dateien, die es selbst erzeugt hat. Erkennungsmerkmal ist
eine Markerzeile am Kopf jeder generierten Datei:

```yaml
# generated by rigitup — Änderungen gehören in rigitup.yaml
```

Vorhanden heißt aktualisieren. Fehlend heißt **Konflikt**: Die Datei wird im
Plan gesondert ausgewiesen, `apply` überspringt sie und berichtet sie als offen.

Übernehmen ist möglich, aber nie beiläufig: Erst `rigitup plan --diff <pfad>`
zeigt, was sich änderte, dann übernimmt `rigitup apply --adopt <pfad>` genau
diese eine Datei und ersetzt sie vollständig. Kein Merge, keine Sammelabfrage
über mehrere Dateien, kein Standardweg. Die frühere Formulierung „Diff zeigen
und einzeln bestätigen" widersprach dem „nie überschreiben" und ist damit
aufgelöst: Der Standardlauf fasst fremde Dateien nicht an, und Übernahme ist ein
eigener, benannter Vorgang pro Datei.

Begründung: rigitup arbeitet mit **vorhandenen** Repositories. `justfile`,
`.github/dependabot.yaml` und Workflows können bereits existieren. Ohne
Provenienz gäbe es nur die Wahl zwischen stillem Überschreiben und gar nichts
tun. Die Markerzeile ersetzt in Increment 1 die Lockdatei mit Hashes, die aus
dem Zuschnitt herausfällt.

### 3.10 `apply` ist keine Transaktion

Dateien und GitHub-Einstellungen bilden keine gemeinsame Transaktion. Ein
API-Fehler nach drei erfolgreichen Änderungen hinterlässt einen Teilzustand.
Das ist hinnehmbar, solange es ehrlich modelliert wird:

- Lokale Dateien werden über temporäre Datei und `rename` geschrieben.
- Remote-Operationen laufen in fester, deterministischer Reihenfolge.
- Jede Ressource wird **unmittelbar vor ihrem Schreibzugriff erneut gelesen**;
  weicht sie vom Stand ab, auf dem der Plan beruhte, bricht `apply` ab.
- Nach dem Schreiben wird **erneut gelesen und verglichen**; stimmt das Ergebnis
  nicht mit dem Soll überein, gilt die Änderung als fehlgeschlagen.
- Am Ende steht ein Bericht mit `angewendet`, `fehlgeschlagen` und `offen`.
- Ein erneutes `apply` setzt fort — das folgt aus der geforderten Idempotenz.

Begründung: „Plan und Apply rufen denselben Code auf" schließt das Zeitfenster
zwischen Anzeige und Bestätigung nicht. Ehrlich ist: Das erneute Lesen davor
**verkleinert** das Fenster, schließt es aber nicht — ohne ETag oder bedingte
Mutation bleibt zwischen Lesen und Schreiben eine Lücke. Die Read-back-Prüfung
danach fängt auf, was durchgerutscht ist, und macht den Fehlerfall sichtbar
statt still. Echte Optimistic Concurrency braucht v1 nicht; sie ist nachrüstbar,
sobald ein Endpunkt sie anbietet.

### 3.11 `gh` als Transport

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

release:
  enabled: true
  trigger: local # local | github-app
  signTags: false # true verlangt GPG-Schlüssel und Secrets

images:
  enabled: true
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
  sind, leitet rigitup aus der Konfiguration ab (siehe 5.3). Damit gibt es keine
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
- **`release.trigger` und `release.signTags` stehen in der Konfiguration, nicht
  auf der Kommandozeile**, weil `audit` sie kennen muss: Ob `BOT_LOGIN` fehlen
  darf, hängt davon ab. Increment 1 akzeptiert nur `local` und `false` und
  lehnt die anderen Werte mit „noch nicht unterstützt" ab, statt sie still zu
  ignorieren.

## 5. Was rigitup verwaltet

### 5.1 Resources

Secrets tauchen hier bewusst **nicht** auf — sie sind `ManualRequirement`
(5.3). Die Environment-Ressource verwaltet das Environment selbst, seine
Schutzregeln und seine Variablen; die Existenz von `DOKPLOY_API_KEY` wird
getrennt geprüft.

| Ressource               | Phase     | Endpunkt                                             |
| ----------------------- | --------- | ---------------------------------------------------- |
| Labels                   | `setup`   | `/repos/{r}/labels`                               |
| Merge- und PR-Settings   | `setup`   | `PATCH /repos/{r}`                                |
| Actions-Permissions      | `setup`   | `/repos/{r}/actions/permissions` und `…/workflow` |
| Repository-Variablen     | `setup`   | `/repos/{r}/actions/variables`                    |
| `production`-Environment | `setup`   | `/repos/{r}/environments/production` mit Schutzregeln und Variablen |
| Tag-Ruleset              | `setup`   | `/repos/{r}/rulesets`                             |
| Immutable Releases       | `setup`   | `/repos/{r}/immutable-releases`                   |
| Paket-Sichtbarkeit       | `setup`   | `/user/packages/container/{name}` bzw. `/orgs/{o}/packages/container/{name}` |
| Branch-Ruleset           | `protect` | `/repos/{r}/rulesets`                             |

Alle Endpunkte sind gegen die laufende API verifiziert, nicht aus der
Dokumentation abgeleitet:

- SHA-Pinning ist kein eigener Endpunkt, sondern das Feld `sha_pinning_required`
  in `/repos/{r}/actions/permissions`.
- Immutable Releases liegen unter `/repos/{r}/immutable-releases` und liefern
  `{"enabled": …, "enforced_by_owner": …}`. Das zweite Feld ist wichtig: Ist es
  `true`, erzwingt der Owner die Einstellung, und rigitup meldet „bereits
  durchgesetzt" statt einer Abweichung. Das ist der Mechanismus für die Regel,
  Organisationsrichtlinien nicht zu umgehen.
- **Immutable Releases nehmen keine Nutzlast.** `PUT … -F enabled=true`
  quittiert die API mit `422 "enabled" is not a permitted key`. Der Zustand wird
  über die Methode gesteuert: `PUT` aktiviert, `DELETE` deaktiviert, `GET`
  liest. Das ist die einzige Ressource in dieser Tabelle, deren Soll-Zustand
  nicht als Feld ausdrückbar ist — ein generischer Writer erzeugt hier einen
  422.
- **Die Rulesets-API ergänzt Felder, die die Nutzlast nicht enthält**, unter
  anderem ein leeres `required_reviewers: []` in den `pull_request`-Parametern.
  Der Ist-Soll-Vergleich muss solche Ergänzungen ignorieren, sonst meldet jeder
  `audit`-Lauf eine Abweichung, die keine ist.
- **Die Sichtbarkeit des GHCR-Pakets folgt nicht der des Repositories.** Ein
  privates Repository erzeugt ein privates Paket, das ein Deployment-Ziel ohne
  eigene Zugangsdaten nicht ziehen kann. Sie ist eine eigene Einstellung und
  gehört deshalb in die Tabelle. Zu beachten: Das Paket entsteht erst mit dem
  ersten veröffentlichten Image — vorher gibt es nichts zu setzen.
- **Merge-Einstellungen driften.** In Phase 0 stand `allow_merge_commit` beim
  Nachmessen auf `true`, obwohl der `PATCH` `false` gesetzt hatte; ein
  Wiederholen desselben Aufrufs korrigierte es sofort. `audit` muss diese Werte
  lesen und melden, nicht blind schreiben.

Die Label-Menge stammt aus Runbook-Abschnitt 4.1: `feature`, `performance`,
`fix`, `revert`, `documentation`, `tooling`, `maintenance`, `dependencies`,
`ignore-for-release`, `deployment`. Das Runbook nennt im Fließtext neun, die
Tabelle listet zehn.

**In Phase 0 aufgelöst: Es sind zehn.** `.github/release.yaml` schließt
`ignore-for-release` und `deployment` aus den Notes aus und ordnet die
verbleibenden acht in Kategorien ein; die Prüfung „genau eine
Release-Notes-Kategorie" im Metadaten-Workflow akzeptiert dieselben zehn. Die
Fließtext-Angabe im Runbook ist der Fehler.

Von diesen zehn sind zwei Vertragsbestandteil und dürfen nicht fehlen:
`deployment`, weil `scripts/release.sh` daran erkennt, ob bereits ein Release
offen ist, und `dependencies`, weil Dependabot es an beide Ökosysteme vergibt.

### 5.2 Preconditions

Blockieren `apply`, weil ohne sie nichts Sinnvolles geschehen kann.

| Precondition                        | Gilt für            | Fehlerfall enthält                                     |
| ----------------------------------- | ------------------- | ------------------------------------------------------ |
| `gh` vorhanden und authentifiziert  | alles               | Hinweis auf `gh auth login`                            |
| Repository existiert, Admin-Rechte  | alles               | benötigte Berechtigung                                 |
| Default-Branch stimmt               | alles               | Ist- und Soll-Wert                                     |
| Fremde Workflows sind SHA-gepinnt   | Actions-Permissions | Datei, Zeile und das ungepinnte `uses:`                |
| Fremde Workflows setzen `permissions:` | Actions-Permissions | betroffene Dateien (Warnung, blockiert nicht)       |
| Check-Namen registriert             | Branch-Ruleset      | Hinweis, zuerst den Bootstrap-PR grün werden zu lassen |
| Vorlagen-Repository unter genau diesem Namen erreichbar | Workflow-Dateien | alter und neuer Name, betroffene `uses:`-Zeilen |

Preconditions blockieren nicht pauschal, sondern **die Ressource, an der sie
hängen**. Alles Übrige wird trotzdem angewendet.

**Die letzte Precondition stammt aus einer Phase-0-Panne.** Wird das
Vorlagen-Repository umbenannt, folgt Git der Weiterleitung — `uses:` aber
nicht. Push und Pull funktionieren also weiter, während jede eingerichtete
Pipeline still ausfällt: Der Lauf trägt den Dateipfad als Namen statt des
`name:`-Feldes, hat keine Jobs, und weder API noch `gh` nennen einen Grund. Die
Meldung ist dieselbe wie bei einem Syntaxfehler. Ein `HEAD` auf
`/repos/{owner}/{repo}` genügt nicht, weil er der Weiterleitung folgt; zu
prüfen ist, ob der zurückgegebene `full_name` dem referenzierten entspricht.

**SHA-Pinning ist der gefährlichste Fall.** rigitup setzt
`sha_pinning_required` repositoryweit, arbeitet aber mit vorhandenen
Repositories und fasst fremde Workflows nicht an. Enthält ein bestehender
Workflow `actions/checkout@v6`, wird er durch genau diese Einstellung
unbrauchbar — rigitup hätte also fremde Automatisierung abgeschaltet, ohne sie
je angefasst zu haben.

Deshalb liest rigitup vor dieser Änderung alle `.github/workflows/*.y*ml` und
meldet jedes `uses:` ohne vollen 40-stelligen SHA mit Datei und Zeile. Drei
Auswege: die fremden Workflows zuerst selbst pinnen, `overrides: {
actions.shaPinning: skip }` setzen, oder nach dem Pinnen erneut `apply`.

Dieselbe Untersuchung liefert die zweite Prüfung mit: Ein fremder Workflow ohne
expliziten `permissions:`-Block verliert Schreibrechte, sobald die
Standardberechtigung auf read-only fällt. Das ist weniger destruktiv — der
Workflow läuft weiter und scheitert erst beim Schreiben —, deshalb Warnung statt
Blockade.

### 5.3 ManualRequirements

Werden berichtet, halten `apply` aber nicht auf.

| Anforderung                     | Bedingung                 | Ort          |
| ------------------------------- | ------------------------- | ------------ |
| Lokale Commit-Signierung        | immer                     | Arbeitsplatz |
| `DOKPLOY_API_KEY`               | `deployment` konfiguriert | `production` |
| `Dockerfile` vorhanden          | `images` aktiv            | Arbeitsbaum  |
| `compose.dokploy.yaml`          | `deployment` konfiguriert | Arbeitsbaum  |

Die lokale Signierung steht hier, weil das Branch-Ruleset signierte Commits
verlangt und rigitup einen Schlüssel weder erzeugen noch registrieren darf. Ohne
sie ließe sich schon der Bootstrap-PR nicht mergen. Geprüft wird, ob `git` eine
Testsignatur erzeugen kann — nicht bloß, ob eine Konfiguration gesetzt ist.

Im Standardpfad ist das alles. Ohne Deployment und ohne Container bleibt die
Liste leer — `init` hat dann keinen manuellen Restschritt.

Mit `release.trigger: github-app` kämen `BOT_PRIVATE_KEY` und die Installation
der App hinzu, mit `release.signTags: true` der GPG-Schlüssel samt Registrierung
und `TAG_GPG_PRIVATE_KEY`/`TAG_GPG_PASSPHRASE`. Beides ist in Increment 1 nicht
implementiert.

**`Dockerfile` und `compose.dokploy.yaml` werden nicht generiert.** Sie sind
ungleich projektspezifischer als ein Workflow; würde rigitup sie verwalten,
besäße es den Build. Sie sind deshalb `ManualRequirement` mit präziser Meldung —
und bei `images.enabled` beziehungsweise `deployment` ohne die Datei ist der
Hinweis Teil jedes `plan`, nicht erst eine Überraschung im ersten CI-Lauf.

### 5.4 `scripts/release.sh` als Zustandsmaschine

`rigitup release <part>` hat einen bewusst engen Vertrag:

```text
rigitup release patch
    → Repository-Wurzel finden
    → rigitup.yaml und Argument validieren
    → exec scripts/release.sh patch
```

Damit ist das eingecheckte, zum Repository passende Skript die **einzige**
Release-Implementierung. `just release` und `rigitup release` sind zwei Zugänge
zu derselben Datei und können nicht auseinanderlaufen.

Das Skript hat dieselbe Ehrlichkeitspflicht wie `apply`: Es ist keine
Transaktion. Mögliche Zwischenstände sind Versionsdateien geändert ohne Commit,
Commit ohne Push, Branch ohne Pull Request, Pull Request ohne Auto-Merge. Es
wird deshalb als idempotente Zustandsmaschine entworfen — ein zweiter Aufruf
erkennt Branch, Commit und Pull Request und setzt ab der fehlenden Stufe fort
oder nennt die Recovery-Anweisung.

Vorprüfungen, alle vor der ersten Änderung:

- `git fetch`, und lokales `main` entspricht exakt `origin/main`
- Arbeitsbaum sauber, auf dem Default-Branch
- `major|minor|patch` strikt validiert
- lokale Commit-Signierung funktioniert (Testsignatur, nicht nur Konfiguration)
- kein offener Release-Pull-Request
- kein Tag `vX.Y.Z`
- ein vorhandener Branch `release/vX.Y.Z` ist zulässig, **wenn** er zu genau
  diesem Release gehört — dann wird fortgesetzt; sonst Abbruch

Der letzte Punkt ist der Unterschied zwischen Wiederanlauf und Kollision und
darf nicht zu „Branch existiert, also Abbruch" vereinfacht werden.

## 6. Architektur

```text
cmd/rigitup/          Cobra: init, plan, apply, audit, release
internal/config/      rigitup.yaml — Typen, Laden, Validieren
internal/detect/      Projektform erkennen
internal/wizard/      Fragen → config.Installation
internal/render/      embed + text/template → Dateien im Arbeitsbaum
internal/github/      Transport hinter einem Interface
internal/state/       Resource, Precondition, ManualRequirement, Plan, Apply
internal/ui/          Plan darstellen, Bestätigung einholen
templates/uv/         eingebettete Aufrufer-Workflows und scripts/release.sh
```

Vier Abstraktionen, mehr nicht:

```go
type Resource interface {
	Name() string
	Phase() Phase
	Plan(ctx context.Context, c *config.Installation) ([]Change, error)
	// Apply liest jede betroffene Ressource unmittelbar vor dem Schreiben
	// erneut und bricht ab, wenn sie vom geplanten Ausgangszustand abweicht.
	Apply(ctx context.Context, changes []Change) error
}

type Precondition interface {
	Name() string
	Check(ctx context.Context, c *config.Installation) error // Fehler = Anleitung
}

type ManualRequirement interface {
	Name() string
	// Status meldet erfüllt oder offen; offen enthält den auszuführenden Befehl.
	Status(ctx context.Context, c *config.Installation) (Status, error)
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
? Releases                  Ja
? Release-Auslöser          lokal
? Git-Tags signieren        Nein
? Dokploy-Deployment        Später

  Dateien
    + rigitup.yaml
    + justfile
    + scripts/release.sh
    + .github/workflows/ci.yaml
    + .github/workflows/metadata.yaml
    + .github/release.yaml          Release-Notes-Kategorien
    + .github/dependabot.yaml       uv- und Actions-Updates

  Auf GitHub
    + 10 Labels
    ~ Merge-Settings: nur Squash, Auto-Merge an, Branches löschen
    ~ Actions: read-only, keine PR-Freigabe, SHA-Pinning erforderlich
    + 3 Variablen

  Übersprungen
    – Branch-Ruleset: "CI OK" ist GitHub noch nicht bekannt
    – Actions-Permissions: release.yaml nutzt actions/checkout@v6

  Konflikt
    ! justfile existiert und stammt nicht von rigitup
        rigitup plan --diff justfile   ·   rigitup apply --adopt justfile

  Von Hand nötig
    ! Dockerfile fehlt, wird für Container-Builds gebraucht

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
- Keine Datei ohne rigitup-Markerzeile wird überschrieben.
- Eine Einstellung mit `enforced_by_owner: true` gilt als erfüllt, nicht als
  Abweichung — rigitup versucht nicht, sie zu überschreiben.
- Secrets werden benannt an Reusable Workflows weitergegeben, nie über
  `secrets: inherit`. **Einzige Ausnahme, in Phase 0 gemessen und bestätigt:**
  der Deploy-Aufrufer. Ohne `secrets: inherit` bleibt `DOKPLOY_API_KEY` leer,
  obwohl der aufgerufene Job das Environment selbst betritt. Die Ausnahme gilt
  für genau diesen einen Aufruf, nicht für den CI-Aufrufer.
- Bevor SHA-Pinning erzwungen oder die Standardberechtigung gesenkt wird, werden
  vorhandene Workflows untersucht; brechende Fälle blockieren genau diese
  Ressource und werden mit Datei und Zeile genannt.
- Der Release-Pull-Request muss mergebar sein, ohne dass eine Regel gelockert
  wird. Ein früherer Entwurf behauptete hier, bei erzwungenen Signaturen könne
  nur der Autor per Squash mergen. Die Zählung im Referenz-Repository widerlegt
  das: Bei aktiver Signaturpflicht und Squash-only wurden dort 18 Pull Requests
  von `dependabot[bot]`, 10 von der Automations-App und 44 vom Maintainer
  gemergt. Die Behauptung ist gestrichen; das Zusammenspiel bleibt ein
  Phase-0-Beleg, keine abgeleitete Regel.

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
- **Manuell**, nicht automatisiert: ein skriptierter vollständiger Durchlauf
  gegen ein Wegwerf-Repository.

Fakes decken nicht alles ab. Check-Namen, Ruleset-Durchsetzung, Auto-Merge und
das Zusammenspiel von Signaturpflicht und Squash lassen sich nur gegen echtes
GitHub beweisen. Der skriptierte Durchlauf ist deshalb Pflicht vor jedem
Release von rigitup. Ihn als regelmäßig laufenden Canary zu automatisieren ist
richtig, aber ein eigenes kleines Projekt — es braucht ein dauerhaftes
Wegwerf-Repository mit eigenen Credentials — und kein Gate für Increment 1.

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
- [ ] Eine fremde Datei am selben Pfad wird als Konflikt gezeigt und
      übersprungen; nur `--adopt <pfad>` ersetzt sie.
- [ ] Ein Repository mit einem ungepinnten fremden Workflow bekommt
      SHA-Pinning nicht gesetzt, sondern Datei und Zeile genannt.
- [ ] `scripts/release.sh` setzt nach einem Abbruch in jeder der vier Stufen
      korrekt fort.
- [ ] Ein `apply`, das mittendrin abbricht, berichtet angewendet, fehlgeschlagen
      und offen — und ein erneuter Lauf setzt fort.
- [ ] Ändert sich eine Ressource zwischen `plan` und Bestätigung, bricht `apply`
      ab statt zu überschreiben.
- [ ] Secret-Werte erscheinen in keiner Ausgabe und in keinem Prozessargument.
- [ ] `rigitup plan` und `rigitup audit` verändern nichts.
- [ ] `just release patch` erzeugt Branch, signierten Commit und Pull Request mit
      aktivem Auto-Merge, ohne dass rigitup installiert sein muss.
- [ ] Das so eingerichtete Repository durchläuft einen vollständigen Release bis
      zum Deployment.

## 11. Bewusst offen

- Versionierung des Workflow-Repositories und wie rigitup den eingebetteten
  Stand und den gepinnten SHA gemeinsam aktuell hält.
- `enforced_by_owner` ist nur für Immutable Releases nachgewiesen. Ob andere
  Ressourcen eine vergleichbare Auskunft liefern oder ob dort der
  `overrides:`-Block einspringen muss, ist offen.
- Ob `rigitup release` später echte Vorprüfungen bekommt, die über
  `scripts/release.sh` hinausgehen, und das `justfile`-Target darauf umgestellt
  wird. In Increment 1 ist es ein Alias; das `justfile` ruft das generierte
  Skript, damit kein eingerichtetes Repository rigitup zum Betrieb braucht.
- Ob `Workflows: write` im App-Pfad überhaupt nötig ist. Der Playground fordert
  es beim Tag-Push an; ob es dort gebraucht wird, ist in Phase 0 gezielt
  prüfbar, sobald der App-Pfad überhaupt gebaut wird.

Zwei Punkte, die vorher hier standen, beantwortet inzwischen das Zielbild
(`docs/zielbild.md`): `audit` in CI und die Ablösung der
Shell-Skripte durch rigitup-Unterkommandos sind erklärte Richtungen, aber nicht
Teil der ersten drei Increments.
