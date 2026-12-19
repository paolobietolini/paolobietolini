---
title: Configurazione professionale di GTM server side (1/3): infrastruttura e rilascio
description: Il tagging server è un'applicazione: come renderlo riproducibile e revisionabile, ovunque giri. Prima parte di una serie, con repository di esempio.
translation: running-server-side-gtm-in-production-infrastructure-releases
lang: it
date: 2026-12-19
tags: [sgtm-handbook, server-side]
---
La prima esperienza di raccolta dati professionale che abbia mai avuto è stata in Dyson. Appena entrato nel team ho capito subito che lì si lavorava in modo diverso da quello a cui ero abituato: c’erano molte best practice prese in prestito dalla cultura del software engineering. Revisioni dei colleghi prima dei rilasci, nessuna dipendenza esterna, ogni script scritto internamente per avere il controllo totale su cosa pubblicavamo (una pratica che mi sono portato in Aldi: non uso praticamente estensioni di alcun tipo). E poi rilasci graduali, niente rilasci di venerdì e un freeze dal Black Friday [all’otto di gennaio](https://www.youtube.com/watch?v=s6gb3ywEmYQ).

Essendo già su Google Cloud, avemmo la fortuna di essere tra i primi a usare il server side tagging, presentato l’anno prima del mio arrivo. Avevamo un’istanza su App Engine, gestita quasi interamente dal team.

Il server side ha portato un cambio radicale nel modo di fare tagging, perché sposta la raccolta su un server. Le logiche cambiano: si passa da un approccio frontend a uno backend, e quello che conta sono le richieste e le risposte HTTP, non l’interazione con il browser.

Eppure, per quanto l’approccio fosse completamente diverso, il nostro processo rimase identico. Continuavamo a usare sGTM come un’estensione del client side. Avevamo un’observability rudimentale e soprattutto lato browser: di fatto sGTM era un proxy, e la vera potenza del server side non veniva sfruttata.

## Proxy o applicazione?

Che cosa intendo per proxy? Il server container è un’applicazione JavaScript su Node.js, dentro un’immagine Docker, che raccoglie e smista i dati che riceve, per esempio dal browser ([Google](https://developers.google.com/tag-platform/learn/sst-fundamentals/2-what-is-sst)). Può essere trasparente, cioè fare solo da passacarte, oppure essere un punto dell’infrastruttura che lavora sui dati prima che arrivino a destinazione. È un ponte tra il browser e i server che ricevono i dati.

E se è un’applicazione, qualcuno la deve far funzionare e mantenere. Non si tratta solo di creare i tag corretti, ma di fare in modo che l’applicazione si integri *correttamente* con il resto dello stack. Quasi tutte le guide su sGTM si fermano al setup; poche spiegano come si vive con un tagging server per anni.

Ho scritto “correttamente”: ovvero? Corretto significa coerente con quello che serve al business, funzionante e mantenuto. sGTM è un pezzo di ingegneria dentro un’infrastruttura più grande, non solo uno strumento per aggirare gli ad blocker. Anche perché gli ad blocker lo conoscono già: la lista [EasyPrivacy](https://github.com/easylist/easylist/blob/master/easyprivacy/easyprivacy_general.txt) ha una sezione dedicata al server side GTM e blocca qualsiasi indirizzo del tipo `sgtm.example.com`. In questa serie di tre articoli, che diventeranno i capitoli di un handbook, voglio mostrare come usarlo in modo professionale. Gli esempi sono nel repository [sgtm-handbook](https://github.com/paolobietolini/sgtm-handbook). Tutti gli articoli della serie sono sotto il tag [#sgtm-handbook](/tags/sgtm-handbook/).

## Cosa intendo per professionale

Per me un setup è professionale se risponde sì a sei domande:

1. **Riproducibile:** posso ricreare tutto da zero partendo da un repository?
2. **Revisionabile:** ogni modifica passa da una review e lascia traccia?
3. **Testato:** ci sono test prima e dopo la pubblicazione, oltre alla preview cliccata a mano?
4. **Osservabile:** me ne accorgo io quando si rompe, prima che me lo dica qualcun altro?
5. **Mantenuto:** so quale versione del server gira e quando l’ho aggiornata?
6. **Contrattuale:** i dati in uscita rispettano lo schema, il consenso e la deduplicazione?

Questo articolo parla delle prime due. Test, osservabilità e aggiornamenti sono la parte 2; contratto sul dato e governance la parte 3.

Una premessa: non serve tutto a tutti. Un piccolo e-commerce non ha bisogno di quello che serve a una multinazionale. Nella parte 3 proverò a dividere tutto in livelli di maturità.

### Riproducibile

Riproducibile significa poter ricreare l’infrastruttura da zero partendo da un repository. Se un servizio si rompe, o ne serve un altro uguale, rilancio lo stesso codice invece di ricordarmi quali pulsanti ho premuto. Più avanti mostro come, in “L’infrastruttura come codice”.

### Revisionabile

Revisionabile significa prima di tutto ragionare in termini di repo e branching come nel software. In Dyson usavamo GTM 360 e chi faceva una modifica creava il proprio branch. In GTM si chiamano workspace, e ognuno apriva il suo con il numero del proprio ticket. Andrebbe fatto sempre, anche da chi opera in solitaria o ha necessità di tagging ridotte rispetto a una multinazionale.

L’ideale sarebbe versionare in Git il JSON del container. È più difficile; ne parlo più avanti. La parte semplice è usare bene i workspace e scrivere un commento chiaro a ogni pubblicazione. Su GTM standard i workspace sono al massimo tre, quindi il lavoro va diviso: né un workspace dove faccio tutto, né tutto sul default. Ogni workspace dovrebbe permettere di tornare indietro su una modifica, se scopriamo che non funziona.

Anche un team piccolo, che non usa Git, dovrebbe almeno usare i workspace e scrivere bene il messaggio di pubblicazione, perché è lì che ci si perde. Professionale significa anche questo: fra sei mesi scopriamo che qualcosa si è rotto e dobbiamo capire quando è stato cambiato. Richiede tempo, ma oggi LLM, MCP e API possono velocizzare parecchio il lavoro.

Ogni modifica, che stia in un workspace o in un branch Git, prima di arrivare in produzione passa da una review. Può farla un collega, un LLM o anche io stesso, ma prima del rilascio devo scrivere i casi di test, anche su un documento a parte: cosa voglio ottenere, quali casi limite affronto, quali scelte ho fatto.

Un esempio. Per le conversioni avanzate di Google Ads dovevo raccogliere il numero di telefono, ma il form non prevedeva il prefisso internazionale. Ho creato una lookup table che dal prefisso del numero ricavava quello internazionale, e ho scelto di non includere tutti i paesi del mondo: solo quelli da cui arrivavano i clienti di quell’e-commerce. Era una scelta di design, l’ho coperta nel QA e l’ho comunicata al cliente. La review serve anche a questo: verificare che le scelte di design siano coerenti con quello che ci aspettiamo.

Revisionabile significa anche lavorare in blocchi logici. Se devo tracciare un form e scopro che servono tante sottocategorie, divido il lavoro in più parti e le pubblico una alla volta, perché ognuna potrebbe rompere qualcosa. Apro un branch ogni volta che una modifica può rompere qualcos’altro, così fra sei mesi so dove guardare. La parola giusta è *atomico*, come una transazione in un database: un cambiamento chiuso in se stesso e riproducibile.

## Dove gira non conta

Server side non significa Stape o un altro vendor, e nemmeno Cloud Run. Quelli sono modi di ospitare l’applicazione, che resta sempre la stessa. Ovunque giri, i pezzi sono gli stessi:&#32;

- l’immagine Docker di Google
- due servizi (uno che riceve il traffico e uno per la preview)
- la stringa di configurazione del container
- l’indirizzo del preview server
- TLS su un dominio proprio&#32;
- un health check

Chi sceglie un servizio hostato cambia chi gestisce questi pezzi, non i pezzi stessi.

Ogni scelta ha pro e contro. Un provider come Stape o Taggrs semplifica la manutenzione perché è gestito. Su Cloud Run la gestisco io; con Docker sul mio server ancora di più, perché sono più vicino al metallo. Ho raccontato quest’ultimo caso in un [articolo dedicato](/posts/on-premise-sgtm-docker-implementation/).

Dipende da quanto controllo voglio e dal business. Una banca potrebbe volere tutto on-premise, un e-commerce può permettersi un servizio gestito. I servizi gestiti offrono dashboard e impostazioni pronte, che possono essere su misura per noi oppure no: va deciso quando si sceglie. Quattro cose però restano nostre in ogni caso: il container, i test, il contratto sul dato e la governance. L’infrastruttura si può delegare, la responsabilità no.

Il server side quindi non è solo un modo per far arrivare i dati alle piattaforme di marketing. È un pezzo di software di cui va deciso il ruolo.

<img src="/images/blog/2026/sgtm-professionale-diagramma-it.png" alt="Diagramma: il tagging server tra sito e vendor, con client, contratto e tag; sotto, repository e CI, osservabilità e warehouse">

Qualche numero aiuta a fissare le idee. Su Cloud Run Google indica due istanze minime e dieci massime, ciascuna con 1 vCPU e 512 MiB, per un carico tra 35 e 350 richieste al secondo a seconda dei tag ([guida](https://developers.google.com/tag-platform/tag-manager/server-side/cloud-run-setup-guide?provisioning=manual)). Google stima circa 45 dollari al mese per istanza con CPU sempre allocata ([costi](https://developers.google.com/tag-platform/tag-manager/server-side/cloud-run-setup-guide?provisioning=manual#cloud_run_cost)): con due istanze sono circa 90, load balancer escluso. Il limite di una vCPU per istanza vale ovunque: per reggere più traffico si aggiungono istanze, non CPU.

C’è anche una trappola concreta: il provisioning automatico da Tag Manager crea tutto nella regione `us-central1`, negli Stati Uniti ([corso Google](https://developers.google.com/tag-platform/learn/sst-fundamentals/7-planning-infrastructure)). Per un sito europeo significa latenza in più e dati elaborati oltreoceano, quindi è il primo default da non accettare.

## L’infrastruttura come codice

Se il tagging server è un’applicazione, la sua infrastruttura dovrebbe stare in un repository come quella di qualsiasi altro servizio. Square, per esempio, gestisce sviluppo, staging e produzione con un’unica configurazione Terraform: meno errori umani e una storia delle modifiche in git ([Square](https://developer.squareup.com/blog/deploying-server-side-google-tag-manager-on-cloud-run/)).

Nel repository della serie ci sono tre esempi che fanno esattamente le stesse cose: Docker Compose per un server proprio, Terraform e uno script gcloud per Cloud Run. Tutti e tre seguono una [specifica](https://github.com/paolobietolini/sgtm-handbook/blob/main/SPEC.md) comune, in cui ogni requisito rimanda alla documentazione di Google da cui viene. Li ho provati davvero, e il README dice cosa è stato testato e cosa no.

Alcune scelte valgono per qualsiasi implementazione:

- **Versione fissata.** Le guide di Google usano il tag `stable`, che cambia versione senza chiedertelo. Negli esempi la versione è scritta in chiaro: un aggiornamento diventa una modifica che fai, rivedi e puoi annullare. Come tenerla aggiornata è un tema della parte 2.
- **Regione scelta, mai di default.** Vale il discorso di `us-central1`.
- **Preview separata.** Il preview server ha un proprio indirizzo e non va mai oltre una istanza, altrimenti la preview si rompe. Con un load balancer o una CDN davanti, il timeout deve superare i 20 secondi.
- **Ambienti.** Nel server container non trovi la voce Ambienti del container web: ci sono la produzione e la preview, e la stringa di configurazione è sempre la stessa.

Un dettaglio che mi ha colpito: su alcuni punti la documentazione generale di Google Cloud consiglia cose diverse dalla guida di sGTM, per esempio su chi può raggiungere il servizio quando c’è un load balancer davanti. Nella specifica c’è [una tabella](https://github.com/paolobietolini/sgtm-handbook/blob/main/SPEC.md#where-googles-docs-disagree) che li mette a confronto. È il tipo di cosa che scopri solo quando tratti sGTM come un servizio e non come un plugin.

Un’avvertenza onesta: negli esempi su Cloud Run la stringa di configurazione è una variabile d’ambiente in chiaro, e con Terraform finisce anche nello state. Per i valori sensibili Google consiglia Secret Manager; nella [specifica](https://github.com/paolobietolini/sgtm-handbook/blob/main/SPEC.md#container_config) spiego come usarlo, ma non l’ho ancora provato.

Anche lo strumento con cui scrivi l’infrastruttura fa parte della catena da governare: a dicembre 2026 HashiCorp ha sospeso per qualche giorno il servizio cloud di Terraform dopo aver trovato un accesso non autorizzato al servizio stesso, quattro giorni dopo un attacco ai suoi sistemi di CI ([bollettino](https://discuss.hashicorp.com/t/78844)). Anche qui conviene fissare le versioni: l’[esempio Terraform](https://github.com/paolobietolini/sgtm-handbook/tree/main/deploy/terraform-cloudrun) lo fa per il provider e tiene il lock file nel repository. Ne parlo nella parte 3.

## Il container come codice

L’infrastruttura è la parte facile. Il container, cioè tag, trigger, variabili e client, è dove si fa davvero il lavoro, ed è lì che servono review e storia.

L’analogia con il software regge abbastanza bene: il workspace è un branch, la versione è una release, la pubblicazione è il deploy. Con un limite: in GTM c’è un solo flusso di versioni per container, quindi niente rami di release paralleli come in Git. Un workspace può comunque prendere le modifiche già pubblicate e, se ci sono conflitti, Tag Manager li mostra e chiede di risolverli ([Google](https://support.google.com/tagmanager/answer/7059647)).

Google stessa indica export e import del container a chi lavora con diff e Git. Nella pratica, però, è difficile. Il JSON esportato è rumoroso, e fare export e import a ogni modifica diventa pesante. L’API aiuta, perché permette di leggere solo le parti rilevanti invece del container intero. Nel repository c’è uno strumento, [gtm-export](https://github.com/paolobietolini/sgtm-handbook/tree/main/tools/gtm-export), che salva un file per ogni tag, trigger e variabile e toglie i campi che cambiano a ogni salvataggio, così il diff mostra solo le modifiche vere.

La pipeline completa, con export, pull request, review, creazione della versione e pubblicazione via API ([riferimento](https://developers.google.com/tag-platform/tag-manager/api/reference/rest)), ha senso soprattutto in un’infrastruttura grande o in un’agenzia che deve distribuire molti container. In Dyson, con GTM 360, il problema era quasi risolto dalle zone: modificando un solo container facevamo il deploy su tutti i paesi.

Il vantaggio di un repository resta concreto. Si può lavorare in locale e pubblicare su un repo condiviso che guardano anche gli sviluppatori, così Tag Manager smette di essere una scatola nera. E ci possono lavorare anche LLM e agenti, che usano la stessa API: per esempio il mio [GTM MCP Server](https://github.com/paolobietolini/gtm-mcp-server), ora archiviato, o quello mantenuto da [Stape](https://stape.io/solutions/gtm-mcp-server). Con un account proprio e il solo permesso Modifica, un agente apre una proposta da rivedere, ma non può creare versioni né pubblicare ([Google](https://support.google.com/tagmanager/answer/6107011)).

## Un esempio, dall’inizio alla fine

Mettiamo insieme i pezzi con una modifica qualsiasi: il marketing chiede di mandare a Meta l’iscrizione alla newsletter, oltre che a GA4.

1. **Il ticket.** La richiesta diventa un ticket, per esempio TRK-142, con cosa serve e perché.
2. **Il workspace.** Apro un workspace che si chiama TRK-142. Dentro c’è solo questa modifica, nient’altro.
3. **I casi di test, prima di toccare qualcosa.** Cosa deve succedere: l’evento parte solo dopo un’iscrizione andata a buon fine, e una volta sola. Scrivo anche le scelte che faccio e i casi limite che lascio fuori.
4. **La traccia.** Fatta la modifica, esporto il workspace TRK-142 con gtm-export e apro una pull request: il diff mostra un tag e un trigger nuovi, nient’altro. L’infrastruttura non è cambiata, quindi Terraform resta com’è.
5. **La review.** Un collega, un LLM o io stesso a mente fredda: la modifica fa quello che dice il ticket, e niente di più?
6. **La pubblicazione.** Nome della versione e descrizione dicono cosa cambia e rimandano a TRK-142. Poi faccio il merge della pull request.

Fra sei mesi qualcuno nota che le iscrizioni su Meta sono raddoppiate. Cerco TRK-142, trovo la versione, il diff e i casi di test, e scopro in pochi minuti se il problema è nella modifica o altrove. Se serve, tolgo solo quella modifica in un nuovo workspace. Ripubblicare una versione di sei mesi fa annullerebbe anche tutto quello che è venuto dopo. Niente di tutto questo richiede strumenti speciali: solo l’abitudine di lavorare così. Test, osservabilità e contratto sul dato restano fuori di proposito: nell’ultimo articolo metto tutto insieme in un’implementazione completa, su una delle infrastrutture del repository.

## Dove siamo

A questo punto abbiamo un servizio che si ricrea da un repository e un container che cambia solo dopo una review. Ora che è codice si può testare, aggiornare e osservare: è la parte 2.

Il codice di questo articolo è in [sgtm-handbook](https://github.com/paolobietolini/sgtm-handbook), le altre parti arriveranno sotto il tag [#sgtm-handbook](/tags/sgtm-handbook/).&#32;
