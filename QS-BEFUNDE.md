# QS-Befunde: Mögliche Falschaussagen in Folien und Code

**Stand:** 2. Dezember 2026 (Commit `fdfd0ce`)

Bei einer Qualitätssicherung aller Folien (`docs/**/*.slide`) und des dort eingebundenen Codes sind die folgenden Stellen aufgefallen. Sie sind fachlich falsch, veraltet oder irreführend. Schreibfehler und kosmetische Code-Mängel sind schon behoben (siehe unten). Die Punkte hier sind bewusst **nicht** geändert und für eine künftige Überarbeitung der Vorlesung gedacht.

Zeilennummern beziehen sich auf den genannten Commit. Das Zitat in jeder Zeile hilft beim Wiederfinden, falls sich die Zeilen verschieben.

**Einstufung:**
- **sicher**: nachweislich falsch, teils nachgeprüft
- **veraltet**: 2019 richtig, inzwischen überholt
- **irreführend**: vereinfacht bis falsch
- **unsicher**: prüfen

---

## 1.0 About

- **Z. 31–55, Vorlesungsliste** (*sicher*): Die Liste passt nicht zu den vorhandenen Kapiteln. Die Folien sind 4 = Parser, 5 = FP, 6 = Concurrency, 7 = Raft, 8 = Systems, 9 = Modules; „Lecture 10 – Microservices“ und folgende gibt es nicht.
- **Z. 126, 129, Buchcover** (*unsicher*): Die externen Bilder (cloudfront, yumpu) sind nicht mehr erreichbar (Fehler bzw. 403).

## 2.0 Go Programming – Basics and OOP

- **Z. 16, „current version 1.24“** (*veraltet*): Das Repo verlangt inzwischen Go 1.25 (`go.mod`).
- **Z. 26, „the entire Go codebase compiles in <10 seconds“** (*unsicher*): Ohne Beleg. Auf heutiger Hardware dauert `make.bash` deutlich länger.
- **Z. 28, „Modular (vgo)“** (*veraltet*): vgo war der Prototyp von 2018. Heute heißen sie Go Modules; seit Go 1.16 Standard.
- **Z. 15, „Ken Thompson (UX / B)“** (*unsicher*): Gemeint ist vermutlich „Unix / B“.
- **Z. 57, `var st struct {x,z,y int, struct {color int}}`** (*sicher*): Das ist kein gültiges Go. Felder werden nicht mit Komma getrennt, und ein anonymer struct-Typ lässt sich nicht einbetten. Vorschlag: `var st struct{ x, y, z int; color struct{ c int } }`.
- **Z. 78, „The range operator has two return values“** (*irreführend*): `range` ist eine Klausel, kein Operator. Kleinigkeit.
- **Z. 94–97, Kommentare `cap(slice) == 4 / 4 / 8`** (*sicher*): `array[:]` eines `[3]int` hat cap 3, nach `append(4)` cap 6, nach `append(5)` weiterhin 6 (mit Go 1.25 nachgeprüft). Vorschlag: Werte korrigieren oder allgemein „cap wächst (implementierungsabhängig)“.
- **Z. 105–120, „Slices, Maps are compared with cmp.Equal“** (*veraltet*): `cmp.Equal` stammt aus dem Drittpaket `github.com/google/go-cmp`, das für Tests gedacht ist. Seit Go 1.21 gibt es `slices.Equal` und `maps.Equal`. Das Standardpaket `cmp` hat kein `Equal`, die Namensgleichheit verwirrt.

## 3.0 Go Programming – OOP

