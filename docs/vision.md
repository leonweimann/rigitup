# rigitup — Zielbild

Dieses Dokument beschreibt rigitup im fertigen Zustand. Es dient drei Zwecken:
Jede Änderung wird dagegen validiert, neue Arbeit muss ihre Grundlagen nicht neu
verhandeln, und das Werkzeug bleibt greifbar beschrieben statt nur implementiert.

Die Sitzungen sind erfunden, aber realistisch gemeint. Wo die Umsetzung
abweicht, ist dieses Dokument nachzuziehen — nicht stillschweigend zu ignorieren.

Es beschreibt das Ziel, nicht den Weg dorthin. Reihenfolge und Zuschnitt der
Umsetzung stehen in den Specs unter `docs/superpowers/specs/`, weil sie sich
während der Entwicklung ändern.

## 1. In drei Sätzen

rigitup macht aus einem vorhandenen uv-, Next- oder Turborepo ein reproduzierbar
konfiguriertes GitHub-Repository mit getesteter CI/CD — Dateien und
GitHub-Einstellungen in einem geführten, zweiphasigen Ablauf.

Es generiert pro Projektform nur die Jobs, die diese Form auch braucht: In einem
uv-Projekt läuft kein Node-Setup, kein pnpm und kein Turbo.

Was rigitup nicht selbst tun kann, sagt es präzise, mit dem nächsten Schritt im
Klartext, statt es zu verschweigen oder zu simulieren.

## 2. Der vollständige Ablauf am Beispiel uv

### 2.1 Einrichten

```console
$ cd ~/Coding/example-api
$ rigitup init

  rigitup 1.0.0 · leonweimann/rigitup-workflows v1.4.0 (a1b2c3d)

  Repository   leonweimann/example-api
  Projektform  uv   pyproject.toml, uv.lock, kein package.json

? Anwendungsname                       api
? Port                                 8000
? Health-Pfad                          /health
? Container nach GHCR veröffentlichen  Ja
? Releases                             Ja
? Release-Auslöser                     lokal — `just release patch`
? Git-Tags signieren                   Nein   (Images signiert Cosign)
? Cosign-Signaturen                    Ja
? Deployment                           Dokploy, zunächst deaktiviert
? Dokploy-Basis-URL                    https://deploy.example.com
? Compose-ID                           k3n8fj2
? Öffentliche URL für api              https://api.example.com

  Dateien im Arbeitsbaum
    +  rigitup.yaml
    +  justfile
    +  scripts/release.sh                    58 Zeilen
    +  .github/workflows/ci.yaml             42 Zeilen
    +  .github/workflows/metadata.yaml       18 Zeilen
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
                    Actions müssen auf volle Commit-SHAs gepinnt sein
    +  Variable     IMAGE_BUILD_POLICY=release · COSIGN_ENABLED=true
                    PRODUCTION_DEPLOY_ENABLED=false
    +  Environment  production · nur geschützte Branches
                    DOKPLOY_BASE_URL · DOKPLOY_COMPOSE_ID · PRODUCTION_API_URL
    +  Tag-Ruleset  refs/tags/v* · Ändern, Löschen, Force-Push blockiert
    ~  Immutable Releases   aus → an

  Übersprungen
    –  Branch-Ruleset   "CI OK" ist GitHub noch nicht bekannt
       → nach dem ersten grünen CI-Lauf erneut `rigitup apply`

  Bleibt für dich
    !  Lokale Commit-Signierung einrichten
         das Branch-Ruleset verlangt signierte Commits
         git config --get gpg.format  →  nicht gesetzt
    !  Secret DOKPLOY_API_KEY im Environment production
         erst nötig, bevor du Deployment einschaltest

  Unangetastet
    ·  9 Label, die rigitup nicht kennt   (labels.exclusive: false)
    ·  Dockerfile · compose.dokploy.yaml   vorhanden, gehören dir

? Anwenden (y/N) › y

  ✓ 7 Dateien geschrieben
  ✓ 10 Label · Merge-Settings · Actions-Permissions · 3 Variablen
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

? Anwenden (y/N) › y
  ✓ 1 Änderung

$ rigitup audit
  ✓ Alles wie konfiguriert · 9 unbekannte Label ignoriert
```

