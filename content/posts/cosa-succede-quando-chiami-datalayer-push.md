---
title: Cosa succede quando chiami dataLayer.push()
date: 2026-12-16
lang: it
translation: what-happens-when-you-call-datalayer-push
description: Quasi tutti descrivono il data layer come un oggetto JavaScript che contiene dati. È vero, ma non spiega come funziona. Ho costruito il mio, relayer, per capire perché un data layer ha bisogno di un event listener, in cosa lo stato è diverso dall'array e che fine fanno i dati inviati prima che la libreria sia caricata. Le risposte sono tre idee semplici (un array che fa da buffer, un push sostituito, listener che ricordano il passato).
tags: [data-layer, javascript, tag-management]
---
Reinventare la ruota, soprattutto in un momento storico come questo, in cui l'AI astrae le conoscenze che davamo per scontate, è un esercizio interessante.

Tra le cose che davo per scontate c'era, appunto, il data layer. Che io sappia, negli ultimi dodici anni un solo [articolo](https://www.simoahava.com/analytics/data-layer/) è riuscito a spiegare a fondo come funziona. Gli altri lo descrivono genericamente come un oggetto JavaScript che serve a contenere dati.

Corretto, ci mancherebbe. Ma, appunto, come funziona? Come fa a far scattare i tag? Perché il data layer di Adobe ha un event listener, e in cosa si differenzia lo stato del data layer dall'array stesso?