- **Z. 23, „Overriding of methods is supported, overloading is not!“** (*irreführend*): Methoden eingebetteter Typen lassen sich nur verschatten, es gibt keinen dynamischen Dispatch. Ruft eine Methode von `Point` `String()` auf, landet der Aufruf nie bei `ColorPoint.String()`.
- **Z. 34, „Import references fully qualified VC directories in $GOPATH/src“** (*veraltet*): Mit Modules verweisen Imports auf Modulpfad plus Paketpfad, `GOPATH` ist nicht mehr nötig.
- **Z. 42, „Go supports polymorphism only via interfaces“** (*veraltet*): Seit Go 1.18 gibt es zusätzlich parametrische Polymorphie über Generics.

## 4.0 Go Programming – Parser

- **Z. 31–47, Grammatik** (*irreführend*):
  - Die Notation mit `{…}` ist EBNF, kein reines BNF.
  - `(expression)` sollte als Terminal `'(' <expression> ')'` geschrieben sein.
  - `<var> ::= '[a-zA-Z0-9]*'` erlaubt den leeren String, besser `+`.
  - Die Lexer-Regeln enthalten keine Klammer-Tokens.
- **Z. 173, `.link menti.com`** (*sicher*): Ohne Schema wird das ein relativer, kaputter Link. Vorschlag: `https://www.menti.com`.
- **Z. 178, Mentimeter-iframe** (*unsicher*): Die Umfrage von 2019 ist vermutlich abgelaufen.
- **Z. 184, `go get github.com/antlr/antlr4/runtime/Go/antlr`** (*veraltet*): Seit ANTLR 4.13 liegt die Go-Runtime unter `github.com/antlr4-go/antlr/v4`.
- **Z. 186 / 191, `grammar bool;` und `MyGrammar.g4`** (*sicher*): ANTLR verlangt, dass Grammatikname und Dateiname übereinstimmen.
- **Z. 187, `expression : term | OR expression`** (*irreführend*): Das weicht von der vorher gezeigten Grammatik (`term (OR term)*`) ab, außerdem fehlt das `;`.
- **Code `oop/boolparser/parser/parser.go:111`** (*sicher*): Der reguläre Ausdruck `"[a-zA-Z0-9]*"` in `isVar` ist nicht verankert und passt daher auf jeden Token, weil er auch den leeren String trifft. Unbekannte Symbole lösen deshalb nie den `panic` aus. Vorschlag: `^[a-zA-Z0-9]+$`.

## 5.0 Functional Programming

- **Z. 23 / 46, Lazy Evaluation als FP-Merkmal** (*irreführend*): Nur Haskell wertet standardmäßig lazy aus. ML, F#, Scala und Clojure werten strikt aus.
- **Z. 24, „don't support … conditional statements like If-Else and Switch“** (*sicher*): Das widerspricht Z. 22 („conditional expressions“). Haskell, ML und F# haben if-then-else und case/match als Ausdrücke, F# und Scala auch Schleifen. Vorschlag: „favor expressions and recursion over statements and loops“.
- **Z. 25, Inheritance als FP-Konzept** (*sicher*): Vererbung gehört nicht zu FP. Bei Polymorphie eher parametrische Polymorphie bzw. Typklassen nennen.
- **Z. 36–38, „Bug-Free Code … error-free code“** (*irreführend*): Übertrieben. FP vermeidet eine Klasse von Fehlern (Seiteneffekte, gemeinsamer Zustand), nicht alle Fehler.
- **Z. 42, „such programs are more efficient“** (*irreführend*): Pauschal falsch. Richtig wäre eher „easier to parallelize“.
- **Z. 114, `type any interface{}` „makes the code readable“** (*veraltet*): Seit Go 1.18 ist `any` ein vordeklarierter Alias. Die eigene Deklaration überdeckt ihn, und zwar als neuer Typ statt als Alias.
- **Z. 270 / 280, Clojure unter „Functional (pure) Languages“** (*sicher*): Clojure ist unrein (Atoms/Refs, Java-Interop, Seiteneffekte erlaubt).
- **Z. 284ff, Go unter „Functional (impure) Languages“** (*unsicher*): Go ist imperativ und hat lediglich First-Class-Funktionen.
- **Z. 297, `strings.Reverse(x)`** (*sicher*): Diese Funktion gibt es in der Standardbibliothek nicht, das ist das kurseigene Paket `basics/types/strings`. Ein Hinweis auf der Folie würde reichen.
- **Z. 323, `.code … /stringSlice OMIT/,/EOF OMIT/`** (*unsicher*): Der Ausschnitt endet beim ersten `// EOF OMIT` mitten in der Testfunktion, ohne schließende `}`. Möglicherweise so gewollt.
- **Verzeichnis `fp/clojures`** (*sicher*): Gemeint ist „closures“; Clojure ist eine Sprache. Wurde nicht umbenannt, weil sonst Pfade brechen.

