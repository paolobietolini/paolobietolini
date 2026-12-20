---
title: Configurazione professionale di GTM server-side (1/3) – Infrastruttura e gestione dei rilasci
description: Come ricreare un tagging server e risalire a una modifica del container sei mesi dopo averla pubblicata. Con esempi per Docker e Cloud Run.
translation: running-server-side-gtm-in-production-infrastructure-releases
lang: it
date: 2026-12-19
tags: [sgtm-handbook, server-side]
---

In Dyson non si pubblicava di venerdì. A dire il vero, dal Black Friday [all’otto di gennaio](https://www.youtube.com/watch?v=s6gb3ywEmYQ) non si pubblicava proprio.

È lì che ho imparato a lavorare sulla raccolta dati come si lavora sul software. Prima di ogni rilascio un collega rivedeva le modifiche, i rilasci erano graduali e ci scrivevamo tutti gli script in casa, per sapere esattamente cosa stavamo mettendo sul sito. Quest’ultima abitudine me la sono portata in Aldi, dove praticamente non uso estensioni.

Eravamo già su Google Cloud e abbiamo avuto la fortuna di essere tra i primi a usare il server-side tagging, che Google aveva presentato l’anno prima del mio arrivo. Avevamo un’istanza su App Engine e la gestivamo quasi interamente noi.

La cosa curiosa, ripensandoci, è che il nostro modo di lavorare era rimasto pressoché identico. Avevamo spostato parte della raccolta dati su un server e continuavamo a guardare quasi tutto dal browser.

## Fin dove si vede dal browser?

Mettiamo che il marketing mi chieda di mandare a Meta le iscrizioni alla newsletter che già traccio su GA4. Apro il sito, mi iscrivo e nella scheda Network del browser vedo partire una richiesta verso `analytics.example.com`. Il server mi risponde con un bel `200`.

Quante richieste ha mandato a Meta?

Dal browser, a quel punto, potrei stare a guardare fino a domani. La richiesta a Meta la fa un’altra applicazione, che gira su un’altra macchina.

In Dyson usavamo sGTM soprattutto come proxy. Il tagging server faceva più o meno da passacarte. Ma anche per fare il passacarte qualcuno deve tenerlo in piedi, aggiornarlo e accorgersi se smette di consegnare la posta.

È la parte che mi interessa raccontare in questa serie. Come si installa un tagging server è [ben documentato](https://developers.google.com/tag-platform/learn/sst-fundamentals/2-what-is-sst). Come ci si convive per i cinque anni successivi un po’ meno.

## Sei domande che mi farei oggi

1. **Infrastruttura.** Se domani dovessi ricreare il servizio da zero, cosa mi servirebbe oltre al repository?
2. **Rilasci.** Prima di pubblicare, qualcuno rivede le modifiche? Fra sei mesi saprò ancora perché le abbiamo fatte?
3. **Test.** Cosa verifico prima e dopo la pubblicazione? Quali controlli posso ripetere in automatico?
4. **Osservabilità.** Se le iscrizioni smettono di arrivare a Meta, me ne accorgo prima che mi chiami il marketing?
5. **Aggiornamenti.** Quale versione del tagging server sto usando? Quando l’ho aggiornata l’ultima volta?
6. **Contratto sul dato.** Quali dati posso inviare, in che formato e con quale consenso? Come evito di contare due volte la stessa iscrizione?

Qui mi occupo delle prime due. Nella seconda parte riprendo le tre successive e nella terza arrivo al contratto sul dato, a chi può fare cosa e a quanto di tutto questo abbia senso implementare in team di dimensioni diverse.

Gli esempi sono nel repository [sgtm-handbook](https://github.com/paolobietolini/sgtm-handbook). Li ho pensati come materiale per un handbook che raccoglierà i tre articoli.

## Cosa metto in un workspace?

Parto dalla seconda domanda, perché per mettere un po’ d’ordine nei rilasci mi basta quello che ho già in GTM.

In Dyson usavamo GTM 360. Chi prendeva in carico un ticket apriva un workspace e gli dava il numero del ticket. Per la nostra newsletter diciamo che è `TRK-142`.

Fin qui tutto molto semplice. Poi apro il container, mi accorgo che nel trigger che uso per il form c’è una condizione che potrei scrivere meglio e, già che ci sono, la sistemo. Lo stesso trigger lo usano altri quattro tag.

Ora come faccio a pubblicare solo la newsletter?

È per questo che cerco di tenere nello stesso workspace le modifiche che voglio pubblicare insieme e che, all’occorrenza, vorrei poter togliere insieme. Anche se lavoro da solo. Su [GTM standard](https://support.google.com/tagmanager/answer/7059647) ho a disposizione il workspace di default e altri due. Se sono entrambi occupati, quella piccola pulizia può tranquillamente aspettare.

Prima ancora di creare il tag mi scrivo come farò a sapere se funziona. Per `TRK-142` mi bastano tre righe.

| Cosa faccio | Cosa mi aspetto |
| --- | --- |
| Invio il form e il sito conferma l’iscrizione | Un solo invio a Meta. GA4 continua a ricevere l’evento come prima. |
| Invio il form con un indirizzo non valido | Nessun evento di iscrizione. |
| Ricarico la pagina di conferma | Nessun nuovo invio. |

Queste tre righe mi servono già durante la review. Se nel workspace trovo un trigger sul clic del pulsante *Iscriviti*, posso fermarmi lì. Anche nel secondo caso ho cliccato sul pulsante.

A volte la cosa più utile da rivedere è una decisione che dal codice si capisce a fatica. Per le conversioni avanzate di Google Ads mi era capitato di dover raccogliere un numero di telefono da un form che non chiedeva il prefisso internazionale. Avevo creato una lookup table per ricavarlo dalle prime cifre del numero e avevo incluso solo i paesi da cui arrivavano i clienti di quell’e-commerce.

Guardando la tabella, come fa un collega a sapere se ho lasciato fuori un paese di proposito o me lo sono semplicemente dimenticato? In quel caso avevo documentato la scelta, l’avevo coperta nei test e ne avevo parlato con il cliente.

## Chi si occupa del tagging server?

Torniamo alla prima domanda. Se domani devo ricreare il servizio, per prima cosa devo capire quanto ne gestisco io.

Con un provider come Stape o TAGGRS chiederei chi aggiorna l’immagine, quali log posso consultare e cosa devo riconfigurare se cambio fornitore. Su Cloud Run scelgo io quale immagine distribuire e quante istanze tenere attive. Se uso [Docker su un mio server](/posts/tag-manager-server-side-on-premise-docker/), mi occupo anche della macchina su cui gira Docker.

In tutti e tre i casi il provider difficilmente si accorgerà che il mio trigger conta come iscritto anche chi ha sbagliato a scrivere l’indirizzo email. Quella parte continua a toccare a me.

<img src="/images/blog/2026/sgtm-professionale-diagramma-it.png" alt="Il tagging server riceve gli eventi del sito e li distribuisce alle destinazioni. Sotto il flusso degli eventi sono indicati repository, test, monitoraggio e archivio dati.">

Negli esempi del repository uso l’immagine Docker di Google per avviare due servizi. Il *tagging server* riceve il traffico del sito. Il *preview server* mi permette di vedere cosa succede nel container mentre ci lavoro. Usano la stessa versione dell’immagine e la stessa stringa di configurazione del container, `CONTAINER_CONFIG`.

Il tagging server deve sapere a quale indirizzo raggiungere il preview server. Mi servono poi un dominio per la raccolta, HTTPS e un controllo periodico su `/healthy` per verificare che il servizio risponda.

### Quanto mi costa su Cloud Run?

Nella [guida di Google](https://developers.google.com/tag-platform/tag-manager/server-side/cloud-run-setup-guide?provisioning=manual) la configurazione di partenza per il tagging server va da 2 a 10 istanze, ciascuna con 1 vCPU e 512 MiB di memoria. Google stima che regga fra 35 e 350 richieste al secondo, a seconda di quanti tag eseguo e di cosa fanno.

Con la CPU sempre allocata, la [stima](https://developers.google.com/tag-platform/tag-manager/server-side/cloud-run-setup-guide?provisioning=manual#cloud_run_cost) è di circa 45 dollari al mese per istanza. Siamo già a 90 dollari per le due istanze minime, prima di aggiungere il load balancer e il resto. Per reggere più traffico Google consiglia di aumentare il numero di istanze e di lasciare una sola vCPU per istanza.

C’è un’impostazione che guarderei ancora prima del prezzo. Se lascio fare tutto a Tag Manager, il servizio viene creato in [`us-central1`](https://developers.google.com/tag-platform/learn/sst-fundamentals/7-planning-infrastructure), negli Stati Uniti. Se quasi tutto il traffico del sito viene dall’Europa, vale la pena scegliere la regione prima di cominciare. Cambiarla dopo significa creare un altro servizio.

## L’infrastruttura come codice

Proviamo a rifare questa configurazione fra sei mesi. Quante delle impostazioni che ho appena elencato mi ricorderò di cambiare rispetto ai valori di default?

Nel repository ho preparato [tre modi per ricreare il servizio](https://github.com/paolobietolini/sgtm-handbook#side-by-side). Per capire cosa succede su Cloud Run partirei dallo script `gcloud`, dove ogni passaggio è un comando. Per un’infrastruttura che devo mantenere userei [Terraform](https://github.com/paolobietolini/sgtm-handbook/tree/main/deploy/terraform-cloudrun). Per un server mio c’è Docker Compose.

[Square](https://developer.squareup.com/blog/deploying-server-side-google-tag-manager-on-cloud-run/) fa una cosa interessante con Terraform. Usa un’unica configurazione per sviluppo, staging e produzione e scrive nel codice le differenze fra i tre ambienti. Se voglio capire perché in produzione ho più memoria, so dove cercare e posso risalire alla modifica in Git.

Nei miei esempi ho raccolto in una [specifica comune](https://github.com/paolobietolini/sgtm-handbook/blob/main/SPEC.md) i requisiti e il link alla documentazione da cui viene ciascuno. Un paio di dettagli sono facili da perdere.

- **La versione dell’immagine.** Con `stable` potrei rifare il deploy domani e ritrovarmi una versione diversa da quella che ho provato oggi. Negli esempi ho scritto la versione per esteso. Ho fatto lo stesso con il provider Terraform e ho incluso il lock file.
- **La preview.** Il preview server ha un indirizzo proprio e al massimo un’istanza. Se ne partono due la preview si rompe. Se davanti c’è un load balancer o una CDN, [il timeout deve superare i 20 secondi](https://developers.google.com/tag-platform/tag-manager/server-side/manual-setup-guide).

Una cosa che **non** troverete in Git è il valore di `CONTAINER_CONFIG`. Contiene un token e va tenuto fuori dal repository. Negli esempi Cloud Run chi può leggere la configurazione del servizio può leggere anche la variabile. Con Terraform finisce inoltre nello state. Nella [specifica](https://github.com/paolobietolini/sgtm-handbook/blob/main/SPEC.md#container_config) spiego come userei Secret Manager. Quella parte devo ancora provarla.

Ho fatto girare i tre esempi, nessuno con traffico reale. Nel [README](https://github.com/paolobietolini/sgtm-handbook#tested-on) ho scritto esattamente cosa ho verificato per ciascuno. Per esempio, con Terraform ho verificato che entrambi i servizi rispondessero su HTTPS, ma non ho provato la modalità Preview. La differenza fra le due verifiche ci tornerà utile nella seconda parte.

## Cosa ci guadagno a mettere anche il container in Git?

GTM ha già una storia delle versioni. Per `TRK-142` potrei benissimo aprire il riepilogo delle modifiche nel workspace, rivederle con un collega, fare i test e pubblicare con una descrizione del genere.

> **TRK-142 – Iscrizione alla newsletter su Meta**
>
> Il tag parte alla conferma dell’iscrizione. Ho verificato anche l’invio con indirizzo non valido e il ricaricamento della pagina di conferma. Nessuna modifica al tag GA4.

Se lavoro da solo, mi fermerei tranquillamente qui. Rileggerei le modifiche a mente fredda, tenendo davanti i tre casi di test. Se invece voglio che lo sviluppatore che ha scritto il form possa rivedere il mio trigger nello stesso posto in cui io rivedo il suo codice, Git comincia a farmi comodo.

Il workspace somiglia a un branch, con un limite. GTM ha un’unica sequenza di versioni per container. Se nel frattempo qualcuno pubblica, devo [aggiornare il workspace e risolvere eventuali conflitti](https://support.google.com/tagmanager/answer/7059647) prima di concludere la review.

Si può [esportare il container in JSON](https://support.google.com/tagmanager/answer/6106997), ma leggere le differenze fra due export è piuttosto scomodo. Ho scritto [gtm-export](https://github.com/paolobietolini/sgtm-handbook/tree/main/tools/gtm-export) per avere un file per tag, trigger e variabile ed eliminare i campi che cambiano a ogni salvataggio.

Per la newsletter, confrontando il workspace con la versione di partenza, mi aspetto di trovare nella pull request un tag e un trigger nuovi. Se vedo anche una modifica al vecchio trigger del form, so già cosa chiedere a chi ha aperto la pull request. Probabilmente sono io.

Finita la review, controllo che il workspace sia ancora quello che abbiamo rivisto, pubblico in GTM e faccio il merge. Terraform qui non c’entra niente. L’infrastruttura è rimasta esattamente com’era.

Se devo distribuire la stessa modifica su decine di container, posso automatizzare anche la creazione e la pubblicazione della versione con le [API di Tag Manager](https://developers.google.com/tag-platform/tag-manager/api/reference/rest). In Dyson avevamo risolto buona parte del problema con le zone di GTM 360. Modificando un solo container riuscivamo a pubblicare su tutti i paesi.

## Sei mesi dopo

Il marketing mi scrive che da ieri su Meta le iscrizioni sono raddoppiate. Cerco `TRK-142`, recupero i casi di test e provo a ricaricare la pagina di conferma. Parte di nuovo l’evento.

La tentazione è ripubblicare la versione precedente a `TRK-142`. Così facendo mi giocherei anche sei mesi di modifiche che con la newsletter non hanno niente a che vedere. Preferisco aprire un workspace sulla versione attuale e correggere solo quello che ho appena riprodotto.

Se volete fare una prova, aprite l’ultima versione che avete pubblicato. Riuscite a capire perché avete fatto quella modifica e come fareste oggi a verificare che funzioni ancora?

Mi resta una domanda. Fra il primo evento doppio e la telefonata del marketing, quante altre iscrizioni abbiamo contato due volte? Nella seconda parte provo ad accorgermene un po’ prima.

Il codice è in [sgtm-handbook](https://github.com/paolobietolini/sgtm-handbook). Gli articoli della serie sono sotto il tag [#sgtm-handbook](/tags/sgtm-handbook/).