### 2.3 Alltag

```console
$ just release patch          # ruft scripts/release.sh, nicht rigitup

  Vorprüfung   Arbeitsbaum sauber · main == origin/main · kein offener Release-PR
               Testsignatur erfolgreich (ssh)
  Version      0.4.2 → 0.4.3   pyproject.toml · uv.lock
  Commit       release(patch): v0.4.3          signiert mit deinem Schlüssel
  Branch       release/v0.4.3 gepusht
  PR #47       release(patch): v0.4.3   Label: deployment   Auto-Merge aktiv

  → CI läuft · nach Grün merged GitHub squash und main CI released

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
         uses: …/release.yaml@a1b2c3d  →  @f9e8d7c
    ~  .github/workflows/metadata.yaml
         uses: …/metadata.yaml@a1b2c3d  →  @f9e8d7c

  GitHub
    –  Branch-Ruleset  übersprungen
         + erforderlich: Dependency review   (neu in v1.6.0)
         "Dependency review" ist GitHub noch nicht bekannt
         → nach dem ersten grünen Lauf mit den neuen Workflows erneut `apply`

  Änderungen in v1.5.0 und v1.6.0
    · uv-Cache berücksichtigt jetzt auch .python-version
    · Dependency review als erforderlicher Check

$ rigitup apply
$ git switch -c ci/workflows-v1.6.0
$ git commit -am "ci: workflows auf v1.6.0" && git push -u origin HEAD
$ gh pr create        # nach grünem CI mergen, dann:
$ rigitup apply       # zieht den neuen Required Check nach
```

Das Upgrade folgt derselben Zweiphasigkeit wie die Einrichtung, und aus
demselben Grund: Ein neuer erforderlicher Check kann erst gefordert werden, wenn
GitHub seinen Namen kennt. Und weil das Branch-Ruleset einen Pull Request
verlangt, geht auch das Upgrade über einen — rigitup pusht nie auf `main`.

### 2.5 Deployment scharfschalten

Einmalig, bewusst getrennt vom Rest: Das erste Deployment hat keinen
verifizierten Vorgängerstand, auf den es zurückrollen könnte.

```console
$ gh secret set DOKPLOY_API_KEY --env production
$ gh workflow run deploy.yaml --ref main -f version=… -f tag=… -f sha=…
```

Ein manueller Aufruf des Deploy-Workflows ist per Konstruktion **immer** ein
Trockenlauf. Er prüft Release-Identität, Digests, Signaturen, API-Zugang,
Compose-Quelle, öffentliche Endpunkte und das Rendering — und fasst Dokploy
nicht an.

```console
$ $EDITOR rigitup.yaml        # deployment.enabled: true
$ rigitup plan

  GitHub
    ~  Variable  PRODUCTION_DEPLOY_ENABLED   false → true

  Bleibt für dich
    ✓  Secret DOKPLOY_API_KEY im Environment production   vorhanden

$ rigitup apply
$ just release patch
```

Ab hier deployt jedes stabile Release automatisch mit exakten Digests und rollt
bei fehlgeschlagenem Health-Check auf den verifizierten Vorstand zurück. Der
Killswitch bleibt eine Variable — ihn umzulegen ist wieder eine Änderung an
`rigitup.yaml`, kein Klick im Web-UI, sonst meldet `audit` beim nächsten Lauf
eine Abweichung.

## 3. Die Konfiguration

`rigitup.yaml` ist das einzige Artefakt, das du selbst bearbeitest. Sie bleibt
kurz, weil sie nur Projektspezifisches enthält:

