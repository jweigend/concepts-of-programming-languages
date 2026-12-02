# QS-Befunde: Mögliche Falschaussagen in Folien und Code

**Befunde erhoben:** 2. Dezember 2026 (Commit `fdfd0ce`)
**Korrigiert:** 2. Dezember 2026

Bei einer Qualitätssicherung aller Folien (`docs/**/*.slide`) und des dort eingebundenen Codes sind die folgenden Stellen aufgefallen. Sie sind fachlich falsch, veraltet oder irreführend. Inzwischen sind alle Punkte bearbeitet. Unter jedem Befund steht, **was wie angepasst wurde**; zwei Punkte sind bewusst unverändert geblieben, mit Begründung.

Zeilennummern beziehen sich auf den Stand **vor** der Korrektur (Commit `fdfd0ce`). Das Zitat in jeder Zeile hilft beim Wiederfinden.

**Einstufung:**
- **sicher**: nachweislich falsch, teils nachgeprüft
- **veraltet**: 2019 richtig, inzwischen überholt
- **irreführend**: vereinfacht bis falsch
- **unsicher**: prüfen

Wo Code geändert wurde, laufen `go build ./...`, `go vet` und alle Tests fehlerfrei. Für `dp/` und `cp/` gilt das auch mit `go test -race`. Alle 13 Foliensätze lassen sich in `present` fehlerfrei rendern.

---

## 1.0 About

- **Z. 31–55, Vorlesungsliste** (*sicher*): Die Liste passt nicht zu den vorhandenen Kapiteln. Die Folien sind 4 = Parser, 5 = FP, 6 = Concurrency, 7 = Raft, 8 = Systems, 9 = Modules; „Lecture 10 – Microservices“ und folgende gibt es nicht.
  - **Angepasst:** Die Liste entspricht jetzt den tatsächlichen Kapiteln 1–9 plus „Study Work – Presentations“. Sie ist auf zwei Folien „Lectures“ verteilt (1–6 und 7–9 + Study Work).
- **Z. 126, 129, Buchcover** (*unsicher*): Die externen Bilder (cloudfront, yumpu) sind nicht mehr erreichbar (Fehler bzw. 403).
  - **Angepasst:** Beide toten Bilder sind entfernt. Donovan/Kernighan steht jetzt mit Verlag und Link auf https://www.gopl.io (HTTP 200), Sebesta mit Verlag (Pearson), ohne Bild.

## 2.0 Go Programming – Basics and OOP

- **Z. 16, „current version 1.24“** (*veraltet*): Das Repo verlangt inzwischen Go 1.25 (`go.mod`).
  - **Angepasst:** „current version 1.27“; die neueste Version laut `golang.org/toolchain` ist 1.27.4.
- **Z. 26, „the entire Go codebase compiles in <10 seconds“** (*unsicher*): Ohne Beleg. Auf heutiger Hardware dauert `make.bash` deutlich länger.
  - **Gemessen** auf einem Xeon E5-2690 v3 (48 Kerne), Go 1.25, mit kaltem Cache:
    - `make.bash` (ganze Distribution inkl. dreifachem Bootstrap): 109–115 s
    - `go build -a std cmd`: 30 s
    - `go build -a std` (nur Standardbibliothek): 13 s
    - Die Go-Quellen umfassen rund 2 Mio. Zeilen ohne Tests.
  - **Angepasst:** „Focus on fast compile times (the standard library, ~2 million lines, compiles in ~15 seconds)“.
- **Z. 28, „Modular (vgo)“** (*veraltet*): vgo war der Prototyp von 2018. Heute heißen sie Go Modules; seit Go 1.16 Standard.
  - **Angepasst:** „Modular (Go Modules)“.
- **Z. 15, „Ken Thompson (UX / B)“** (*unsicher*): Gemeint ist vermutlich „Unix / B“.
  - **Angepasst:** „Unix / B“.
- **Z. 57, `var st struct {x,z,y int, struct {color int}}`** (*sicher*): Das ist kein gültiges Go. Felder werden nicht mit Komma getrennt, und ein anonymer struct-Typ lässt sich nicht einbetten.
  - **Angepasst:** Die Deklaration ist jetzt gültig (`x, y, z int` und `color struct{ c int }`) und steht in der mehrzeiligen Form, die `gofmt` erzeugt. Mit Go 1.25 kompiliert.
