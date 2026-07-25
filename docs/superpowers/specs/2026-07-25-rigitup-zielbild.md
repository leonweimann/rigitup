# rigitup — Zielbild

Datum: 2026-07-25
Status: Richtungsvorgabe, kein Umsetzungsauftrag

Dieses Dokument beschreibt rigitup im fertigen Zustand. Es dient drei Zwecken:
Jedes Increment wird dagegen validiert, Folge-Increments müssen ihre Grundlagen
nicht neu verhandeln, und das Werkzeug wird greifbar, bevor es existiert.

Die Sitzungen sind erfunden, aber realistisch gemeint. Wo die Umsetzung später
abweicht, ist dieses Dokument nachzuziehen — nicht stillschweigend zu ignorieren.

## 1. In drei Sätzen

rigitup macht aus einem vorhandenen uv-, Next- oder Turborepo ein reproduzierbar
konfiguriertes GitHub-Repository mit getesteter CI/CD — Dateien und
GitHub-Einstellungen in einem Durchlauf.

Es generiert pro Projektform nur die Jobs, die diese Form auch braucht: Ein
uv-Projekt führt niemals eine Node- oder Turbo-Action aus.

Was rigitup nicht selbst tun kann, sagt es präzise, mit dem nächsten Schritt im
Klartext, statt es zu verschweigen oder zu simulieren.

## 2. Der vollständige Ablauf am Beispiel uv

### 2.1 Einrichten

```console
$ cd ~/Coding/example-api
$ rigitup init

  rigitup 1.0.0 · Workflows v1.4.0 (a1b2c3d)

  Repository   leonweimann/example-api
  Projektform  uv   pyproject.toml, uv.lock, kein package.json

? Anwendungsname                       api
? Port                                 8000
? Health-Pfad                          /health
? Container nach GHCR veröffentlichen  Ja
? Releases mit signierten Tags         Ja
? Cosign-Signaturen                    Ja
? Deployment                           Dokploy, zunächst deaktiviert
? Dokploy-Basis-URL                    https://deploy.example.com
? Compose-ID                           k3n8fj2
? Öffentliche URL für api              https://api.example.com

  Dateien im Arbeitsbaum
    +  rigitup.yaml
    +  justfile
    +  .github/workflows/ci.yaml             42 Zeilen
    +  .github/workflows/metadata.yaml       18 Zeilen
    +  .github/workflows/version-bump.yaml   21 Zeilen
    +  .github/release.yaml
    +  .github/dependabot.yaml

  GitHub · leonweimann/example-api
    +  Label        feature · performance · fix · revert · documentation
                    tooling · maintenance · dependencies
                    ignore-for-release · deployment
    ~  Merge        nur Squash · Auto-Merge an · Branch nach Merge löschen
                    Squash-Titel = PR-Titel · Squash-Body leer
    ~  Actions      Standardberechtigung read-only
                    Actions dürfen keine Pull Requests freigeben
    +  Variable     BOT_CLIENT_ID · BOT_LOGIN
                    TAG_SIGNER_LOGIN · TAG_SIGNER_NAME · TAG_SIGNER_EMAIL
                    IMAGE_BUILD_POLICY=release · COSIGN_ENABLED=true
                    PRODUCTION_DEPLOY_ENABLED=false
    +  Environment  production · nur geschützte Branches
                    DOKPLOY_BASE_URL · DOKPLOY_COMPOSE_ID · PRODUCTION_API_URL

  Übersprungen
    –  Branch-Ruleset       "CI OK" ist GitHub noch nicht bekannt
    –  Tag-Ruleset          dito
    –  Immutable Releases   dito
       → nach dem ersten grünen CI-Lauf erneut `rigitup apply`

  Bleibt für dich
    !  GitHub App anlegen und auf dieses Repository installieren
         https://github.com/settings/apps/new
         Contents, Issues, Pull requests, Workflows — je read/write
    !  Secret BOT_PRIVATE_KEY
         gh secret set BOT_PRIVATE_KEY < app-private-key.pem
    !  GPG-Signaturschlüssel erzeugen und im GitHub-Konto registrieren
    !  Secret TAG_GPG_PRIVATE_KEY und TAG_GPG_PASSPHRASE
    !  Secret DOKPLOY_API_KEY im Environment production

  Unangetastet
    ·  9 Label, die rigitup nicht kennt   (labels.exclusive: false)

? Anwenden (y/N) › y

  ✓ 7 Dateien geschrieben
  ✓ 10 Label · Merge-Settings · Actions-Permissions · 8 Variablen
  ✓ Environment production

  Weiter:
    git switch -c ci/rigitup && git add . && git commit && git push
    gh pr create   — nach grünem CI:  rigitup apply
```

