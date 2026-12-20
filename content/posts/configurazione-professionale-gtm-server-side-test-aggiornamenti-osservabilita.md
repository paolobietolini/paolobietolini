---
title: Configurazione professionale di GTM server-side (2/3) – Test, aggiornamenti e osservabilità
description: Il browser registra cento iscrizioni e il server ne conta cento. Siamo sicuri che siano le stesse? Come testare un form e accorgersi se si perdono o si duplicano gli eventi.
translation: running-server-side-gtm-in-production-testing-updates-observability
lang: it
date: 2026-12-20
tags: [sgtm-handbook, server-side]
---

Mettiamo che ieri il browser abbia registrato cento iscrizioni alla newsletter. Vado a vedere quante ne ha registrate il tagging server. Cento.

A questo punto chiuderei il ticket. Prima di farlo, però, prendiamo tre di quelle cento iscrizioni e guardiamole una per una.

| Iscrizione | Browser | Server |
| --- | ---: | ---: |
| A | 1 | 1 |
| B | 1 | 0 |
| C | 1 | 2 |
| **Totale** | **3** | **3** |

Mi sono perso B per strada e ho contato C due volte. Se confronto i totali posso andare avanti così per mesi.

Nella [prima parte](/posts/configurazione-professionale-gtm-server-side-infrastruttura-rilascio/) avevo aggiunto un tag per mandare a Meta le iscrizioni alla newsletter, ticket `TRK-142`. Sei mesi dopo, a dirmi che le stavo contando due volte era stato il marketing.

Eppure, prima di pubblicare, il form l’avevo provato. E funzionava.

## Cosa ho testato nel form?

Apro il sito in Preview, inserisco il mio indirizzo email, clicco su *Iscriviti* e vedo partire il tag. Tutto a posto?

Riprovo togliendo la chiocciola dall’indirizzo. Il form mi dice che ho sbagliato a scrivere l’email. Se il tag parte anche stavolta, ho un problema.

Alla prima prova un tag che scatta al clic sul pulsante e uno che scatta alla conferma dell’iscrizione mi sarebbero sembrati identici. È bastato togliere una chiocciola per distinguerli.

Per questo mi tengo davanti i tre casi di test di `TRK-142`.

| Prova | Quante nuove iscrizioni mi aspetto di inviare a Meta? |
| --- | ---: |
| Il sito mi conferma che sono iscritto | 1 |
| Il form rifiuta l’indirizzo | 0 |
| Ricarico la pagina di conferma | 0 |

In Dyson rifacevamo tutti i test dopo ogni pubblicazione. La chiamavamo *post-publish validation*. È un modo piuttosto efficace di scoprire che ho testato benissimo un workspace e ne ho pubblicato un altro.

All’epoca usavamo sGTM quasi solo come proxy e i controlli si fermavano per lo più al browser. Qui il tag di Meta gira sul server. Come faccio a sapere se è partito una volta sola?

### Seguiamo un’iscrizione

Supponiamo che, quando il sito riceve la conferma dell’iscrizione, scriva nel data layer queste due informazioni.

```js
dataLayer.push({
  event: 'newsletter_signup',
  event_id: 'C'
})
```

`newsletter_signup` mi dice che qualcuno si è iscritto. `C` mi dice **quale iscrizione sto guardando**. Sul sito userei un codice univoco generato al momento dell’iscrizione. Se ricarico la pagina e il sito mi mostra di nuovo la stessa conferma, il codice deve rimanere lo stesso.

Nella Preview del container web cerco l’evento e controllo quali tag sono partiti. Poi apro *Network*, la scheda del browser che mostra le richieste di rete. Cerco quella diretta al mio dominio di raccolta. Si è portata dietro `C`? Perché succeda devo aver configurato il tag per leggere e inviare l’identificativo.