- **Z. 78, „The range operator has two return values“** (*irreführend*): `range` ist eine Klausel, kein Operator.
  - **Angepasst:** „The range clause returns two values: the position and the current value“.
- **Z. 94–97, Kommentare `cap(slice) == 4 / 4 / 8`** (*sicher*): `array[:]` eines `[3]int` hat cap 3, nach `append(4)` cap 6, nach `append(5)` weiterhin 6.
  - **Angepasst:** Die Kommentare lauten jetzt cap 3 / 6 / 6, mit Go 1.25 ausgeführt.
- **Z. 105–120, „Slices, Maps are compared with cmp.Equal“** (*veraltet*): `cmp.Equal` stammt aus dem Drittpaket `github.com/google/go-cmp`. Seit Go 1.21 gibt es `slices.Equal` und `maps.Equal`.
  - **Angepasst:** „Slices and maps are compared with slices.Equal and maps.Equal (since Go 1.21)“.
  - Die Folie „Special comparison …“ zeigt jetzt dasselbe Toleranz-Beispiel mit `slices.EqualFunc(x, y, equal)`; die Ausgabe bleibt true / false / false (mit Go 1.25 ausgeführt). Der letzte Punkt lautet „The comparison function is passed as a parameter (like a Comparator in Java)“.

## 3.0 Go Programming – OOP

- **Z. 23, „Overriding of methods is supported, overloading is not!“** (*irreführend*): Methoden eingebetteter Typen lassen sich nur verschatten. Ruft eine Methode von `Point` `String()` auf, landet der Aufruf nie bei `ColorPoint.String()`.
  - **Präzisierung:** Über Interfaces dispatcht Go durchaus dynamisch. Es fehlt nur die späte Bindung bei Selbstaufrufen innerhalb des eingebetteten Typs. Geprüft mit einem kleinen Java- und einem Go-Programm:
    - Java: Overriding wird zur Laufzeit entschieden, Overloading zur Compile-Zeit.
    - Go: `cp.Describe()` liefert „describe -> Point“.
  - **Angepasst:**
    - „Methods of the embedded type can be redefined (shadowed) in the outer type – but there is no late binding: methods of the embedded type always call their own methods“
    - „Overloading is not supported“
- **Z. 34, „Import references fully qualified VC directories in $GOPATH/src“** (*veraltet*): Mit Modules verweisen Imports auf Modulpfad plus Paketpfad.
  - **Angepasst:** „Import paths are fully qualified module paths (e.g. github.com/user/repo/package), no $GOPATH needed“.
- **Z. 42, „Go supports polymorphism only via interfaces“** (*veraltet*): Seit Go 1.18 gibt es zusätzlich parametrische Polymorphie über Generics.
  - **Angepasst:** „Go supports subtype polymorphism only via interfaces, not through classes (plus parametric polymorphism with generics since Go 1.18)“.

## 4.0 Go Programming – Parser

- **Z. 31–47, Grammatik** (*irreführend*): `{…}` ist EBNF, `(expression)` ist nicht als Terminal geschrieben, `<var>` mit `*` erlaubt den leeren String, Klammer-Tokens fehlen.
  - **Angepasst:**
    - Überschrift „Extended Backus-Naur Form, EBNF: {...} means "zero or more"“.
    - `factor ::= <var> | <not> <factor> | <lparen> expression <rparen>`.
    - Die Lexer-Regeln sind um `<lparen> ::= '('` und `<rparen> ::= ')'` ergänzt, wie im Lexer-Code, der `(` und `)` als Terminale behandelt.
    - `<var> ::= '[a-zA-Z0-9]+'`.
- **Z. 173, `.link menti.com`** (*sicher*): Ohne Schema ist das ein relativer, kaputter Link.
  - **Angepasst:** `.link https://www.menti.com` (HTTP 200).
- **Z. 178, Mentimeter-iframe** (*unsicher*): Die Umfrage von 2019 ist vermutlich abgelaufen.
  - **Nicht geändert:** Die URL liefert HTTP 200 (Weiterleitung auf die Präsentation). Umfrage und Code „49 21 09“ stammen von 2019; für eine neue Durchführung muss eine neue Umfrage angelegt werden.