### 2.2 Nach dem Bootstrap-PR

```console
$ rigitup apply

  Repository   leonweimann/example-api
  Workflows    v1.4.0 (a1b2c3d) — aktuell

    +  Branch-Ruleset  ~DEFAULT_BRANCH
         kein Bypass · keine Löschung · kein Force-Push
         lineare Historie · signierte Commits · Pull Request erforderlich
         nur Squash · 0 Freigaben · Konversationen aufgelöst
         erforderlich: CI OK · Issue and PR metadata
         nicht erforderlich: Branch aktuell mit main
    +  Tag-Ruleset     refs/tags/v*
         Erstellen erlaubt · Ändern, Löschen, Force-Push blockiert
    ~  Immutable Releases   aus → an

? Anwenden (y/N) › y
  ✓ 3 Änderungen

$ rigitup audit
  ✓ Alles wie konfiguriert · 9 unbekannte Label ignoriert
```

### 2.3 Alltag

```console
$ just release patch          # ruft gh direkt, nicht rigitup
  → version-bump.yaml ausgelöst · Release-PR wird von der App geöffnet

$ rigitup audit               # nach einer Woche, gegen Klick-Drift
  ✗ Actions-Permissions
      default_workflow_permissions   write   erwartet: read
  ✗ Branch-Ruleset
      erforderliche Checks   CI OK   erwartet: CI OK, Issue and PR metadata
  2 Abweichungen · `rigitup apply` korrigiert sie
```

### 2.4 Upgrade

Kein eigenes Kommando. Die Workflow-Version steckt im Binary, der gepinnte SHA
folgt daraus:

```console
$ brew upgrade rigitup
$ rigitup plan

  rigitup 1.2.0 · Workflows v1.6.0 (f9e8d7c)

  Dateien
    ~  .github/workflows/ci.yaml
         uses: …/uv-ci.yaml@a1b2c3d  →  @f9e8d7c    (v1.4.0 → v1.6.0)
    ~  .github/workflows/release.yaml
         uses: …/release.yaml@a1b2c3d  →  @f9e8d7c

  GitHub
    ~  Branch-Ruleset
         + erforderlich: Dependency review        (neu in v1.6.0)

  Änderungen in v1.5.0 und v1.6.0
    · uv-Cache berücksichtigt jetzt auch .python-version
    · Dependency review als erforderlicher Check

$ rigitup apply && git commit -am "ci: workflows auf v1.6.0" && git push
```

## 3. Die anderen beiden Formen

Der Ablauf ist identisch. Es unterscheiden sich nur die Fragen und das, was
entsteht.

### `next`

Erkannt an `package.json` mit `next`-Abhängigkeit, `pnpm-lock.yaml`, ohne
`pnpm-workspace.yaml`. Zusätzliche Fragen nach Node- und pnpm-Version. Der
CI-Aufrufer zieht `next-ci.yaml`: pnpm-Store-Cache, Lint, Typecheck, Test,
Build. Kein uv, kein Turbo.

### `turbo`

Erkannt an `pnpm-workspace.yaml` und `turbo.json`. rigitup listet die gefundenen
Workspaces samt erkannter Form und fragt, welche davon deploybar sind:

```console
  Workspaces
    apps/web     next     ✓ deploybar   Port 3000
    apps/docs    next     ✓ deploybar   Port 3001
    apps/api     uv       ✓ deploybar   Port 8000
    packages/ui  next     – Bibliothek

? Deploybare Anwendungen  › web, docs, api
```