Sono domande che mi sono fatto per anni, e [Dio](https://en.wikipedia.org/wiki/Ronnie_James_Dio) solo sa quante volte ho riletto la pagina di Adobe sugli [event listener](https://experienceleague.adobe.com/en/docs/experience-platform/collection/acdl/acdl-methods/addeventlistener) per capire come funzionasse internamente. Ho letto anche il [codice sorgente](https://chromium.googlesource.com/chromium/src/+/07b6b88e38cb2e2b8dfaccf25b27fefd66766349/third_party/blink/renderer/core/dom/events/event_target.cc) di Chromium che gestisce gli eventi, ma niente: non riuscivo a capire perché mai un data layer avesse bisogno di un event listener.

Così, navigando nel mio mare di ignoranza, ho deciso di costruire il mio data layer personale, [relayer](https://github.com/paolobietolini/relayer), con la certezza che avrei capito strada facendo.

Ho iniziato scrivendo la logica interna della coda degli eventi, ma mi sono subito reso conto che mi stavo perdendo dei pezzi: stavo cercando di risolvere un problema che non avevo ancora capito fino in fondo. Così sono ripartito da zero, e dal punto di ingresso: un semplicissimo array.

## Tutto comincia da un array

```javascript
window.relayer = window.relayer || [];
```

Una volta creato l'array, il primo problema è stato che il mio array non faceva niente. Come fanno Adobe e Google a far succedere qualcosa quando si chiama `push`?

Certo, hanno riscritto `push`. Ma qui nasce un altro problema: se è il `push` personalizzato a fare il lavoro, cosa succede a tutto ciò che è stato inserito **prima** che `push` venisse sostituito? In altre parole, come gestisco i dati arrivati in un contenitore che cambia comportamento in un momento imprecisato?

La risposta è più semplice di quanto pensassi: il buffer è l'array stesso. Finché la libreria non è caricata, `window.relayer` è un array qualsiasi, con il `push` di sempre, e i dati si accumulano lì. Quando la libreria arriva, fa tre cose:

```ts
const pending = relayer.splice(0);  // toglie dall'array tutto quello che c'era
this.#initialize(this.#queue);      // sostituisce push e aggiunge getState, on e off
this.#queue.push(...pending);       // rimette tutto dentro, passando dal nuovo push
```

Gli elementi arrivati prima vengono processati come quelli che arrivano dopo, nello stesso ordine.

Potremmo chiederci: perché non fare push solo **dopo** il caricamento della libreria? Perché aggiungeremmo complessità al sito. Vogliamo che il data layer sia trasparente e non cambi la logica di ciò che esiste già.

Pensiamo a un ecommerce che fa il push dei prodotti appena la pagina si carica. In quel momento la libreria magari non è ancora attiva, e non vogliamo chiedere agli sviluppatori di ritardare il caricamento dei prodotti. Potremmo fare il contrario e caricare la libreria il prima possibile, ma il web è asincrono e non sempre controlliamo le tempistiche. Da sviluppatori e ingegneri oculati, facciamo in modo che il data layer raccolga i dati da solo, in qualunque ordine arrivino.

Facendo un parallelo, lo snippet di Google Tag Manager fa esattamente questo:

```html
<!-- Google Tag Manager -->
<script>(function(p,a,o,l,O){p[l]=p[l]||[];p[l].push({'gtm.start':
new Date().getTime(),event:'gtm.js'});var f=a.getElementsByTagName(o)[0],
j=a.createElement(o),dl=l!='dataLayer'?'&l='+l:'';j.async=true;j.src=
'https://www.googletagmanager.com/gtm.js?id='+O+dl;f.parentNode.insertBefore(j,f);
})(window,document,'script','dataLayer','GTM-XXXX');</script>
<!-- End Google Tag Manager -->
```

Prima ancora di scaricare `gtm.js`, lo snippet crea l'array (`p[l]=p[l]||[]`) e ci mette dentro il primo evento, `gtm.js`. Quando il container arriva, quell'evento è lì ad aspettarlo. C'è anche un altro dettaglio: se l'array non si chiama `dataLayer`, il nome viene passato nell'URL dello script (`&l=`), perché la libreria non può indovinarlo. relayer fa lo stesso con l'attributo `data-layer` sul tag script.

Il data layer quindi smette di essere una semplice lista di dati e diventa un event log, in cui ogni elemento viene processato in ordine.

## Dati, eventi e funzioni

Il nuovo `push` non mette subito gli elementi nell'array: prima li classifica, con una funzione che si chiama `createItem`. Ogni elemento può essere solo una di tre cose.

| Elemento | Tipo | Cosa succede |
| --- | --- | --- |
| Un oggetto senza `event` | dati | viene unito allo stato |
| Un oggetto con `event` stringa | evento | viene unito allo stato, poi passa a chi ascolta quell’evento |
| Una funzione | comando | viene eseguita una volta e non resta nell'array |

Tutto il resto viene scartato con un `console.warn`.

```js
relayer.push({ page: { name: 'home' } });                // dati
relayer.push({ event: 'add_to_cart', item: { id: 7 } }); // evento
relayer.push((dl) => console.log(dl.getState('page')));  // funzione
```

I dati descrivono com'è la pagina. Gli eventi descrivono qualcosa che è successo. E le funzioni?

### A cosa serve una funzione in un data layer

Era la parte che capivo meno. Una funzione non è un dato: è un comando, e risolve lo stesso problema di prima visto dall'altra parte.

Se il mio codice gira prima che la libreria sia caricata, `relayer.on` e `relayer.getState` non esistono ancora: `relayer` è ancora un array qualsiasi. Però posso metterci dentro una funzione. Aspetterà in coda come tutto il resto, e quando la libreria la raggiunge la esegue passandole il data layer, con tutti i suoi metodi:

```javascript
window.relayer = window.relayer || [];
relayer.push((dl) => {
  dl.on('add_to_cart', (event) => { /* ... */ });
});
```

È lo stesso schema che Adobe documenta per registrare gli event listener: `adobeDataLayer.push(function(dl) { dl.addEventListener(...) })`.

C'è anche un effetto più sottile: la funzione viene eseguita nel punto della coda in cui è stata inserita. Se legge lo stato, vede solo quello costruito dagli elementi che la precedono.

## Dalle funzioni agli event listener

Ed eccoci alla domanda da cui ero partito: perché un data layer ha bisogno di un event listener?

Perché chi consuma i dati (un tag manager, uno script di analytics, un test A/B) deve sapere **quando** succede qualcosa, senza controllare l'array ogni cento millisecondi. Un listener è una funzione registrata per un nome di evento, che viene chiamata ogni volta che quell'evento arriva:

```js
const off = relayer.on('cta_click', (event) => {
  console.log(event); // { event: 'cta_click', eventInfo: { id: 'hero' } }
});
off(); // smette di ascoltare
```

Chi lavora con un tag manager li conosce già con un altro nome: sono i trigger. Un trigger di evento personalizzato in GTM, o una regola su "Data Pushed" in Adobe Tags, è in pratica un listener su un nome di evento. `relayer.on('*', ...)` equivale a un trigger che scatta su tutti gli eventi.

Ma c'è un pezzo che il codice di Chromium (o la documentazione di Adobe) non poteva spiegarmi, ed è il motivo per cui non capivo. Un listener del DOM riceve solo gli eventi che succedono **dopo** la sua registrazione: se clicchi un bottone prima che lo script abbia aggiunto il listener, quel click è perso. In un data layer non può funzionare così. Il tag manager può caricarsi un minuto dopo la pagina, e deve comunque vedere il `page_view`.

Per questo il listener di un data layer ha memoria. relayer, come il data layer di Adobe, conserva una copia di ogni evento e lascia scegliere cosa ricevere:

| scope | Eventi passati | Eventi futuri |
| --- | --- | --- |
| `'all'` (default) | sì, riprodotti in ordine | sì |
| `'past'` | sì | no |
| `'future'` | no | sì |

```js
relayer.on('page_view', handler, { scope: 'future' });
```

Il replay rende irrilevante l'ordine di caricamento. È questa la differenza tra un event listener del DOM e quello di un data layer, ed era quello che mi mancava.

## L'analytics non deve rompere il sito

Il data layer deve essere agnostico rispetto ai vendor: non deve sapere chi farà push né chi consumerà i dati. E soprattutto non deve mai lanciare errori. Gira su pagine che non controlla, con dati che non controlla, e un'eccezione fermerebbe lo script di chi ha chiamato `push`. Perdere un campo costa molto meno di una pagina rotta.

Per questo `push` non fa mai `throw`. Un elemento non valido viene saltato con un warning, una chiave non valida dentro un elemento valido viene saltata, e il resto dello stesso `push` viene processato normalmente:

```ts
try {
  const item = this.#process(data, queue.length);
  if (!NOT_STORED.has(item.kind)) originalPush.call(queue, data);
} catch (err) {
  console.warn('[relayer] item skipped', err);
}
```

C'è una sola eccezione voluta: `on` lancia un `TypeError` se il callback non è una funzione.

```ts
if (typeof callback !== 'function')
  throw new TypeError('[relayer listener] callback parameter should be a function');
```

La differenza sta in chi ha scritto il codice sbagliato. I dati di `push` arrivano dalla pagina, da codice che il data layer non controlla. Un listener invece lo scrive lo sviluppatore che sta integrando il data layer: passare qualcosa che non è una funzione è un errore di programmazione, e un errore rumoroso è più utile di un listener ignorato in silenzio. Se poi `on` viene chiamato dentro una funzione messa nell'array, l'errore viene intercettato e scritto in console: il sito non si rompe neanche lì.

## Stato ed eventi

Torniamo all'altra domanda: in cosa si differenziano lo stato e l'array?

L'array è il registro: contiene, in ordine, gli oggetti originali che sono stati inseriti. Lo stato è il risultato: tutti quegli oggetti uniti in uno solo, la fotografia della pagina in questo momento. Si legge con `getState`:

```js
relayer.push({ page: { name: 'home', language: 'en' } });
relayer.push({ user: { loggedIn: true } });
relayer.getState();            // { page: { name: 'home', language: 'en' }, user: { loggedIn: true } }
relayer.getState('page.name'); // 'home'
```

Le regole di merge sono poche:

- gli oggetti annidati vengono uniti chiave per chiave, così ogni parte del sito può inserire la sua sezione (`page`, `user`, `cart`);
- gli array e tutti gli altri valori **sostituiscono** il valore precedente, perché unire per indice una lista di prodotti non ha senso;
- `null` **cancella** una chiave, `undefined` la lascia com'è (`undefined` è anche quello che si vede quando una proprietà manca, quindi non può voler dire "cancella");
- la chiave `event` non entra nello stato: lo stato descrive la pagina, un evento descrive qualcosa che è successo, e tenere `event: 'cta_click'` nello stato lo farebbe sembrare una proprietà della pagina.

```js
relayer.push({ page: { name: 'home', language: 'en' } });
relayer.push({ page: { name: null, language: undefined } });
relayer.getState(); // { page: { language: 'en' } }
```

Infine, nessuno condivide memoria con la pagina. Stato, storia degli eventi e argomenti dei listener sono copie. Se modifichi il tuo oggetto dopo il push, o se un listener modifica l'evento che riceve, il data layer non cambia.

## Ordine e tempo

Tutto è sincrono: quando `push` ritorna, lo stato è aggiornato e i listener sono già stati chiamati. Ma cosa succede se un listener, mentre gestisce un evento, fa a sua volta un `push`?

La soluzione più ovvia è processarlo subito. Il risultato però è un annidamento: l'evento `b` scatterebbe a metà della gestione di `a`, prima che gli altri listener di `a` lo abbiano visto. Qualcuno vedrebbe `b` prima di `a`.

Qui entra in gioco un array interno:

```ts
#waiting: unknown[] = [];
#busy = false;
```

Ogni `push` mette gli elementi in `#waiting`. Se il data layer sta già processando qualcosa si ferma lì, perché il ciclo in corso li raggiungerà. Altrimenti parte un ciclo che prende un elemento alla volta, finché la lista non è vuota.

```js
relayer.on('a', () => {
  order.push('a start');
  relayer.push({ event: 'b' });
  order.push('a end');
});
relayer.on('b', () => order.push('b'));
relayer.push({ event: 'a' });
// order: a start, a end, b
```

Ogni listener vede gli eventi nell'ordine in cui sono stati inseriti, e quando il `push` più esterno ritorna è stato processato tutto.

## I bug delle pagine vere

Le ultime correzioni nella libreria sono arrivate tutte dallo stesso posto: le pagine vere, dove succedono cose che nei test puliti non succedono.

**La libreria caricata due volte.** Due bundle diversi, una versione in cache e una nuova, uno script nel codice e uno nel tag manager: ognuno sostituirebbe `push`, e ogni evento verrebbe processato due volte. Un `WeakSet` dentro il modulo non basta, perché protegge solo la stessa copia del codice. Il segno va messo sull'array, con una proprietà nascosta la cui chiave è `Symbol.for('relayer')`, condivisa tra copie diverse della libreria. Chi arriva secondo vede il segno e non fa niente.

**Gli oggetti che arrivano da un iframe.** Ogni finestra ha il suo `Object.prototype`. Un controllo rigido come `Object.getPrototypeOf(obj) === Object.prototype` scarterebbe in silenzio tutto quello che arriva da un iframe. relayer accetta anche un prototipo che a sua volta non ha prototipo: in pratica, l'unico prototipo fatto così è l'`Object.prototype` di un'altra finestra.

**Prototype pollution.** Un oggetto che arriva da `JSON.parse` può contenere una chiave `__proto__`, e copiarla alla cieca può modificare il prototipo di tutti gli oggetti della pagina. Le chiavi `__proto__`, `constructor` e `prototype` vengono ignorate. Anche `getState` segue solo le chiavi proprie dello stato: `getState('constructor')` restituisce `undefined`, non la funzione `Object`.

**I valori che non si possono copiare.** `structuredClone` lancia un errore se trova una funzione o un nodo del DOM. Senza un `try/catch`, un oggetto con dentro un elemento HTML avrebbe fatto saltare l'intero push. Ora quella chiave viene scartata con un warning, e il resto passa.

**I metodi in vista.** `getState`, `on`, `off` e `push` sono aggiunti all'array come proprietà non enumerabili. Altrimenti `Object.keys` e `for...in` li vedrebbero insieme agli elementi.

## Come ho lavorato

Come ho accennato, sono partito dal punto di ingresso, dalla parte che conosco meglio: l'array e il suo `push`. Da lì ho costruito pian piano la logica interna. Ho passato parecchio tempo a ragionare sulla forma dei dati inviati con `push` e sui tempi del loro arrivo: l'array deve processare in ordine, in modo sincrono, a ogni push.

Sono un forte sostenitore di un data modeling il più trasparente possibile, e le soluzioni su misura non mi piacciono: il data layer non deve per forza servire al marketing o al tag management. Questo però non vuol dire coprire ogni caso d'uso, e ho scelto esplicitamente di non farlo. Un evento non si aspetta dati particolari: è un nome, più quello che si decide di metterci, senza uno schema da rispettare. Gli array si sostituiscono e non si uniscono, e sono tutto o niente: se un array contiene qualcosa che non si può copiare, lo scarto intero e tengo il valore precedente. Tenere solo gli elementi validi lascerebbe nello stato una lista di prodotti che sulla pagina non è mai esistita. Meglio l'ultimo valore completo.

Sono limiti voluti. Non volevo una cosa estremamente flessibile, e quindi delicata. Generalizzare il data modeling va bene, ma non a scapito della robustezza.

Non ho davvero diviso il lavoro in fasi. Ho iniziato a scrivere codice quasi subito e risolvevo i problemi man mano che li trovavo. Quando il codice diventava troppo contorto lo riscrivevo da capo, in una [forma migliore](https://www.reddit.com/r/explainlikeimfive/comments/1qkwmr/comment/cdducjk/). È successo anche con il linguaggio: ho iniziato in TypeScript, sono passato a JavaScript per mettere giù la logica senza combattere con i tipi, e sono tornato a TypeScript alla fine, quando sapevo cosa stavo tipizzando.

Per ogni problema risolto ho scritto un piccolo set di test. Il piccolo set è diventato [abbastanza grande](https://github.com/paolobietolini/relayer/blob/main/tests/relayer.test.ts) (circa 700 righe di test per meno di 300 di codice), perché avevo chiaro quale fosse il comportamento che volevo. Alla fine ho messo per iscritto le decisioni e le loro ragioni in un [DESIGN.md](https://github.com/paolobietolini/relayer/blob/main/DESIGN.md).

## Ricapitolando

Le domande da cui ero partito hanno risposte più semplici di quanto pensassi. I tag scattano perché `push` viene sostituito e chiama i listener. Il data layer ha un event listener perché chi consuma i dati deve sapere quando succede qualcosa, anche se arriva tardi: per questo ricorda gli eventi passati. E lo stato è la fotografia del momento, mentre l'array è la storia di come ci si è arrivati.

Alla fine il data layer non inventa niente. Di fatto è un event log: mette in un posto solo, e rende coerenti, strumenti che il browser e JavaScript offrono già. L’idea dei listener è quella di `EventTarget`, un’API del browser; i listener stanno in una `Map` di `Set`; le copie le fa `structuredClone`.

relayer oggi fa una cosa sola: raccoglie i dati nel browser e li tiene in ordine. Ha dei limiti noti, e per ora i dati non escono dalla pagina. Nel prossimo post parlo di quei limiti e del collector, il pezzo che porta questi eventi fuori dal browser.