- **Z. 184, `go get github.com/antlr/antlr4/runtime/Go/antlr`** (*veraltet*): Seit ANTLR 4.13 liegt die Go-Runtime unter `github.com/antlr4-go/antlr/v4`.
  - **Angepasst:** `go get github.com/antlr4-go/antlr/v4`.
- **Z. 186 / 191, `grammar bool;` und `MyGrammar.g4`** (*sicher*): Grammatikname und Dateiname müssen übereinstimmen.
  - **Angepasst:** „Define Grammar (file Bool.g4 - the grammar name must match the file name)“, `grammar Bool;` und `antlr4 -Dlanguage=Go Bool.g4`.
- **Z. 187, `expression : term | OR expression`** (*irreführend*): Das weicht von der vorher gezeigten Grammatik ab, außerdem fehlt das `;`.
  - **Angepasst:** Die Grammatik ist jetzt vollständig und entspricht der EBNF: `expression : term (OR term)* ;`, `term : factor (AND factor)* ;`, `factor : VAR | NOT factor | '(' expression ')' ;`, die Lexer-Regeln `OR`, `AND`, `NOT`, `VAR : [a-zA-Z0-9]+ ;` und `WS … -> skip`.
  - Hinweis: Die Grammatik wurde nicht mit dem ANTLR-Tool selbst übersetzt. Das lokale Tool war unvollständig, ein Download nicht erlaubt.
- **Code `oop/boolparser/parser/parser.go:111`** (*sicher*): Die Regex `"[a-zA-Z0-9]*"` in `isVar` ist nicht verankert und passt auf jeden Token, unbekannte Symbole lösen nie den `panic` aus.
  - **Angepasst:**
    - Die Regex lautet jetzt `"^[a-zA-Z0-9]+$"`, der Kommentar ist entsprechend korrigiert.
    - Neuer Test `TestParser_UnknownSymbol`: Bei `"a & $"` muss ein `panic` kommen. Mit dem alten Code schlägt der Test fehl, mit dem neuen ist er grün.

## 5.0 Functional Programming