Nur diese drei landen in Docker-Matrix, Release-Manifest und Deployment. `ui`
wird gebaut und getestet, aber nie containerisiert. Der Aufrufer zieht
`turbo-ci.yaml` mit Turbo-Cache und beiden Toolchains.

## 4. Kommandofläche

| Kommando                 | Wirkung                                            |
| ------------------------ | -------------------------------------------------- |
| `rigitup init`           | interaktiv einrichten; schreibt `rigitup.yaml`, dann `apply` |
| `rigitup plan`           | zeigt Dateien- und GitHub-Diff; verändert nichts    |
| `rigitup apply`          | wendet an, nach Bestätigung                        |
| `rigitup audit`          | Ist gegen Soll; Exit-Code ≠ 0 bei Abweichung       |
| `rigitup release <part>` | Alias für den `gh`-Aufruf unten                    |

Kein `update`: Ein Upgrade ist ein neueres Binary plus `plan` und `apply`. Kein
`finalize`: Das ist ein zweites `apply`. Kein `install`: Das ist `init`.
Kein `detect` als eigenes Kommando: Erkennung ist der erste Schritt von `init`.

### rigitup ist keine Projektabhängigkeit

Ein eingerichtetes Repository darf **nicht** rigitup brauchen, um betrieben zu
werden. Wer nur releasen will, soll nichts installieren müssen.

Das generierte `justfile` liefert deshalb die einheitliche Oberfläche über alle
drei Profile, ruft aber `gh` direkt auf — und `gh` ist ohnehin Voraussetzung des
gesamten Setups:

```make
release part="patch":
    gh workflow run version-bump.yaml --ref main -f part={{part}}
```

`just release patch` heißt damit in jedem Profil gleich, egal ob dahinter uv,
pnpm oder Turbo steckt. Die Vereinheitlichung entsteht beim Generieren, nicht
zur Laufzeit.

`rigitup release <part>` existiert als Alias für dieselbe Wirkung — bequem für
den, der rigitup ohnehin installiert hat, aber von keinem Repository
vorausgesetzt. Sobald es echte Vorprüfungen leistet, die `gh` nicht kann — kein
offener Release-PR, Manifeste synchron, sauberer Arbeitsbaum, korrekter Branch —
kann das `justfile`-Target darauf umgestellt werden. Erst dann hat es die
Abhängigkeit verdient.

## 5. Fernziel: rigitup in der Pipeline

Die Shell-Skripte des Playgrounds — Smoke-Test, Release-Klassifizierung,
Versionsauflösung, Digest-Sammlung, Tag-Signierung, Dokploy-Deployment — werden
schrittweise zu rigitup-Unterkommandos:

```yaml
- run: rigitup ci smoke-test ghcr.io/${{ github.repository }}/api@${{ steps.build.outputs.digest }}
- run: rigitup release classify --sha "$GITHUB_SHA"
- run: rigitup deploy dokploy --manifest release-manifest.json
```

Der Gewinn ist nicht Eleganz, sondern Testbarkeit: 1.600 Zeilen Shell, die heute
nur über ausgeführte Workflows und ein Mock-Skript geprüft werden können, werden
zu Go mit Tabellentests. Und derselbe Code läuft lokal:

```console
$ rigitup deploy dokploy --manifest release-manifest.json --dry-run
```

Das ist ausdrücklich ein Fernziel, kein Bestandteil der ersten drei Increments.
Es prägt aber jetzt schon eine Entscheidung: Die Reusable Workflows werden so
geschnitten, dass ein Schritt durch einen `rigitup`-Aufruf ersetzt werden kann,
ohne den Workflow umzubauen.

Voraussetzung dafür ist ein Release-Binary — rigitup muss sich also irgendwann
selbst einrichten. Das ist ein guter Lackmustest, kein Zirkelschluss.