Apro la [Preview del container server](https://developers.google.com/tag-platform/tag-manager/server-side/debug?hl=it) e cerco la stessa richiesta. Il *client* è il componente di sGTM che la legge e ne ricava i dati dell’evento. Ritrovo `C` anche lì? Bene. Ora posso aprire il tag di Meta, contare le richieste in uscita e leggere le risposte.

Se `C` è arrivata al server ma è sparita dai dati dell’evento, so già dove andare a guardare. Posso lasciare in pace chi ha scritto il form.

### Come rifare la prova senza compilare il form

Dopo la terza o quarta correzione al tag server, anche il più appassionato sostenitore dei test manuali si sarà stancato di iscriversi alla newsletter.

A questo punto so già cosa ha mandato il browser. Posso ripetere quella richiesta dal terminale con `curl` e vedere cosa ne fa il server.

Nel menu della Preview del server c’è la voce *Send requests manually*. Mi dà il valore di un [header da aggiungere alla richiesta](https://www.simoahava.com/gtmtips/preview-server-side-google-tag-manager/) per farla comparire nella mia sessione di Preview. Se uso il client GA4, la prova può essere questa.

```bash
curl -i -G 'https://analytics.example.com/g/collect' \
  -H "X-Gtm-Server-Preview: ${PREVIEW_HEADER}" \
  --data-urlencode 'v=2' \
  --data-urlencode 'tid=G-TEST123456' \
  --data-urlencode 'cid=123.456' \
  --data-urlencode 'en=newsletter_signup' \
  --data-urlencode 'ep.event_id=C'
```

Sostituite il dominio e il measurement ID con quelli di test e assegnate a `PREVIEW_HEADER` il valore della sessione corrente. I tag possono inviare dati anche in Preview, quindi controllate prima che puntino a destinazioni di test.

Con una sola esecuzione mi aspetto di vedere un evento e, per la configurazione di `TRK-142`, una richiesta in uscita verso Meta. Se lancio `curl` due volte ho mandato due richieste io. È un dettaglio che diventa piuttosto importante quando cerco di capire chi stia duplicando cosa.

Potrei anche cancellare il form dal sito e questa prova continuerebbe a funzionare. Del resto, ho appena fatto di tutto per saltarlo.

## Quali controlli vale la pena automatizzare?

Giovedì pubblico e rifaccio le tre prove sul sito, fuori dalla Preview. Uso dati di test riconoscibili e verifico anche cosa riceve Meta. Funziona tutto.

Lunedì qualcuno aggiorna la pagina di conferma. L’iscrizione va ancora a buon fine, ma il sito ha smesso di scrivere `newsletter_signup` nel data layer. In GTM nessuno ha toccato niente. Che motivo avrei di rifare i test proprio lunedì?

Finché lavoro al form mi viene naturale provarlo. Una volta chiuso il ticket dovrei ricordarmi di tornarci anche quando sto lavorando a tutt’altro.

Automatizzerei per prima l’iscrizione riuscita. Ogni mattina farei compilare il form a un browser. Userei un indirizzo di prova diverso ogni volta, altrimenti dal secondo giorno potrei finire col testare solo il messaggio “Sei già iscritto”. Dopo la conferma mi aspetto una richiesta verso il mio server. Se manca o il server risponde con un errore, voglio ricevere un’email.

[Playwright](https://playwright.dev/docs/network) permette di pilotare un browser e di osservare le stesse richieste che guardavo a mano in Network. Questo è il pezzo del test che aspetta la risposta. Il form è già compilato e, in questo esempio, il nome dell’evento è nell’URL.

```js
const response = page.waitForResponse(res => {
  const url = new URL(res.url())
  return url.origin === 'https://analytics.example.com'
    && url.pathname === '/g/collect'
    && url.searchParams.get('en') === 'newsletter_signup'
})

await page.getByTestId('newsletter-submit').click()
const hit = await response
if (!hit.ok()) throw new Error('HTTP ' + hit.status())
```

Comincio ad aspettare **prima** del clic. Se lo faccio dopo, rischio di perdermi la risposta. Se il vostro tag invia il nome dell’evento nel corpo di una POST, dovrete cercarlo lì. Partite da quello che vedete in Network sul vostro sito.

Questo controllo si accorgerebbe del problema di lunedì. Passerebbe tranquillamente, però, se il browser mandasse due richieste e la prima andasse a buon fine. Per coprire anche il terzo caso della tabella, terrei il conto delle richieste relative alla stessa iscrizione fino alla fine della prova, ricaricamento compreso. Il totale deve rimanere uno.

Chi esegue il test ogni mattina? Se gli sviluppatori hanno già una serie di test automatici per il sito, chiederei di aggiungere il nostro e di avvisarmi via email quando fallisce. Poi proverei a sbagliare apposta il nome dell’evento nel test. Voglio vedere arrivare quell’email.

## Cosa può cambiare senza che io pubblichi in GTM?

Può cambiare il sito, come lunedì. Può cambiare anche il software che esegue il container server. E qui, se vi chiedo che versione avete in produzione, ci sono due risposte giuste.

| Se voglio sapere… | Dove guardo in GTM |
| --- | --- |
| Quali tag, trigger e variabili sono online | In *Versioni* cerco la versione pubblicata del container |
| Quale software li esegue sul server | Nel container server apro *Admin → Container settings* e leggo la versione dell’immagine Docker |

Posso pubblicare in GTM ogni settimana e avere sul server la stessa immagine Docker da un anno.

Anche se si chiama `stable`? Sì. Su [Cloud Run](https://docs.cloud.google.com/run/docs/deploying?hl=it), quando distribuisco il servizio, quel nome viene associato a una precisa immagine. Se domani Google usa `stable` per indicarne una più recente, il mio servizio continua a eseguire quella vecchia finché non distribuisco una nuova revisione con l’immagine aggiornata.

### Quanto posso aspettare prima di aggiornare?

Google [consiglia di aggiornare almeno a ogni versione principale](https://developers.google.com/tag-platform/tag-manager/server-side/cloud-run-setup-guide?provisioning=manual). La versione principale è il primo numero. Se uso la `4.6.0`, la prossima versione principale è la `5.0.0`.

La parola interessante nella raccomandazione di Google è *almeno*.

L’11 novembre 2026 è uscita [Node.js 24.22.3](https://nodejs.org/en/blog/release/v24.22.3/), una versione che correggeva problemi di sicurezza nel software su cui gira sGTM. Il 17 novembre Google l’ha inclusa nell’immagine `4.7.0` del tagging server.

Se fossi rimasto alla `4.6.0` in attesa della `5.0.0`, avrei continuato a usare la vecchia versione di Node.js, senza quelle correzioni. E avrei potuto installarle già il 17 novembre.

Fra il 2 febbraio e il 14 dicembre 2026 nelle [note di rilascio](https://developers.google.com/tag-platform/tag-manager/server-side/release-notes) conto nove versioni, dalla `4.2.0` alla `4.10.0`. Tutte e nove riportano aggiornamenti di sicurezza.

Se usate un hosting gestito, chiedete al provider chi aggiorna l’immagine e come fate a sapere quando è cambiata. Se la gestite voi, nel repository trovate [check-image-update](https://github.com/paolobietolini/sgtm-handbook/tree/main/tools/check-image-update). Segnala quando c’è una nuova immagine. La decisione di installarla resta a voi.

Io aggiornerei sia il tagging server sia il preview server e rifarei le tre prove della newsletter. Questa volta in GTM non ho pubblicato proprio niente.

## Il server risponde. E le iscrizioni?

Facciamo una prova mentale. Metto in pausa il tag di Meta. Cosa succede al server?

Continua a ricevere richieste e a rispondere. Il test nel browser può passare, la newsletter continua a raccogliere iscritti e a Meta non arriva più nulla.

Quando parlo di *osservabilità* mi interessa soprattutto questo. Se domattina mancano venti iscrizioni, con le informazioni che ho raccolto oggi riesco a capire dove si sono fermate?

Partirei da due controlli che posso fare anche se gestisco GTM da solo.

- **Il server risponde?** Posso chiedere a un servizio di monitoraggio di aprire a intervalli regolari [`/healthy`](https://developers.google.com/tag-platform/tag-manager/server-side/manual-setup-guide) sul dominio di raccolta. Se il server smette di rispondere correttamente per più controlli di seguito, mi arriva un’email. Google mostra [come impostare il controllo e la notifica](https://docs.cloud.google.com/monitoring/monitoring-uptime?hl=it).
- **L’iscrizione arriva a destinazione?** Faccio un’iscrizione di prova riconoscibile e la cerco anche fra gli eventi ricevuti dalla piattaforma. Un modo per capire se l’ho trovata è cercare il codice dell’iscrizione, se la piattaforma lo espone.

Su un sito con tre iscritti a settimana partirei da qui. Un martedì senza iscrizioni potrebbe essere un martedì qualsiasi. Se manca proprio l’iscrizione di prova delle nove, ho un buon motivo per indagare.

### Se uso Cloud Run, dove guardo?

Nella console di Cloud Run apro il servizio di tagging e guardo il grafico delle [richieste suddivise per codice di risposta](https://developers.google.com/tag-platform/learn/sst-fundamentals/9-sst-monitoring?hl=en). Mi interessa sapere se, nell’ora in cui ho perso le iscrizioni, il server ha cominciato a rispondere con più errori del solito.

Se aumentano gli errori del server (`5xx`), controllo quante copie del tagging server erano attive (le istanze) e quanta CPU stavano usando. Poi apro [Logs Explorer](https://docs.cloud.google.com/logging/docs/view/logs-explorer-interface?hl=it). Il grafico mi dice *quando* guardare. I log, se li ho conservati, mi permettono di esaminare le singole richieste.

| Filtro da usare in Logs Explorer | Cosa cerco nell’intervallo interessato |
| --- | --- |
| `httpRequest.status >= 400` | Quali richieste sono fallite e a quale indirizzo erano dirette |
| `severity = "ERROR"` | Altri errori registrati dal servizio |
| `logName: "stdout"` | Eventuali messaggi scritti dai template con `logToConsole` |

Se invece il server risponde regolarmente, torno alla tabella di inizio articolo. Come la costruisco per le iscrizioni di ieri, quando la Preview era chiusa?

## Dove ho perso B?

Immaginate due fogli di calcolo. Sul primo scrivo una riga ogni volta che il container web vede la conferma dell’iscrizione. Sul secondo scrivo una riga quando il client del server ha ricavato l’evento dalla richiesta. Su entrambi annoto l’ora e il codice dell’iscrizione. L’indirizzo email non mi serve.

Il dettaglio a cui fare attenzione è **chi scrive sul primo foglio**. Se affido al tagging server il compito di compilare entrambi, quando la richiesta di B si perde prima di arrivare al server, B sparisce da tutti e due. I conti tornano di nuovo.

Per questo manderei la prima osservazione a un indirizzo separato del sito, indipendente da sGTM. Farei scrivere entrambe le sorgenti in BigQuery, dove posso confrontare le due tabelle con una query. Per il lato server esiste anche un [template pubblicato da Google](https://github.com/google/sgtm-ga4-to-bigquery), senza supporto ufficiale, che scrive una riga per hit GA4.

Se volete provare il confronto, questa query contiene già i dati delle tre iscrizioni. Potete eseguirla in BigQuery senza collegarla al vostro sito.

```sql
WITH observations AS (
  SELECT 'A' AS event_id, 'web' AS stage UNION ALL
  SELECT 'B', 'web' UNION ALL
  SELECT 'C', 'web' UNION ALL
  SELECT 'A', 'server' UNION ALL
  SELECT 'C', 'server' UNION ALL
  SELECT 'C', 'server'
),
counts AS (
  SELECT event_id,
    SUM(CASE WHEN stage = 'web' THEN 1 ELSE 0 END) AS web_hits,
    SUM(CASE WHEN stage = 'server' THEN 1 ELSE 0 END) AS server_hits
  FROM observations
  GROUP BY event_id
)
SELECT *
FROM counts
WHERE web_hits <> 1 OR server_hits <> 1
ORDER BY event_id
```

Restano B e C. Provate ad aggiungere una riga per B lato server. Poi aggiungete una seconda riga per C anche lato web. C continua a comparire, perché due invii da entrambe le parti sono sempre due invii per una sola iscrizione.

Con i dati veri confronterei solo le iscrizioni per cui mi aspetto entrambe le osservazioni. Lascerei il tempo alle due sorgenti di scrivere i dati e controllerei a parte le righe senza identificativo. Se un’iscrizione manca da entrambe le tabelle, mi serve un riscontro indipendente, per esempio l’elenco delle iscrizioni confermate dal sito.

E il tag di Meta che avevo messo in pausa? Le due tabelle potrebbero combaciare perfettamente. Per `TRK-142` aggiungerei un terzo foglio con una riga per ogni tentativo di invio a Meta e il relativo esito. Per sapere cosa Meta abbia effettivamente elaborato controllo anche la destinazione.

## Come faccio a ricevere un avviso?

Sono riuscito a evitare di compilare il form ogni mattina e adesso devo ricordarmi di aprire BigQuery. Direi che posso fare di meglio.

La query restituisce una riga per ogni iscrizione da controllare. Nell’esempio sono due, B e C. Se domani va tutto bene, quante righe mi aspetto? Zero.

1. In BigQuery [programmo il confronto](https://docs.cloud.google.com/bigquery/docs/scheduling-queries?hl=it) sui dati reali, per esempio ogni ora, lasciando un margine per i dati in ritardo.
2. In [Cloud Monitoring](https://docs.cloud.google.com/bigquery/docs/create-alert-scheduled-query?hl=it) scelgo la query della newsletter e imposto un avviso sul numero di righe che ha restituito. Nel nostro esempio basta una riga per avvisarmi. Su un sito dove qualche discrepanza è abituale sceglierei la soglia dopo aver osservato il traffico.
3. Scelgo chi riceve l’email. Per provare che funzioni, uso il mio indirizzo e i dati di A, B e C con la soglia a zero.

L’email mi serve per sapere che c’è qualcosa da controllare. Apro il risultato della query per sapere cosa. Per B cerco dove si è interrotto il percorso. Per C verifico se il server ha ricevuto due richieste o se da una sola richiesta ho ricavato due righe.

Un’ultima cosa. Se la query smette di funzionare, Cloud Monitoring può continuare a mostrarmi l’ultimo conteggio disponibile. Se era zero, rischio di dormire sonni tranquilli per un bel po’. Per questo mi farei avvisare anche se il confronto fallisce e controllerei che le due sorgenti continuino a scrivere.

Abbiamo trovato C due volte. Adesso che ne facciamo della seconda? E se l’identificativo manca o non ho il consenso per mandare l’evento a Meta? Nella terza parte metto insieme questi casi e le regole che decidono quali dati possono uscire dal tagging server.

Gli esempi e gli strumenti sono in [sgtm-handbook](https://github.com/paolobietolini/sgtm-handbook). Gli articoli della serie sono sotto il tag [#sgtm-handbook](/tags/sgtm-handbook/).