```yaml
apiVersion: rigitup.dev/v1alpha1
kind: Installation

repository: leonweimann/example-api
defaultBranch: main
profile: uv

release:
  enabled: true
  trigger: local # local | github-app
  signTags: false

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

**Was hier bewusst fehlt:** die zehn Label-Namen, die Ruleset-Regeln, die
Actions-Berechtigungen, die Merge-Einstellungen. All das folgt aus der Meinung
des Werkzeugs und steckt im Binary. Stünde es in der Datei, wäre jedes Upgrade
ein Umschreiben einer Datei, die dir gehört — mit Konflikten in deinen eigenen
Anpassungen. So bleibt die Datei bei rund 25 statt 150 Zeilen, und ein Upgrade
ist: neue Version installieren, `rigitup plan`, Diff lesen, `apply`.

Ebenfalls nicht enthalten: **Secrets**, weder Werte noch Namen. Welche nötig
sind, leitet rigitup aus dieser Konfiguration ab. Eine Liste, deren Pflege man
vergessen kann, gibt es damit nicht.

### Kein Workflow liest sie

Zur Laufzeit stehen die projektspezifischen Werte woanders: im `with:`-Block der
Aufrufer und in den Repository-Variablen. `rigitup.yaml` ist ausschließlich
Eingabe für rigitup selbst. Das Repository läuft ohne sie weiter — sie zu
löschen bricht keine Pipeline.

Was dabei verloren geht: `plan`, `apply` und `audit`. Damit entfallen der
Upgrade-Weg, die Drift-Erkennung und das Nachziehen des Branch-Rulesets nach dem
Bootstrap-PR. Ein erneutes `rigitup init` würde alles neu fragen.

**Warum rigitup sie nicht rekonstruieren kann**, obwohl die Werte scheinbar im
Repository stehen: Man würde das *Ergebnis* lesen, um die *Absicht* zu
bestimmen. Ändert jemand im Aufrufer den Port von 8000 auf 8080, schlösse
rigitup daraus, 8080 sei gewollt — und `audit` meldete nie wieder eine
Abweichung. Genau die Abweichung, die es finden soll, würde zur neuen Wahrheit.
Die Absicht muss deshalb in einer eigenen Datei stehen, die niemand als
Nebenprodukt verändert.

## 4. Die anderen beiden Formen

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
wird gebaut und getestet, aber nie containerisiert.

Der Aufrufer zieht **keinen Sammel-Workflow**, sondern pro vorhandener Toolchain
einen reinen: `turbo-node.yaml` für den pnpm-Teil, `turbo-uv.yaml` für den
Python-Teil. Ein Turborepo ohne uv-Workspace bekommt den zweiten Job gar nicht
erst — das ist Invariante 1 auf Aufruferebene.

**Die Workspace-Erkennung folgt eigenen Regeln.** Die Wurzelerkennung „`uv`
heißt: kein `package.json`" gilt hier nicht: Ein uv-Workspace in einem Turborepo
trägt in aller Regel einen dünnen `package.json`-Wrapper, damit Turbo seine
Tasks im selben Graphen einplanen kann. Auf Workspace-Ebene entscheidet
deshalb, ob `pyproject.toml` und `uv.lock` vorhanden sind, und ob die
`package.json` nur Skripte enthält, die an `uv run` delegieren.

## 5. Kommandofläche

| Kommando                 | Wirkung                                            |
| ------------------------ | -------------------------------------------------- |
| `rigitup init`           | interaktiv einrichten; schreibt `rigitup.yaml`, dann `apply` |
| `rigitup plan`           | zeigt Dateien- und GitHub-Diff; verändert nichts    |
| `rigitup apply`          | wendet an, nach Bestätigung                        |
| `rigitup audit`          | Ist gegen Soll; Exit-Code ≠ 0 bei Abweichung       |
| `rigitup release <part>` | validiert, dann `exec scripts/release.sh <part>`    |

Kein `update`: Ein Upgrade ist ein neueres Binary plus `plan` und `apply`. Kein
`finalize`: Das ist ein zweites `apply`. Kein `install`: Das ist `init`.
Kein `detect` als eigenes Kommando: Erkennung ist der erste Schritt von `init`.

### rigitup ist keine Projektabhängigkeit

Ein eingerichtetes Repository darf **nicht** rigitup brauchen, um betrieben zu
werden. Wer nur releasen will, soll nichts installieren müssen.

Das generierte `justfile` liefert deshalb die einheitliche Oberfläche über alle
drei Profile, ruft aber ein ebenfalls generiertes Skript auf. Dessen
Voraussetzungen sind `just`, `git`, `gh` und die Projekt-Toolchain, die ein
Entwickler-Checkout ohnehin hat — im uv-Profil also `uv`, weil der Versionsbump
`pyproject.toml` **und** `uv.lock` anfassen muss:

```make
release part="patch":
    scripts/release.sh {{part}}