Das widerspricht Abschnitt 4 nicht. Eine Abhängigkeit, die eine Setup-Action
automatisch auflöst und auf eine Version pinnt, ist etwas anderes als eine, die
jeder Entwickler auf seinem Rechner installieren muss. Die Grenze bleibt: **kein
Arbeitsschritt am lokalen Rechner setzt rigitup voraus.**

## 6. Grenzen

rigitup tut diese Dinge **nie**, auch nicht auf Wunsch:

- direkt auf den Default-Branch pushen
- den Default-Branch ändern
- eine GitHub App anlegen oder installieren
- einen GPG-Schlüssel erzeugen oder in einem GitHub-Konto registrieren
- Secret-Werte lesen, ausgeben oder als Prozessargument übergeben
- Rulesets aktivieren, bevor die erforderlichen Checks GitHub bekannt sind
- eine Organisationsrichtlinie umgehen
- eine unbekannte Ressource löschen, solange `exclusive: false` gilt
- ein Repository anlegen oder Anwendungscode erzeugen

Nicht unterstützt: Windows · GitHub Enterprise Server · npm, Yarn, Bun · andere
CI-Anbieter · andere Registries als GHCR · andere Deployment-Provider als
Dokploy · beliebige Projektstrukturen jenseits der drei Formen.

## 7. Invarianten

Jedes Increment wird gegen diese Aussagen geprüft. Eine verletzte Invariante ist
ein Fehler, keine Abwägung.

1. **Profilreinheit** — Ein generierter Workflow enthält keinen Job für eine
   Toolchain, die das Projekt nicht verwendet. Kein `if`, das immer
   überspringt: Der Job existiert schlicht nicht.
2. **Idempotenz** — Zwei aufeinanderfolgende `apply` ohne Fremdänderung: Der
   zweite erzeugt einen leeren Plan.
3. **Read-only bleibt read-only** — `plan` und `audit` senden keine
   schreibende Anfrage. Prüfbar, weil der Fake-Transport im Test jede
   Schreiboperation als Testfehler wertet.
4. **Plan gleich Apply** — Was `apply` tut, hat `plan` vorher genau so gezeigt.
   Garantiert dadurch, dass beide denselben Code aufrufen.
5. **Secret-Dichtheit** — Kein Secret-Wert erscheint in `argv`, stdout, stderr
   oder einer Fehlermeldung.
6. **Reihenfolgesicherheit** — Ein Ruleset wird nie aktiv, bevor die von ihm
   geforderten Checks existieren.
7. **Reproduzierbarkeit** — Dieselbe rigitup-Version mit derselben
   `rigitup.yaml` erzeugt in zwei Repositories denselben Zustand.
8. **Ehrlichkeit über Grenzen** — Was rigitup nicht kann, erscheint als
   benannter Schritt mit ausführbarer Anweisung, nie als stiller Erfolg.
9. **Kein Datenverlust ohne Zustimmung** — Löschungen werden im Plan gesondert
   ausgewiesen und einzeln bestätigt.

## 8. Weg dorthin

| Increment | Liefert                                                     | Vom Zielbild erreicht      |
| --------- | ----------------------------------------------------------- | -------------------------- |
| Phase 0   | uv-Referenz von Hand, grün, im Workflow-Repository          | —                          |
| 1         | `init`, `plan`, `apply`, `audit`, `release` für `uv`        | Abschnitt 2 vollständig    |
| 2         | Profil `next`                                                | Abschnitt 3, erster Teil   |
| 3         | Profil `turbo` inklusive Workspace-Erkennung                | Abschnitt 3, zweiter Teil  |
| später    | Release-Binary, `audit --json` in CI                        | Abschnitt 5, Voraussetzung |
| später    | Shell-Skripte als `rigitup`-Unterkommandos                  | Abschnitt 5                |
| später    | `init --inline` als Eject aus den Reusable Workflows        | —                          |

Increment 1 ist damit nicht ein Zwischenschritt, sondern Abschnitt 2 dieses
Dokuments in lauffähig. Increment 2 und 3 fügen Profile hinzu, ohne die
Mechanik anzufassen — wenn sie es doch tun müssen, war der Schnitt falsch.