## 6.0 Concurrent Programming

- **Z. 13, „Moore's Law is still valid“** (*unsicher*): Die Fachwelt spricht heute überwiegend von einer deutlichen Verlangsamung.
- **Z. 54, „IO Calls and calls to the Go Standard Library trigger the scheduler“** (*veraltet*): Seit Go 1.14 kann der Scheduler Goroutinen jederzeit asynchron unterbrechen (signalbasierte Preemption).
- **Z. 126ff, Blocking Queue mit Locks (`cp/locks/blockingqueue/blockingqueue.go:13, 37, 50`)** (*sicher*): Produzenten und Konsumenten teilen sich eine einzige `sync.Cond` und werden mit `Signal()` geweckt. Bei mehreren Produzenten und Konsumenten kann so der „falsche“ Wartende geweckt werden, dann warten alle (Deadlock; konstruierbar mit Kapazität 1, 2 Takern und 2 Puttern). Java verwendet zwei Conditions (`notEmpty`, `notFull`). Vorschlag: zwei Conds oder `Broadcast()`.
- **Z. 148–149, „Never grab one fork and wait for the other. This is a deadlock situation.“** (*irreführend*): Hold-and-wait ist nur eine notwendige Bedingung, kein Deadlock an sich; besser „can lead to a deadlock“. Das sofortige Freigeben der ersten Gabel (Z. 149) kann außerdem zu einem Livelock führen.
- **Z. 172, „java.util.locking“** (*sicher*): Das Paket heißt `java.util.concurrent.locks`.

## 7.0 Distributed Programming – Raft (und Talk „Implementing Raft“)

Die Talk-Folien (`docs/talks/raft/Implementing-Raft.slide`) wiederholen viele Aussagen aus 7.0. Die Zeilennummern im Talk stehen in Klammern.

- **Z. 30 (Talk 48), CAP-Definition von Availability** (*irreführend*): In CAP heißt Availability, dass jeder nicht ausgefallene Knoten jede Anfrage beantwortet. Nach der Folien-Definition wäre auch Raft (CP) „available“. Consistency entspricht formal der Linearisierbarkeit.
- **Z. 37–39, „All known algorithms use … a Master or Leader node“** (*sicher*): Basic Paxos braucht keinen stabilen Leader, EPaxos ist leaderless. Vorschlag: „Most practical algorithms (Multi-Paxos, Raft, ZAB) …“.
- **Z. 40, 42–49 (Talk 61, 63–70), Raft bzw. ZAB als „two phase commit“** (*irreführend*):
  - 2PC ist ein Atomic-Commitment-Protokoll mit Koordinator. Es braucht die Zustimmung **aller** Teilnehmer und blockiert, wenn der Koordinator ausfällt.
  - Raft committet, sobald eine **Mehrheit** das Log-Entry persistiert hat.
  - Die Beschreibung der Commit-Phase („persisted data will be loaded into memory“) entspricht nicht der üblichen Definition.
  - Vorschlag: „quorum-based log replication“.