```

`just release patch` heißt damit in jedem Profil gleich, egal ob dahinter uv,
pnpm oder Turbo steckt. Die Vereinheitlichung entsteht beim Generieren, nicht
zur Laufzeit.

`rigitup release <part>` findet die Repository-Wurzel, validiert Konfiguration
und Argument und führt dann dasselbe Skript aus. Es ist ein zweiter Zugang, keine
zweite Implementierung — die beiden können nicht auseinanderlaufen, weil es nur
eine gibt.

## 6. Der Release-Pfad

Im Standardfall gibt es **keine GitHub App**. `scripts/release.sh` läuft auf
deinem Rechner: Version in den Manifesten anheben, Commit mit deiner eigenen
Git-Signatur versehen — GPG, SSH oder S/MIME, je nach lokaler Konfiguration —,
Branch pushen, Pull Request öffnen, Auto-Merge aktivieren. Danach übernimmt CI
wie bei jedem anderen Pull Request.

Der Grund für diesen Zuschnitt: Ein Pull Request, den `GITHUB_TOKEN` erstellt,
führt nicht zu einem Lauf, der von selbst durchläuft — er entsteht entweder gar
nicht oder nur freigabepflichtig. In beiden Fällen wird `CI OK` ohne
menschlichen Klick nicht grün und Auto-Merge zündet nie.
Deshalb braucht die PR-Erstellung eine Identität, die keine Actions-Identität
ist: entweder du selbst oder eine GitHub App. Alles Übrige — Tag
pushen, Release anlegen, Notes schreiben — kommt mit `GITHUB_TOKEN` aus.

Was der lokale Weg gewinnt: keine App, kein privater Schlüssel in irgendeinem
Repository, drei Konfigurationswerte weniger, und die Signaturpflicht bekommt
ihren Sinn zurück, weil der Release-Commit deine Signatur trägt statt der eines
Bots.

Was er kostet: Ein Release braucht einen Checkout und die lokale Toolchain. Und
die Klassifizierung des Release-Commits verliert ihren Identitätsanker — sie
kann nicht mehr „der Bot hat ihn erstellt" prüfen, sondern nur noch, dass Inhalt
und Form stimmen: Branch `release/vX.Y.Z`, exakter Titel, `deployment`-Label,
ausschließlich Manifest- und Lockdateien geändert, Versionen konsistent. Die
Aussage wird schwächer: „mechanisch korrekt" statt „unberührt".

**Die App bleibt als Option**, für Repositories, die freihändige Releases aus
der GitHub-Oberfläche brauchen oder mehrere Beitragende haben. Dann gilt der
Identitätsanker wieder, und es kommt eine `version-bump.yaml` samt
`BOT_CLIENT_ID`, `BOT_LOGIN` und `BOT_PRIVATE_KEY` hinzu. Die Wahl steht in
`rigitup.yaml` und ist keine Kommandozeilenoption, weil `audit` sie kennen muss.

Wer die App wählt, muss ihren Radius kennen: Der private Schlüssel gilt für
**alle** Installationen dieser App. Ein kompromittierter Workflow in einem
Repository erreicht damit jedes andere, auf dem sie installiert ist. Die
App-Grenze ist deshalb eine Vertrauensgrenze und eine bewusste Entscheidung —
nicht „eine pro Account, weil es bequem ist".

### Tag-Signatur

Standardmäßig **nicht**. Der annotierte Tag entsteht in beiden Release-Pfaden in
CI — er muss auf den Squash-Merge-Commit zeigen, den es beim Öffnen des Pull
Requests noch nicht gibt, also kann er nicht lokal entstehen. Ihn zu signieren
verlangt einen GPG-Signierschlüssel als Repository-Secret, den eingecheckten
öffentlichen Schlüssel und die Überwachung seines Ablaufdatums.

Was auch ohne Signatur bleibt: Das Tag-Ruleset blockiert Änderung, Löschung und
Force-Push. Releases sind unveränderlich. Und Cosign signiert weiterhin die
Image-Digests — keyless über OIDC, ganz ohne gespeichertes Geheimnis. Signiert
ist damit das, was tatsächlich deployt wird; unsigniert bleibt nur die
Git-Referenz darauf.

**Zuschaltbar in `rigitup.yaml`**, für Repositories, deren Konsumenten die
Herkunft der Git-Historie unabhängig prüfen wollen. Dann gilt wieder die
Konstruktion aus dem Playground: öffentlicher Schlüssel im Repository,
Signierschlüssel als Secret, und CI verifiziert die Signatur sowohl über GitHub
als auch selbst gegen den eingecheckten Schlüssel. Der Vertrauensanker liegt
dann im Code-Review — ein Schlüsselwechsel braucht einen Pull Request.

## 7. Hypothese: rigitup in der Pipeline

Dieser Abschnitt beschreibt eine Richtung, kein zugesagtes Ziel. Er wird erst
umgesetzt, wenn die betroffenen Shell-Skripte stabil sind **und** sich zeigen
lässt, dass eine Go-Fassung Wartung spart statt nur Code zu verschieben.

Die Shell-Skripte aus `leonweimann/github-actions-playground`, dem
Referenz-Repository, aus dem die Workflows stammen — Smoke-Test,
Release-Klassifizierung,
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

Es prägt jetzt schon eine Entscheidung, die nichts kostet: Die Reusable
Workflows werden so geschnitten, dass ein Schritt später durch einen
`rigitup`-Aufruf ersetzt werden könnte, ohne den Workflow umzubauen.

Voraussetzung dafür ist ein Release-Binary. rigitup kann sich dafür nicht selbst
einrichten — es ist ein Go-Repository, und eine Go-Projektform gibt es nicht.
Sein eigenes Repository bekommt eine Release-Pipeline nach denselben Prinzipien,
aber von Hand geschrieben. Dasselbe gilt für `rigitup-workflows`, das aus YAML
und Shell besteht.

Das widerspricht Abschnitt 5 („rigitup ist keine Projektabhängigkeit") nicht.
Eine Abhängigkeit, die eine Setup-Action
automatisch auflöst und auf eine Version pinnt, ist etwas anderes als eine, die
jeder Entwickler auf seinem Rechner installieren muss. Die Grenze bleibt: **kein
Arbeitsschritt am lokalen Rechner setzt rigitup voraus.**

## 8. Grenzen

rigitup tut diese Dinge **nie**, auch nicht auf Wunsch:

- direkt auf den Default-Branch pushen
- den Default-Branch ändern
- eine Datei überschreiben, die es nicht selbst erzeugt hat
- ein Dockerfile, eine Compose-Datei oder Anwendungscode verwalten
- eine GitHub App anlegen oder installieren
- einen Signierschlüssel erzeugen, konfigurieren oder in einem GitHub-Konto
  registrieren
- Secret-Werte lesen, ausgeben oder als Prozessargument übergeben
- Rulesets aktivieren, bevor die erforderlichen Checks GitHub bekannt sind
- eine Einstellung überschreiben, die der Owner erzwingt
- eine unbekannte Ressource löschen, solange `exclusive: false` gilt
- ein Repository anlegen

Nicht unterstützt: Windows · GitHub Enterprise Server · npm, Yarn, Bun · andere
CI-Anbieter · andere Registries als GHCR · andere Deployment-Provider als
Dokploy · beliebige Projektstrukturen jenseits der drei Formen.

## 9. Invarianten

Jedes Increment wird gegen diese Aussagen geprüft. Eine verletzte Invariante ist
ein Fehler, keine Abwägung.

1. **Profilreinheit** — Kein Toolchain-Schritt läuft für eine Toolchain, die das
   Projekt nicht verwendet, und kein Job existiert nur, um dauerhaft
   übersprungen zu werden. Hergestellt wird das im **generierten Aufrufer**: Er
   deklariert nur die Jobs, die der erkannte Workspace-Mix braucht, und
   referenziert toolchain-reine Reusable Workflows. Ein Reusable Workflow kann
   Jobs nur per `if` abschalten, nicht weglassen — deshalb darf es keinen
   Sammel-Workflow geben, der beide Toolchains enthält und zur Laufzeit wählt.
   Gemeint sind Schritte wie `setup-node`, `setup-uv` oder `pnpm install`; dass
   `actions/checkout` intern auf Node läuft, ist davon unberührt.
2. **Idempotenz** — Zwei aufeinanderfolgende `apply` ohne Fremdänderung: Der
   zweite erzeugt einen leeren Plan.
3. **Read-only bleibt read-only** — `plan` und `audit` senden keine
   schreibende Anfrage. Prüfbar, weil der Fake-Transport im Test jede
   Schreiboperation als Testfehler wertet.
4. **Plan gleich Apply** — Was `apply` tut, hat `plan` vorher genau so gezeigt.
   Dass beide denselben Code aufrufen, genügt dafür nicht: Zwischen Anzeige und
   Ausführung kann sich der Istzustand ändern. Deshalb liest `apply` jede
   Ressource unmittelbar vor ihrem Schreibzugriff erneut und bricht ab, wenn sie
   nicht mehr dem Stand entspricht, auf dem der Plan beruhte. Das verkleinert
   das Fenster, schließt es ohne bedingte Mutation aber nicht — deshalb wird
   nach dem Schreiben erneut gelesen und gegen das Soll geprüft.
5. **Kein Teilzustand ohne Bericht** — `apply` ist keine Transaktion. Bricht es
   ab, nennt es angewendet, fehlgeschlagen und offen — und ein erneutes `apply`
   setzt sauber fort.
6. **Dateibesitz** — rigitup ändert nur Dateien, die es selbst erzeugt hat,
   erkennbar an einer Markerzeile. Eine fremde Datei am selben Pfad wird im Plan
   als Konflikt ausgewiesen und übersprungen. Sie zu übernehmen ist ein eigener,
   benannter Vorgang pro Datei (`--adopt <pfad>`) und ersetzt sie dann
   vollständig — es gibt keinen Merge und keinen Sammelweg.
7. **Secret-Dichtheit** — Kein Secret-Wert erscheint in `argv`, stdout, stderr
   oder einer Fehlermeldung.
8. **Reihenfolgesicherheit** — Ein Ruleset wird nie aktiv, bevor die von ihm
   geforderten Checks existieren.
9. **Der Release-PR ist mergebar, ohne dass jemand eine Regel lockert** —
   Signaturpflicht, Squash-only und Auto-Merge müssen zusammen funktionieren,
   für Pull Requests von Menschen wie von Bots. Wie genau das zusammenspielt,
   ist nur empirisch feststellbar und in Phase 0 zu belegen; das
   Referenz-Repository tut es nachweislich für alle drei Autorenarten.
10. **Reproduzierbarkeit** — Dieselbe rigitup-Version erzeugt aus gleichartigen
    Konfigurationen denselben verwalteten Sollzustand. Ausgenommen sind
    Repository-Identität, vom Owner erzwungene Einstellungen und servergenerierte
    Felder wie IDs und Zeitstempel.
11. **Keine fremde Automatisierung wird abgeschaltet** — Bevor rigitup
    SHA-Pinning erzwingt oder die Standardberechtigung senkt, prüft es die
    vorhandenen Workflows und meldet, welche dadurch brechen würden.
12. **Ehrlichkeit über Grenzen** — Was rigitup nicht kann, erscheint als
    benannter Schritt mit ausführbarer Anweisung, nie als stiller Erfolg.
13. **Kein Datenverlust ohne Zustimmung** — Löschungen werden im Plan gesondert
    ausgewiesen und einzeln bestätigt.

