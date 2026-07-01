# Cert Web — note architetturali

Documento di riferimento per estensioni future. Leggere prima di aggiungere pagine, auth, o nuove integrazioni humapi.

## Decisioni di design

### Server-driven UI (stile irgo)

Il browser non consuma JSON per aggiornare l'UI. Le azioni Datastar (`@get`, `@post`) ricevono stream SSE con `datastar-patch-elements` che morphano o appendono HTML renderizzato da templ lato server.

**Vantaggi:** logica e rendering restano in Go; niente stato duplicato nel client; transizioni fluide con Idiomorph.

**Quando usare JSON:** solo se serve un client esterno o API pubblica — non per l'UI interna.

### Nessun bundler frontend

Bulma, Datastar e Font Awesome da CDN. CSS custom minimo in `static/app.css`. Evitare npm salvo necessità assoluta (es. build Bulma custom).

### Componenti templ vs cartella frontend

I frammenti riutilizzabili vivono in `components/`. Le pagine in `pages/` compongono i componenti. Ogni elemento patchabile via SSE deve avere un `id` univoco e stabile.

### humapi come unica fonte dati SSL

certweb non duplica la logica in `humapi/services/ssl`. Il client in `internal/humapi` traduce le risposte JSON (incluso il campo `info` come stringa JSON annidata) in struct tipizzate per i template.

---

## Datastar — pitfalls noti

### Attributi speciali vs eventi DOM

| Uso              | Sintassi corretta                         | Sintassi errata (ignorata)   |
|------------------|-------------------------------------------|------------------------------|
| Poll periodico   | `data-on-interval__duration.5s__leading`  | `data-on:interval__duration.5s` |
| Al caricamento   | `data-on-load`                            | `data-on:load`               |
| Click            | `data-on:click`                           | —                            |

Gli eventi DOM standard usano `data-on:click`, `data-on:keydown`, ecc.  
`interval` e `load` sono **attributi dedicati** con trattino, non modificatori di `data-on`.

### Modificatore `__leading`

Su `data-on-interval`, `__leading` esegue subito il primo poll senza attendere il primo intervallo.

### Polling heartbeat

L'attributo `data-on-interval` è sul `#connection-status` stesso, così il poll è collegato all'elemento che viene aggiornato. L'handler `GET /api/heartbeat` fa morph outer di `#connection-status`.

### Signal e binding

Lo stato condiviso (es. `domain`) vive in `data-signals` sull'elemento `<html>`. Gli input usano `data-bind:domain`. Le POST inviano i signal al server; `datastar.ReadSignals` li deserializza.

---

## Estensioni pianificate (non implementate)

### Autenticazione (Accedi / Registrati)

- Navbar già predisposta con link placeholder
- Probabile flusso: session cookie + middleware Chi; pagine login/register come templ full-page; azioni Datastar per form
- humapi non ha ancora endpoint auth — certweb potrebbe avere auth propria o attendere humapi

### Lista cronologia ricerche

- Oggi ogni ricerca appende una card in `#results`
- Per persistenza: session server-side o localStorage via `data-signals` + `sse.MarshalAndPatchSignals`
- Per rimuovere duplicati stesso dominio: `sse.RemoveElement` prima dell'append o dedup lato handler

### Dashboard real-time

- Pattern irgo: hub SSE con `Broadcast` per metriche live
- Richiede `datastar` hub o goroutine con subscriber map — fuori scope attuale

### Errori humapi più granulari

- Oggi errori generici in italiano
- Miglioramento: mappare status HTTP humapi (404, 500) su messaggi specifici nel componente `ErrorCard`

---

## Checklist nuova feature

1. Componente templ con `id` stabile
2. Handler SSE (non JSON) per azioni UI
3. Route in `cmd/server/main.go`
4. `make generate && make build`
5. Test manuale con humapi attivo
6. Stringhe UI in italiano
