---
title: Configurazione professionale di GTM server-side (3/3) – Contratto sul dato e governance
description: Due eventi con lo stesso ID. Quante iscrizioni sono? Decidere cosa raccogliere, gestire gli eventi scartati in sGTM e contare le iscrizioni in BigQuery.
lang: it
date: 2026-12-21
translation: running-server-side-gtm-in-production-data-contracts-governance
tags: [sgtm-handbook, server-side]
---

La seconda C me la tengo.

Nella [seconda parte](/posts/configurazione-professionale-gtm-server-side-test-aggiornamenti-osservabilita/) ho seguito tre iscrizioni alla newsletter dal browser al tagging server.

| Iscrizione | Browser | Server |
| --- | ---: | ---: |
| A | 1 | 1 |
| B | 1 | 0 |
| C | 1 | 2 |
| **Totale** | **3** | **3** |

Avevo lasciato una domanda aperta. Adesso che so di aver contato C due volte, che ne faccio della seconda?

Se domattina chi gestisce la newsletter mi chiede quante iscrizioni distinte ho visto sul server, la risposta è due, A e C. Se cinque minuti dopo uno sviluppatore mi chiede quante volte il server ha registrato C, vorrei poter rispondere di nuovo due.

Se avessi buttato via la seconda C appena arrivata, una delle due risposte l’avrei già sbagliata.

## Con chi lo faccio, questo contratto?

Se oggi mi chiedessero di progettare la raccolta dati di un e-commerce, una delle prime cose che farei è parlare con chi quei dati li userà.

Ho un debole per il data modelling. Lasciato a me stesso, potrei passare parecchio tempo a disegnare un modello dati bellissimo per poi scoprire che sono l’unico a interrogarlo.

Prendiamo un `purchase`. Chi gestisce le campagne vuole sapere il prima possibile che qualcuno ha fatto un ordine. Il team di prodotto potrebbe voler sapere da quale lista di prodotti è partito il cliente. Chi calcola il fatturato netto del mese dovrà sapere anche se l’ordine è stato annullato o rimborsato.

Se una settimana dopo il cliente restituisce un paio di scarpe, che ne faccio del `purchase` della settimana scorsa? Se sto studiando come le persone usano il sito, voglio ancora sapere che quel cliente ha completato il checkout. Per capire quanto abbiamo guadagnato con quelle scarpe vorrei vedere anche cosa è successo nel gestionale degli ordini.

A essere precisi, ricevere un `purchase` mi dice che qualcuno mi ha mandato un `purchase`. Anche solo per stabilire se dietro c’è un ordine, mi farebbe comodo un ID che il gestionale riconosca.

## Cosa metto nel data layer?

Tempo fa ho scritto di [come progetterei il data layer di un e-commerce](/posts/datalayer-design/). Un piccolo dettaglio continua a darmi fastidio. In `page_view` l’azione viene dopo l’oggetto. In `add_to_cart` viene prima. Io preferisco scegliere un ordine solo e scrivere `productView`, `cartAdd` e `orderComplete`. Quando mando gli eventi a GA4 traduco i nomi in quelli che Google si aspetta.

Di naming convention possiamo discutere per ore. Io mi metterei d’accordo su cosa significa `productId` prima di scrivere la prima riga di codice.

Mettiamo che stia guardando una scarpa disponibile in tre colori e otto taglie. L’ID identifica il modello, la scarpa rossa o la scarpa rossa numero 42? Se il magazzino tiene le scorte per taglia e io gli do il codice del modello, posso scrivere la query più elegante del mondo e continuare a non avere idea di quale paio sia uscito dal magazzino.

Diciamo che ci siamo accordati per usare l’ID della variante. Devo mandare anche la categoria?