- **Talk Z. 56, „two major algorithms to secure CP: Raft and ZAB“** (*irreführend*): (Multi-)Paxos fehlt, dabei nutzen es Chubby, Spanner und andere.
- **Z. 65–70 (Talk 86–91), Nutzer-Liste** (*unsicher*):
  - Elasticsearch nutzt seit 7.0 ein eigenes Raft-ähnliches Protokoll, nicht Raft selbst.
  - Chain Core ist eingestellt.
  - Docker Swarm und swarmkit sind dieselbe Technik.
- **Z. 74 (Talk 95), „Raft is based on a replicated state machine with the states FOLLOWER, CANDIDATE, LEADER“** (*irreführend*): Hier werden zwei Dinge vermischt. Die replizierte State Machine ist der Anwendungszustand; Follower, Candidate und Leader sind die Rollen der Knoten.
- **Z. 92 (Talk 113), Link `github.com/etcd-io/etcd/tree/master/raft`** (*sicher*): Liefert 404. etcd-raft ist 2023 nach `go.etcd.io/raft` umgezogen (`github.com/etcd-io/raft`).
- **Z. 97 (Talk 118), Link `github.com/cloudflare/go-raft`** (*sicher*): Liefert 404.
- **Z. 103 (Talk 141), „as close as possible to the original specification“** (*irreführend*): Die Implementierung in `dp/kvstore/core/raft/node.go` deckt nur die Leader Election ab und weicht vom Paper ab:
  - `RequestVote` (Z. 251) setzt den Election-Timer auch bei abgelehnter Stimme zurück.
  - Es wird nicht geprüft, ob das Log des Kandidaten aktuell ist (`lastLogIndex`/`lastLogTerm`).
  - Die Logreplikation fehlt (`todo`).

### Raft-Code (gezeigt auf 7.0 und im Talk)

- **Data Race in `TestElection`** (*sicher*): `go test -race -run TestElection ./dp/kvstore/core/raft` meldet ein Data Race. `Cluster.Check()` (`cluster.go:62ff`) und `StopLeader()` lesen den Zustand der Knoten ohne `n.mutex`.
- **Mutex während der RPCs** (*irreführend*): `node.go` hält den Mutex, während es andere Knoten aufruft (`executeElection` Z. 114, `heartbeatTimeout` Z. 159). Rufen sich zwei Knoten gleichzeitig gegenseitig auf (Split Vote), entsteht ein Deadlock. Wegen der zufälligen Timeouts passiert das selten.
- **`node_test.go:31`** (*kosmetisch*): `cluster.StopAll()` wird zusätzlich zum `defer` aufgerufen. Nicht entfernt, weil die Folie den Ausschnitt mit einer festen Zeilennummer adressiert.

### Nur im Talk

- **Z. 162, `.image ../../../img/07-proxy-pattern.png`** (*sicher*): Der Pfad ist falsch, das Bild erscheint nicht. Richtig: `../../img/07-proxy-pattern.png`.
- **Z. 164, 170, 173, 181** (*offen*): Die Folien tragen noch „TODO:“ im Titel.
- **Z. 165, „Protocol Buffers (idserv.pb)“** (*sicher*): Die Datei heißt `idserv.proto`.
- **Z. 167, „gRPC protoc compiler“** (*irreführend*): `protoc` ist der Protocol-Buffers-Compiler. Für Go braucht man zusätzlich `protoc-gen-go` und `protoc-gen-go-grpc`.
- **`dp/idserv/remote/proxy/proxy.go:30`, `grpc.Dial(address, grpc.WithInsecure())`** (*veraltet*): Beides ist deprecated; heute `grpc.NewClient` mit `insecure.NewCredentials()`.

## 8.0 Systems Programming

