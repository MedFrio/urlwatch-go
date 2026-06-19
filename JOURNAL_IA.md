# Journal IA

J'ai utilisé l'IA pour structurer rapidement le mini-projet URLWatch, proposer un découpage en packages et générer une première base de code.

J'ai accepté l'idée d'interfaces minimales `Checker` et `Store`, car elle correspond au sujet et facilite les tests sans réseau. J'ai aussi conservé le worker pool avec fan-out/fan-in, mais j'ai vérifié les fermetures de channels et l'usage de `WaitGroup`.

J'ai rejeté l'ajout d'une base SQLite en première version, car le sujet la place en bonus et le socle fonctionnel/testé était prioritaire. J'ai choisi `net/http` plutôt que Gin pour éviter une dépendance externe et rester proche de la bibliothèque standard.

J'ai modifié les propositions pour que les erreurs JSON respectent le contrat exact, que `/healthz` ne pollue pas les logs, et que les tests utilisent des mocks déterministes.