Dipende. Se mi serve per un’analisi in BigQuery e ho il catalogo, posso recuperarla da lì. Se il team vive nel report e-commerce di GA4, posso mandarla con l’evento o valutare l’[importazione dei dati degli articoli](https://support.google.com/analytics/answer/10071144?hl=it). In entrambi i casi userei la classificazione del catalogo aziendale.

A chi mi ha chiesto la categoria farei un’altra domanda. Vuoi sapere in quale categoria sono le scarpe oggi o dove le ha trovate il cliente a gennaio?

A giugno le scarpe potrebbero essere finite nell’outlet. Per ricostruire la categoria di gennaio mi serve il catalogo com’era allora oppure una traccia della categoria in quel momento. E il catalogo potrebbe non aiutarmi affatto a stabilire che quelle scarpe erano terze nella lista dei prodotti consigliati.

È così che deciderei cosa raccogliere, finché sono in tempo per farlo. Se domani avessi soltanto l’ID, cosa riuscirei a ricostruire? Come arricchire gli eventi con i dati del backend lo lascio a un altro articolo.

## Torniamo alla newsletter

Nella [prima parte](/posts/configurazione-professionale-gtm-server-side-infrastruttura-rilascio/) il marketing mi aveva chiesto di mandare a Meta le iscrizioni alla newsletter che già tracciavo in GA4. Il ticket si chiamava `TRK-142`. Immaginate di assegnarlo domani a uno sviluppatore che non ha letto nessuno dei due articoli.

Quando deve partire l’evento? Quando il form mostra un messaggio di conferma? E se il sito mostra esattamente lo stesso messaggio a chi è già iscritto?

Per questo esempio io e il team della newsletter ci accordiamo per contare **una nuova iscrizione confermata dal servizio che gestisce la lista**. Un indirizzo già presente nella lista non conta di nuovo. Se mi cancello e mi iscrivo di nuovo sei mesi dopo, quella è una nuova iscrizione.

Questo è quello che metterei sul sito.

```js
dataLayer.push({
  event: 'newsletterSignup',
  signup: {
    eventId: 'C',
    listId: 'weekly',
    schemaVersion: 'v1'
  }
})
```

E questo è il contratto che allegherei al ticket.

| Campo | Chi lo fornisce e su cosa posso contare |
| --- | --- |
| `eventId` | Il servizio di iscrizione genera un ID per ogni nuova iscrizione. Se ripete la conferma, riusa lo stesso ID. Gli ID sono univoci fra tutte le liste. |
| `listId` | Identifica la newsletter. Per ora accettiamo `weekly` e `monthly`. |
| `schemaVersion` | Il sito mi dice quale versione dell’accordo sta usando. Questa è la `v1`. |

L’ID identifica l’iscrizione. Se usassi l’indirizzo email, due iscrizioni della stessa persona a sei mesi di distanza sembrerebbero un duplicato. Per questo conteggio, comunque, l’email non mi serve.

Nel container web associo `newsletterSignup` al `newsletter_signup` della seconda parte e mando `event_id`, `list_id` e `schema_version`. Se domani lanciamo una newsletter quotidiana, mi conviene aggiornare i sistemi che leggono `list_id` prima di andare online. Altrimenti il giorno del lancio scarterò tutte le iscrizioni alla nuova lista, dalla prima all’ultima. Con grande efficienza, peraltro.

## Che ne faccio dei dati sbagliati?

Mi è capitato di ricevere in produzione dati in un formato diverso da quello concordato e di raccoglierli lo stesso. Perché? Perché non avevo tempo di fare altro.

Il guaio è che ogni analista che usa quei dati può finire per spendere il tempo che ho risparmiato io. E ognuno può risolvere lo stesso problema in modo un po’ diverso.

Controllerei l’evento della newsletter in tre punti.

1. **Sul sito.** Chiedo allo sviluppatore di provare una conferma senza ID. Il test deve fallire prima del rilascio. Se succede in produzione, la persona deve potersi iscrivere lo stesso.
2. **Nel container web.** Controllo che le variabili lette da GTM appartengano alla conferma corrente. Provo due iscrizioni di fila, la seconda senza ID. Se vedo ancora il primo ID, ho appena inventato un duplicato.
3. **Sul server, prima di smistare l’evento.** Controllo cosa è arrivato davvero. Aver chiamato il campo `eventId` sul sito ed `event_id` il parametro in uscita mi ha già dato un’ottima occasione per sbagliare.

Se manca l’ID, in questa implementazione impedisco all’evento di raggiungere le destinazioni. Dove è consentito, registro l’ora, il nome dell’evento e il motivo dello scarto, `BAD_ID`. In quel campo potrei aver ricevuto praticamente qualsiasi cosa. Preferisco che il contenuto resti fuori dai log.

C’è un piccolo inghippo. Se è il sito a bloccare l’evento perché manca l’ID, quante righe trovo nella tabella degli scarti del server? Zero. Qualunque controllo scarti un evento deve avere un modo per segnalarlo. Nell’esempio la funzione sul sito restituisce il motivo a chi l’ha chiamata. Sul server ho un tag dedicato.

Su Cloud Run posso cominciare con un [contatore basato sui log](https://docs.cloud.google.com/logging/docs/logs-based-metrics/counter-metrics?hl=it). Il template deve avere il [permesso di scrivere log in produzione](https://developers.google.com/tag-platform/tag-manager/server-side/permissions?hl=it#logging). Per analizzare gli scarti nel tempo posso anche scriverli in una tabella separata con [`BigQuery.insert`](https://developers.google.com/tag-platform/tag-manager/server-side/api?hl=it#bigquery).

Questa tabella mi permette di contare gli errori e capirne la causa. Dal solo `BAD_ID` non ho modo di ricostruire l’iscrizione mancante. Per quella tornerei al servizio che l’ha confermata.

## E se C è valida ma non posso mandarla a Meta?

Mettiamo che chi si è iscritto abbia rifiutato il consenso pubblicitario. Per questo esempio supponiamo che io possa mandare C a GA4 per l’analisi del sito e registrarla in BigQuery.

C arriva al tagging server due volte. Entrambe le volte ha un ID valido, la lista giusta e la versione dello schema che mi aspetto. Apro la Preview del container server. Cosa dovrei vedere?

- **GA4.** Il tag manda `newsletter_signup` a ogni arrivo. Mi aspetto due richieste in uscita.
- **BigQuery.** Scrivo due righe nella tabella degli arrivi. Per ognuna registro l’ora di arrivo, il nome dell’evento, `event_id`, `list_id` e `schema_version`.
- **Meta.** Il tag non parte mai. Controllo anche le richieste in uscita. Verso Meta me ne aspetto esattamente zero.

Quante righe trovo per C nella tabella degli scarti? Zero anche lì. L’iscrizione è valida e il tag di Meta ha fatto esattamente quello che gli avevo chiesto.

Se nella [seconda parte](/posts/configurazione-professionale-gtm-server-side-test-aggiornamenti-osservabilita/) avessi impostato un avviso per ogni iscrizione vista sul server e assente da Meta, adesso avrei per le mani un falso allarme. Per quel confronto devo partire solo dalle iscrizioni che potevo mandare a Meta. Che C sia arrivata due volte, però, voglio saperlo lo stesso.

## Quante volte conto C?

In BigQuery la prima cosa che farei è dare due nomi diversi alle cose che sto contando. In una tabella una riga rappresenta un arrivo al server. In un’altra rappresenta un’iscrizione distinta osservata dal server.

Se avete lavorato con Databricks riconoscerete la [medallion architecture](https://docs.databricks.com/gcp/en/lakehouse/medallion). Per la newsletter ne prendo in prestito i nomi.

| Livello | Cosa conservo | Risultato |
| --- | --- | --- |
| Bronze | Ogni arrivo valido che posso registrare, ripetizioni comprese | A, C, C |
| Silver | Una riga per iscrizione, con il numero di volte che l’ho vista | A × 1, C × 2 |
| Gold | Il conteggio delle iscrizioni distinte per newsletter | 2 per `weekly` |

La mia tabella Bronze contiene già solo i campi e gli eventi consentiti. Gli scarti hanno una tabella tutta loro. Con questi volumi, per Silver e Gold bastano due viste.

La parte interessante della query è piuttosto breve.

```sql
SELECT event_id,
       COUNT(*) AS observations,
       COUNT(DISTINCT list_id) AS list_count
FROM sgtm_demo.bronze
WHERE event_name = 'newsletter_signup'
  AND schema_version = 'v1'
GROUP BY event_id
```

Per C mi aspetto due osservazioni e una lista. Adesso mandate un’altra C, stavolta per la lista `monthly`.

Se avessi preso semplicemente la prima riga, avrei deciso a quale newsletter si è iscritto il cliente in base all’ordine in cui mi sono arrivati due messaggi in contraddizione. Preferisco segnalare C come caso da verificare e lasciarla per il momento fuori dal conteggio. Mi restano un’iscrizione certa, A, e un conflitto da risolvere.

Per questo terrei la regola di deduplicazione in una vista condivisa. La scrive chi conosce i dati e la rivediamo con chi la userà. Se fra sei mesi due analisti interrogano quella vista, almeno dovrebbero essere d’accordo su quante volte contare C.

E B? Manca ancora. Se qualcuno mi chiede quanti nuovi iscritti ha davvero guadagnato la newsletter, è il momento di aprire il sistema che gestisce la lista.

### Qualcuno lo dice alle piattaforme pubblicitarie?

Per questa prova cambio una cosa sola. Stavolta ho il permesso di mandare C anche a Meta. Se il tag parte a ogni arrivo valido, il server manda due richieste. Una query in BigQuery non può richiamare indietro la seconda.

Per gli acquisti sul web, [GA4 deduplica gli eventi `purchase` dello stesso utente con lo stesso `transaction_id`](https://support.google.com/analytics/answer/12313109?hl=it).

Il ticket della newsletter, però, riguardava Meta. [Meta documenta come deduplica un evento](https://developers.facebook.com/documentation/ads-commerce/conversions-api/deduplicate-pixel-and-server-events) ricevuto sia dal Pixel nel browser sia dalla Conversions API sul server. Entrambe le copie devono raggiungere lo stesso Pixel ID entro 48 ore l’una dall’altra. Il nome dell’evento e l’ID devono coincidere (`event` ed `eventID` nel browser, `event_name` ed `event_id` sul server).

Nel caso di C entrambe le richieste partono dal server. Per questo metodo la guida non dice cosa succede se mando due volte lo stesso `event_name` e lo stesso `event_id` tramite la Conversions API. Non darei per scontato che Meta conti una sola iscrizione.

Per `TRK-142` manderei due volte la stessa conferma dal server a una destinazione di test e controllerei quante iscrizioni conta Meta. Se devo garantire un solo invio, devo intervenire prima che parta la seconda richiesta. La vista Silver può aspettare domattina. Il tag no.

## Chi decide se possiamo pubblicare?

Nel mio ultimo anno in Dyson, prima di un rilascio gli sviluppatori mi chiedevano se lato analytics fosse tutto a posto.

A ripensarci, un po’ della governance che sto cercando di descrivere era già in quella domanda. Cosa succede quando la persona a cui la facevano cambia lavoro?

Per la newsletter vorrei aprire il ticket e trovarci chi ha deciso cosa conta come iscrizione, chi genera l’ID, chi controlla l’evento prima del rilascio e chi riceve l’avviso se domattina cominciamo a scartare tutte le iscrizioni a `daily`. Potrebbe anche essere sempre la stessa persona. E se il mio lavoro finisce con la consegna, vorrei che chi riceverà quell’avviso lo sapesse prima di vederselo arrivare.

## Quanto di tutto questo farei davvero?

Per un sito solo partirei dalle tre prove della seconda parte. Aggiungerei una conferma senza ID e una prova senza il permesso di mandare l’evento pubblicitario. Scriverei i risultati attesi nel ticket e mi assicurerei che il primo avviso arrivi a una persona con nome e cognome.

Se il sito cambia spesso, aggiungerei le prove al processo di rilascio degli sviluppatori. Quando più persone cominciano a fare gli stessi calcoli, condividerei le viste e terrei traccia delle modifiche al contratto.

Per [sgtm-handbook](https://github.com/paolobietolini/sgtm-handbook) ho preparato `examples/newsletter`. La demo locale usa dati sintetici. Per Cloud Run trovate il codice dei template, l’SQL per BigQuery e le istruzioni per provare gli avvisi. Le destinazioni pubblicitarie vanno comunque configurate progetto per progetto.

Con Python e Node.js installati, eseguite `python3 tests/check.py` dalla cartella dell’esempio. Il test aggiunge anche una C per la lista sbagliata. Per vedere che fine ha fatto B guardate la prima riga dell’output, prima della deduplicazione.

In tre articoli siamo riusciti a rendere piuttosto complicata l’iscrizione a una newsletter. Prima di aprire un progetto Google Cloud farei un’ultima prova. Richiede dieci minuti e nessuna infrastruttura.

Scegliete un evento che usate tutti i giorni. Chiedete a chi l’ha implementato e a chi lo usa in un report di scrivere, separatamente, cosa deve succedere perché conti una volta.

Io comincerei da lì.

[Parte 1 · Infrastruttura e gestione dei rilasci](/posts/configurazione-professionale-gtm-server-side-infrastruttura-rilascio/) · [Parte 2 · Test, aggiornamenti e osservabilità](/posts/configurazione-professionale-gtm-server-side-test-aggiornamenti-osservabilita/) · [Tutti gli articoli](/tags/sgtm-handbook/)