- **Z. 21, „Today's OSs are built on a kernel of Assembler and C-Code (Linux, OSX/Darwin, Win32)“** (*veraltet*): Seit Linux 6.1 ist Rust im Kernel. Außerdem ist Win32 eine API und kein Kernel (NT).
- **Z. 115, „Go has a wrapper package to use the C syscall function (#include<sys/syscall>)“** (*irreführend*):
  - `syscall` und `x/sys/unix` rufen auf Linux die Syscalls direkt auf (Assembler), nicht über die libc.
  - Der Header heißt `<sys/syscall.h>`.
  - Das Paket `syscall` ist eingefroren; für neuen Code wird `golang.org/x/sys` empfohlen.
- **Z. 131, „An image for a Go application could be empty, since Go has static linking“** (*irreführend*): Das gilt nur ohne cgo (`CGO_ENABLED=0`). Pakete wie `net` oder `os/user` linken mit cgo dynamisch gegen die libc. Außerdem fehlen im leeren Image CA-Zertifikate und tzdata.
- **Z. 272–283, `cg()`** (*veraltet*):
  - Der Code nutzt das cgroup-v1-Layout (`/sys/fs/cgroup/pids/…`, `notify_on_release`). Unter cgroup v2, heute Standard (Ubuntu ≥ 21.10, Debian ≥ 11, Fedora ≥ 31, RHEL 9), gibt es beides nicht. Dort `mkdir /sys/fs/cgroup/<name>` und `pids.max` bzw. `cgroup.procs` schreiben.
  - `ioutil.WriteFile` ist seit Go 1.16 deprecated; heute `os.WriteFile`.
- **Z. 291, „cgo … does not require separate tooling“** (*irreführend*): cgo braucht einen installierten C-Compiler (gcc/clang).
- **`sp/samples/syscall/pid.go:14`, `unix.Syscall(39, 0, 0, 0)`** (*sicher*): 39 ist `SYS_GETPID` nur auf linux/amd64 (arm64: 172, 386: 20). Vorschlag: `unix.SYS_GETPID`, falls die Zahl nicht didaktisch gewollt ist.

## 9.0 Enterprise Programming – Modules

- **Z. 61, „Since 1.11: Go modules is the concept for the future“** (*veraltet*): Modules sind seit Go 1.16 Standard, der GOPATH-Modus ist überholt, `dep` ist eingestellt.
- **Z. 71ff, „Cooperation: Make sure your code is stable with the latest minor version…“** (*unsicher*): Gos Minimal Version Selection wählt die minimal geforderte Version, nicht die neueste. Die Formulierung passt nur bedingt zu Russ Cox' Prinzip.
- **Z. 88, Bild von futureanalytics.ie** (*sicher*): Liefert 404.

## Allgemein

- Links auf `golang.org` und das Wiki unter `github.com/golang/go/wiki` funktionieren nur noch per Weiterleitung auf `go.dev`.
- Mehrere Foliensätze tragen noch Datum und Inhalte von 2019 (Termine der Studienarbeit 2020, Mentimeter usw.).

---

## Bereits behoben (Commit `fdfd0ce`, 2. Dezember 2026)

Zur Einordnung, nicht mehr offen:

- Schreib- und Grammatikfehler in allen 13 Foliensätzen.
- Übersetzungsreste in 2.0: unsichtbare Zeichen und nicht kompilierbare Inline-Code-Blöcke.
- Abgeschnittene Code-Ausschnitte (Palindrom-Test, Buch-Index).
- `SUCCESSOR` im Lambda-Kalkül: Statt `y(w)(y)(x)` jetzt `y(w(y)(x))`, in `fp/lambdacalculus/main.go` und auf Folie 5.0. Die Ausgabe stimmte vorher nur zufällig, weil `Printer` sein Argument unverändert zurückgibt.
- `basics/flags`: `flag.Parse()` wurde zu spät aufgerufen, dadurch erschien die Usage-Ausgabe immer.
- `dp/idserv/remote/proxy`: Bei einem RPC-Fehler gab es einen nil-Pointer-Zugriff.
- Falsche Kommentare: Blocking Queue „LIFO“ → FIFO, `prevLogIndex` in der Raft-Schnittstelle, Package-Kommentar des Lexers, Konstruktor von `Rational`.