- **Z. 23 / 46, Lazy Evaluation als FP-Merkmal** (*irreführend*): Nur Haskell wertet standardmäßig lazy aus.
  - **Angepasst:**
    - Z. 23: „supports higher-order functions; some languages (e.g. Haskell) also use lazy evaluation by default“
    - Z. 46: „Many functional languages support lazy evaluation … (Haskell by default; Scala, Clojure, F# on demand)“
- **Z. 24, „don't support … conditional statements like If-Else and Switch“** (*sicher*): Widerspricht Z. 22; if/case gibt es als Ausdrücke.
  - **Angepasst:** „Functional programming favors expressions and recursion over statements and loops: if/case are expressions that return a value, iteration is expressed with recursion or higher-order functions (map, filter, fold)“.
- **Z. 25, Inheritance als FP-Konzept** (*sicher*): Vererbung gehört nicht zu FP.
  - **Angepasst:** „… Abstraction, Encapsulation (modules, closures) and Polymorphism (parametric polymorphism, type classes) – but not Inheritance“.
- **Z. 36–38, „Bug-Free Code … error-free code“** (*irreführend*): Übertrieben.
  - **Angepasst:** Überschrift „Fewer Bugs“, Text: „Pure functions have no side effects and no shared mutable state. This avoids a whole class of errors and makes code easier to test and to reason about.“
- **Z. 42, „such programs are more efficient“** (*irreführend*): Pauschal falsch.
  - **Angepasst:** Überschrift „Parallelism“ statt „Efficiency“; „… easier to parallelize“.
- **Z. 114, `type any interface{}` „makes the code readable“** (*veraltet*): Seit Go 1.18 ist `any` vordeklariert.
  - **Angepasst:** Die eigene Deklaration ist entfernt, der Kommentar lautet jetzt „any is a predeclared alias for interface{} (since Go 1.18)“. Dasselbe in `fp/composition/main.go`; das Programm läuft mit Ausgabe 5 / 16 / 256.
- **Z. 270 / 280, Clojure unter „Functional (pure) Languages“** (*sicher*): Clojure ist unrein.
  - **Angepasst:** Das Clojure-Beispiel steht jetzt auf der Folie „… (impure) Languages“.
- **Z. 284ff, Go unter „Functional (impure) Languages“** (*unsicher*): Go ist imperativ.
  - **Angepasst:** Eintrag „Go (imperative, but with first-class functions)“.
- **Z. 297, `strings.Reverse(x)`** (*sicher*): Gibt es in der Standardbibliothek nicht.
  - **Angepasst:** Kommentar im Folien-Code „strings is the course package basics/types/strings (not the standard library)“.
- **Z. 323, `.code … /stringSlice OMIT/,/EOF OMIT/`** (*unsicher*): Der Ausschnitt endet mitten in der Testfunktion.
  - **Angepasst:**
    - In `fp/streams/streams_test.go` steht vor `// EOF OMIT` jetzt die Zeile „// ... the same chain with inline lambdas follows below“; damit endet der Ausschnitt erkennbar gewollt.
    - Das zweite, nie getroffene `//EOF OMIT` ist entfernt.
- **Verzeichnis `fp/clojures`** (*sicher*): Gemeint ist „closures“.
  - **Angepasst:** Das Verzeichnis heißt jetzt `fp/closures` (per `git mv`). Die Verweise in Folie 5.0 und `fp/README.md` sind angepasst.
  - Ein altes Binary `~/go/bin/clojures` aus einem früheren `make install` liegt noch lokal.

## 6.0 Concurrent Programming

- **Z. 13, „Moore's Law is still valid“** (*unsicher*): Die Fachwelt spricht heute überwiegend von einer Verlangsamung.
  - **Angepasst:** „But Moore's Law (number of transistors) still roughly holds, although it is slowing down – the additional transistors go into more cores (Multicore!)“.
- **Z. 54, „IO Calls and calls to the Go Standard Library trigger the scheduler“** (*veraltet*): Seit Go 1.14 gibt es asynchrone Preemption.
  - **Angepasst:** „Blocking operations (channels, locks, I/O, system calls) trigger the scheduler. Since Go 1.14 long-running goroutines are also preempted asynchronously“.
- **Z. 126ff, Blocking Queue mit Locks** (*sicher*): Eine gemeinsame `sync.Cond` mit `Signal()` kann bei mehreren Produzenten und Konsumenten zum Deadlock führen.
  - **Nachgewiesen:** Neuer Test `TestManyProducersConsumers` in `cp/locks/blockingqueue` (Kapazität 1, je 4 Produzenten und Konsumenten, 2000 Elemente, 5 s Timeout). Die alte Version hing in 3 von 3 Läufen.
  - **Angepasst:**
    - Es gibt jetzt zwei Bedingungsvariablen, `notEmpty` und `notFull` (`sync.NewCond`), wie in Javas `ArrayBlockingQueue`.
    - Der neue Test ist grün, auch mit `-race`.
    - Die Folienausschnitte (`/BlockingQueue/,/A1/` und `/Put/,/A2/`) gelten unverändert.
- **Z. 148–149, Philosophen-Hinweise** (*irreführend*): Hold-and-wait ist kein Deadlock an sich; das sofortige Freigeben kann zu einem Livelock führen.
  - **Angepasst:**
    - „Never grab one fork and wait for the other. This can lead to a deadlock.“
    - Beim Freigeben der ersten Gabel steht jetzt: „(if all philosophers do this in lockstep, a livelock is possible – wait a random time before retrying)“.
- **Z. 172, „java.util.locking“** (*sicher*): Das Paket heißt `java.util.concurrent.locks`.
  - **Angepasst:** `java.util.concurrent.locks`.

## 7.0 Distributed Programming – Raft (und Talk „Implementing Raft“)

Die Talk-Folien (`docs/talks/raft/Implementing-Raft.slide`) wiederholen viele Aussagen aus 7.0. Die Zeilennummern im Talk stehen in Klammern. Korrigiert wurde jeweils an beiden Stellen.

- **Z. 30 (Talk 48), CAP-Definitionen** (*irreführend*):
  - **Angepasst:**
    - C: „Every read returns the most recent write, no matter which node is asked (formally: linearizability)“
    - A: „Every request to a non-failing node receives a response (no error, no timeout)“
    - P: „The system keeps working even if messages between parts of the system are lost (network partition)“
- **Z. 37–39, „All known algorithms use … a Master or Leader node“** (*sicher*): Basic Paxos und EPaxos brauchen keinen stabilen Leader.
  - **Angepasst:**
    - „Most practical algorithms (Multi-Paxos, Raft, ZAB) use the concept of a quorum (majority) …“
    - „They use a Leader node to control replication (Basic Paxos and EPaxos work without a stable leader)“
- **Z. 40, 42–49 (Talk 61, 63–70), Raft bzw. ZAB als „two phase commit“** (*irreführend*): 2PC braucht alle Teilnehmer, Raft eine Mehrheit.
  - **Angepasst:**
    - „They use a replicated log: an entry is committed as soon as a majority has persisted it“
    - Die Folie „Two Phase Commit“ ist ersetzt durch „Replicated Log: Replicate and Commit“. Sie zeigt die beiden Schritte (Replicate → Commit bei Mehrheit) und grenzt ausdrücklich gegen das klassische 2PC ab (alle Teilnehmer, blockiert bei Ausfall des Koordinators).
    - In der Algorithmus-Folie heißt es statt „(2 phase commit)“ jetzt „(committed when a majority has stored it)“.
- **Talk Z. 56, „two major algorithms to secure CP: Raft and ZAB“** (*irreführend*): Paxos fehlt.
  - **Angepasst:** „The major algorithms to secure CP are (Multi-)Paxos, Raft and ZAB“, darunter dieselben Punkte wie in 7.0.
- **Z. 65–70 (Talk 86–91), Nutzer-Liste** (*unsicher*):
  - **Angepasst:**
    - Chain Core (eingestellt) und Elasticsearch (eigenes Raft-ähnliches Protokoll) sind entfernt.
    - Docker Swarm und swarmkit sind zu einem Eintrag zusammengefasst: „Docker Swarm (swarmkit)“.
    - Consul und CockroachDB sind ergänzt.
- **Z. 74 (Talk 95), replizierte State Machine vs. Rollen** (*irreführend*):
  - **Angepasst:**
    - „Raft implements a replicated state machine: all nodes apply the same log entries in the same order“
    - „Each node is in one of three roles: FOLLOWER, CANDIDATE or LEADER“
- **Z. 92 (Talk 113), Link `github.com/etcd-io/etcd/tree/master/raft`** (*sicher*): 404.
  - **Angepasst:** https://github.com/etcd-io/raft (HTTP 200).
- **Z. 97 (Talk 118), Link `github.com/cloudflare/go-raft`** (*sicher*): 404.
  - **Angepasst:** Der Link ist entfernt. Die übrigen Links (hashicorp/raft, peterbourgon/raft, thesecretlivesofdata, raftscope, Bild auf blogspot) liefern alle HTTP 200.
- **Z. 103 (Talk 141), „as close as possible to the original specification“** (*irreführend*): Die Implementierung deckt nur die Leader Election ab und weicht vom Paper ab.
  - **Angepasst:**
    - Ergänzung auf der Folie: „(the implementation covers the leader election; log replication is not implemented)“.
    - Der Paketkommentar sagt das jetzt ebenfalls.
    - Den Code habe ich an das Paper angenähert, siehe die nächsten Punkte.

### Raft-Code (`dp/kvstore/core/raft`, gezeigt auf 7.0 und im Talk)

- **Data Race in `TestElection`** (*sicher*): `Cluster.Check()` und `StopLeader()` lasen den Zustand der Knoten ohne Mutex.
  - **Angepasst:** Die neue Methode `Node.State()` liest den Zustand unter dem Mutex; `Check()` und `StopLeader()` verwenden sie. `go test -race -count=3` meldet keine Races mehr.
- **Mutex während der RPCs** (*irreführend*): Zwei Knoten, die sich gleichzeitig gegenseitig aufrufen, konnten sich verklemmen.
  - **Angepasst:**
    - `startElectionProcess` und `heartbeatTimeout` sichern unter dem Lock alle nötigen Werte (Term, Peers, lastLogIndex/lastLogTerm) und geben den Lock während der RPCs frei. Die RPCs laufen in `executeElection` bzw. der neuen Funktion `sendHeartbeats`, beide parallel.
    - Danach prüfen sie, ob Zustand und Term noch stimmen. Bringt eine Antwort einen höheren Term, tritt der Knoten zurück (neue Funktion `stepDown`, §5.1).
    - Die Heartbeats laufen jetzt tatsächlich parallel; vorher fehlte das `go`.
    - Ein abgesetzter Leader startet seinen Election-Timer wieder.
    - Zwei `panic` bei veralteten Timer-Ereignissen sind durch Log-Ausgabe und `return` ersetzt.
    - `AppendEntries`: Ein Candidate wird bei einer Nachricht des Leaders im eigenen Term zum Follower (§5.2).
- **`RequestVote` weicht vom Paper ab** (*irreführend*):
  - **Angepasst:**
    - Der Election-Timer wird nur noch zurückgesetzt, wenn die Stimme gewährt wird.
    - Neue Prüfung, ob das Log des Kandidaten aktuell genug ist, nach §5.4.1 (`isLogUpToDate`, `ReplicatedLog.LastIndexAndTerm()`).
    - Die Aufrufer übergeben die echten Werte für lastLogIndex/lastLogTerm statt `0, 0`.
    - Die Logreplikation ist weiterhin nicht implementiert (das todo bleibt).
- **`node_test.go:31`, doppeltes `cluster.StopAll()`** (*kosmetisch*):
  - **Angepasst:** Der zusätzliche Aufruf ist entfernt. Die Folienadresse in 7.0 und im Talk lautet jetzt `/TestElection/,30` statt `,33`.

### Nur im Talk

- **Z. 162, `.image ../../../img/07-proxy-pattern.png`** (*sicher*): Falscher Pfad.
  - **Angepasst:** `../../img/07-proxy-pattern.png`.
- **Z. 164, 170, 173, 181, „TODO:“ im Titel** (*offen*):
  - **Angepasst:** „TODO:“ ist entfernt, „GRPC“ heißt jetzt „gRPC“.
- **Z. 165, „Protocol Buffers (idserv.pb)“** (*sicher*): Die Datei heißt `idserv.proto`.
  - **Angepasst:** „(Protocol Buffers: idserv.proto)“.
- **Z. 167, „gRPC protoc compiler“** (*irreführend*):
  - **Angepasst:** „generate the idserv.pb.go file with the Protocol Buffers compiler protoc and the Go plugin protoc-gen-go (with current versions additionally protoc-gen-go-grpc, which generates idserv_grpc.pb.go). Both are not part of the Go installation.“
  - Hinweis: Die vorhandene `idserv.pb.go` wurde noch mit dem alten `protoc-gen-go` (mit gRPC-Plugin) erzeugt. Ich habe sie nicht neu generiert.
- **`dp/idserv/remote/proxy/proxy.go:30`, `grpc.Dial(address, grpc.WithInsecure())`** (*veraltet*):
  - **Angepasst:** `grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))`. Durch die neue Import-Zeile verschiebt sich die Folienadresse von `/NewUUID/,49` auf `/NewUUID/,50`.

## 8.0 Systems Programming

- **Z. 21, „Today's OSs are built on a kernel of Assembler and C-Code (Linux, OSX/Darwin, Win32)“** (*veraltet*):
  - **Angepasst:** „Today's OS kernels are mostly built with Assembler and C code (Linux, macOS/Darwin, Windows NT) – Rust is used in the Linux kernel since 6.1“.
- **Z. 115, „Go has a wrapper package to use the C syscall function (#include<sys/syscall>)“** (*irreführend*):
  - **Angepasst:**
    - „syscall and golang.org/x/sys/unix call the system calls directly (in assembler, not via the C library) - like syscall(2) from <sys/syscall.h> in C“
    - „The syscall package is frozen: new code should use golang.org/x/sys“
- **Z. 131, „An image for a Go application could be empty, since Go has static linking“** (*irreführend*): Das gilt nur ohne cgo.
  - **Angepasst:** „… since Go links statically (without cgo: CGO_ENABLED=0)“ und der Hinweis „Files like CA certificates or time zone data must be added if needed.“
- **Z. 272–283, `cg()` mit cgroup v1 und `ioutil`** (*veraltet*):
  - **Angepasst:** `cg()` ist auf der Folie und in `sp/container.go` auf cgroup v2 umgestellt:
    - `/sys/fs/cgroup/container` mit `pids.max` und `cgroup.procs`.
    - Nach dem Ende des Containers lässt sich die cgroup mit `os.Remove` entfernen.
    - `os.WriteFile` statt `ioutil.WriteFile`.
    - In `sp/container.go` zusätzlich `//go:build` statt `// +build`.
  - **Getestet** auf dieser Maschine (cgroup2fs) in einem eigenen, benutzerbeschreibbaren Teilbaum (`user@1000.service/app.slice`): Das Limit von 20 Prozessen greift (`pids.peak` = 20), und die leere cgroup lässt sich mit `rmdir` entfernen. Direkt unter `/sys/fs/cgroup` braucht es root; das ist nicht getestet.
- **Z. 291, „cgo … does not require separate tooling“** (*irreführend*):
  - **Angepasst:** „The cgo C interface is easy to use – it only requires a C compiler (gcc/clang)“.
- **`sp/samples/syscall/pid.go:14`, `unix.Syscall(39, 0, 0, 0)`** (*sicher*): 39 gilt nur auf amd64.
  - **Angepasst:** `unix.Syscall(unix.SYS_GETPID, 0, 0, 0) // SYS_GETPID is 39 on linux/amd64`. Das Programm läuft.

## 9.0 Enterprise Programming – Modules

- **Z. 61, „Since 1.11: Go modules is the concept for the future“** (*veraltet*):
  - **Angepasst:** „Since 1.11: Go modules - the default since Go 1.16 (GOPATH mode and dep are obsolete)“. Der Wiki-Link ist ersetzt durch https://go.dev/ref/mod („The Go Modules Reference“, HTTP 200).
- **Z. 71ff, „Cooperation: Make sure your code is stable with the latest minor version…“** (*unsicher*): Minimal Version Selection wählt die minimal geforderte Version.
  - **Angepasst:** „Everybody works together to keep the ecosystem working: problems are fixed in new versions of a library. Go's Minimal Version Selection builds with the minimum required version of each dependency - upgrades are explicit (go get)“.
- **Z. 88, Bild von futureanalytics.ie** (*sicher*): 404.
  - **Angepasst:** Das Bild ist entfernt; die beiden Video-Links auf der Folie bleiben.

## Allgemein

- **Links auf `golang.org`, `godoc.org` und `play.golang.org`** funktionierten nur noch per Weiterleitung.
  - **Angepasst:**
    - `golang.org/pkg/*` → `pkg.go.dev/*`
    - `golang.org/cmd/cgo` → `pkg.go.dev/cmd/cgo`
    - `godoc.org/golang.org/x/sys` → `pkg.go.dev/golang.org/x/sys`
    - `play.golang.org/p/*` → `go.dev/play/p/*`
    - `golang.org` und `golang.org/doc` → `go.dev` bzw. `go.dev/doc`
  - Alle Links liefern HTTP 200, die drei Playground-Snippets existieren noch. Das Gopher-Bild auf `talks.golang.org` funktioniert und ist unverändert.
- **Foliendaten und Inhalte von 2019** (Termine der Studienarbeit 2020, Mentimeter-Code usw.).
  - **Nicht geändert:** Daten und historische Inhalte sind bewusst geblieben, wie bei der Jahreszahl in der README.

## Neu gefunden beim Gesamttest (nicht auf Folien)

- **`cp/locks/resourcemanager`, Data Race** (*sicher*): `go test -race` meldete ein Data Race, weil `String()` den Graphen ohne Lock las.
  - **Angepasst:**
    - `String()` nimmt jetzt den Mutex.
    - `Release()` weckt mit `Broadcast()` statt `Signal()` alle Wartenden, denn sie können auf verschiedene Ressourcen warten (gleiches Muster wie bei der Blocking Queue).
    - Der Race-Test ist 3× grün.

---

## PDF-Ausgabe und Folien-Layout

- **PDFs sahen anders aus als im present-Tool** (*sicher*):
  - Ursache 1: Chrome 158 lässt beim Drucken normalen Fließtext in Open Sans (Gewicht 400) weg. Absätze und Aufzählungen waren leer, nur Überschriften, Fettes und Code erschienen. Mit Chrome 144 (Januar 2026) trat das nicht auf.
  - Ursache 2: Das Folien-Layout von present ist nur für den Bildschirm definiert (`@media screen`). Im Druck galten A4 quer, verschobene Überschriften und an Links angehängte URLs.
  - **Angepasst** in `scripts/generate_pdfs.py`:
    - Das Skript fügt ein Druck-Stylesheet ein, das das Bildschirm-Layout nachbildet: eine Seite pro Folie, Seitengröße = Foliengröße (1100×700 px bei Widescreen, sonst 900×700).
    - `text-rendering: optimizeLegibility` umgeht den Chrome-Fehler.
    - Das Skript wartet, bis die Web-Fonts geladen sind.
    - Keine „Run“-Buttons und keine angehängten URLs im PDF.
    - Folien in Unterordnern (`studywork/`, `talks/`) werden mit erzeugt; einzelne Foliensätze lassen sich als Argument angeben.
  - Alle 13 PDFs sind neu erzeugt.
- **Code-Blöcke als Fließtext** (*sicher*): Das aktuelle present hängt eingerückte Zeilen direkt nach einem `- `-Aufzählungspunkt an dessen Text an. Diese Code-Blöcke erschienen deshalb als Fließtext, im Browser und im PDF.
  - **Angepasst:** An 41 Stellen eine Leerzeile vor dem Code-Block eingefügt (1.0, 4.0, 5.0, 6.0, 8.0).
- **Abgeschnittene Folien** (*sicher*): Der Inhalt war höher als die Folie und wurde unten abgeschnitten, auch im present-Tool. Gemessen in Chrome, Grenze 700 px.
  - **Angepasst:**
    - 1.2: Palindrom-Test auf eigener Folie; Gopher-Bild mit fester Größe.
    - 2.0, `Rational`: Konstruktor-Funktionen auf eigener Folie.
    - 2.0, `Stack`: auf zwei Folien aufgeteilt (Marker `END1 OMIT` in `oop/stack/stack.go`).
    - 2.0, Stack-Test: Die Folie zeigte die ganze Testdatei (ca. 1750 px). `TestStack` prüft die drei `Pop()`-Aufrufe jetzt in einer Schleife, die Folie zeigt nur diesen Test.
    - 2.0, `TestRational`: Die Stringer-Prüfung steht im eigenen Test `TestRationalString`.
    - 3.0, Embedding: Aufzählung gestrafft.
    - 4.0: Grammatik auf zwei Folien (vollständige Grammatik / Parser- und Lexer-Regeln); ANTLR-Schritte 3 und 4 zusammengefasst.
    - 5.0: Word Count prüft mit `maps.Equal` statt dreier `if`-Abfragen, der Banner-Kommentar ist entfernt (`fp/streams/streams_test.go`); Kommentar beim Go-Palindrom in die Code-Zeile verschoben.
    - 6.0: `BlockingQueue` Put/Take auf zwei Folien. Die Marker `// A1`/`// A2` erschienen auf der Folie und heißen jetzt `// A1 OMIT`/`// A2 OMIT`.
    - 8.0: Plattform-Folie zeigt `pid.go` ab `import`; erster Punkt gekürzt; Bild auf Folie 3 kleiner.
    - Übungsfolien (1.2, 2.0, 3.0), Moore-Grafik und Philosophen-Bild (6.0) sowie das Proxy-Bild im Talk etwas kleiner.
- **Externe Bilder** (*sicher*): Zwei Wikimedia-Bilder lieferten HTTP 400, denn Wikimedia liefert nur noch bestimmte Vorschaubreiten aus.
  - **Angepasst:**
    - Ringmodell in 8.0: Breite 2560 → 1280 px.
    - „Knights of the Lambda Calculus“ in 5.0: Breite 316 → 330 px.
    - Gopher-Bild in 1.2: direkt von go.dev statt talks.golang.org (Weiterleitung).

---

## Bereits vorher behoben (Commit `fdfd0ce`, 2. Dezember 2026)

- Schreib- und Grammatikfehler in allen 13 Foliensätzen.
- Übersetzungsreste in 2.0: unsichtbare Zeichen und nicht kompilierbare Inline-Code-Blöcke.
- Abgeschnittene Code-Ausschnitte (Palindrom-Test, Buch-Index).
- `SUCCESSOR` im Lambda-Kalkül: Statt `y(w)(y)(x)` jetzt `y(w(y)(x))`, in `fp/lambdacalculus/main.go` und auf Folie 5.0. Die Ausgabe stimmte vorher nur zufällig, weil `Printer` sein Argument unverändert zurückgibt.
- `basics/flags`: `flag.Parse()` wurde zu spät aufgerufen, dadurch erschien die Usage-Ausgabe immer.
- `dp/idserv/remote/proxy`: Bei einem RPC-Fehler gab es einen nil-Pointer-Zugriff.
- Falsche Kommentare: Blocking Queue „LIFO“ → FIFO, `prevLogIndex` in der Raft-Schnittstelle, Package-Kommentar des Lexers, Konstruktor von `Rational`.
