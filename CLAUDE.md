# chess-server

## Revisión de tests

Para revisar los tests, la cobertura o si la suite es suficiente para continuar, usa el agente `test-coverage-reviewer` (`.claude/agents/test-coverage-reviewer.md`). Mide la cobertura e introduce errores en copias temporales para ver cuáles no se detectan. No modifica el repo ni escribe código.

## Diseño de la interfaz web

Para diseñar o cambiar el aspecto de la página, el tablero o las piezas, usa el agente `templ-stylist` (`.claude/agents/templ-stylist.md`). Solo edita archivos `.templ` con clases de Tailwind CSS. Lo que necesite del backend (campos exportados, rutas, archivos estáticos, JavaScript) lo lista al final de su respuesta para que el usuario lo agregue.
