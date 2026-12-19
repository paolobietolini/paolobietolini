---
title: What happens when you call dataLayer.push()
date: 2026-12-16
lang: en
description: Most explanations call the data layer a JavaScript object that holds data. True, but that says nothing about how it works. I built my own, relayer, to find out why a data layer needs an event listener, how its state differs from the array, and what happens to data pushed before the library loads. The answers come down to three simple ideas (an array that doubles as a buffer, a replaced push, and listeners that remember the past).
tags: [data-layer, javascript, tag-management]
---

Reinventing the wheel is an interesting exercise, especially now, when AI is abstracting away the knowledge we used to take for granted.

The data layer was one of the things I took for granted. As far as I know, in the last twelve years only one [article](https://www.simoahava.com/analytics/data-layer/) has managed to explain in depth how it works. The rest describe it vaguely as a JavaScript object that holds data.

Correct, of course. But how does it actually work? How does it make tags fire? Why does Adobe’s data layer have an event listener, and how is the data layer’s state different from the array itself?

I asked myself these questions for years, and [God](https://en.wikipedia.org/wiki/Ronnie_James_Dio) only knows how many times I reread Adobe’s page on [event listeners](https://experienceleague.adobe.com/en/docs/experience-platform/collection/acdl/acdl-methods/addeventlistener) trying to understand how they work under the hood. I even read the Chromium [source code](https://chromium.googlesource.com/chromium/src/+/07b6b88e38cb2e2b8dfaccf25b27fefd66766349/third_party/blink/renderer/core/dom/events/event_target.cc) that handles events, but nothing: I couldn’t see why on earth a data layer would need an event listener.

So, adrift in my sea of ignorance, I decided to build my own data layer, [relayer](https://github.com/paolobietolini/relayer), confident that I’d figure it out along the way.

I started by writing the internal logic of the event queue, but I soon realized I was missing pieces: I was trying to solve a problem I didn’t fully understand yet. So I started over, from the entry point: a plain array.

## It all starts with an array

```javascript
window.relayer = window.relayer || [];
```

Once the array existed, the first problem was that it did nothing. How do Adobe and Google make things happen when you call `push`?

They rewrote `push`, sure. But that creates another problem: if the custom `push` does the work, what happens to everything pushed **before** `push` was replaced? In other words, how do I handle data that lands in a container whose behavior changes at an unpredictable moment?

The answer is simpler than I expected: the buffer is the array itself. Until the library loads, `window.relayer` is an ordinary array with the ordinary `push`, and the data piles up there. When the library arrives, it does three things:

```ts
const pending = relayer.splice(0);  // take everything out of the array
this.#initialize(this.#queue);      // replace push, add getState, on and off
this.#queue.push(...pending);       // put it all back, through the new push
```

Items that arrived early are processed exactly like the ones that arrive later, in the same order.

You might ask: why not push only **after** the library has loaded? Because that would add complexity to the site. We want the data layer to be transparent and not change the logic of what is already there.

Think of an ecommerce site that pushes its products as soon as the page loads. At that moment the library may not be running yet, and we don’t want to ask the developers to delay loading the products. We could do the opposite and load the library as early as possible, but the web is asynchronous and we don’t always control the timing. As careful developers and engineers, we let the data layer collect the data on its own, in whatever order it arrives.

The Google Tag Manager snippet does exactly the same thing:

```html
<!-- Google Tag Manager -->
<script>(function(p,a,o,l,O){p[l]=p[l]||[];p[l].push({'gtm.start':
new Date().getTime(),event:'gtm.js'});var f=a.getElementsByTagName(o)[0],
j=a.createElement(o),dl=l!='dataLayer'?'&l='+l:'';j.async=true;j.src=
'https://www.googletagmanager.com/gtm.js?id='+O+dl;f.parentNode.insertBefore(j,f);
})(window,document,'script','dataLayer','GTM-XXXX');</script>
<!-- End Google Tag Manager -->
```

Before `gtm.js` has even been downloaded, the snippet creates the array (`p[l]=p[l]||[]`) and pushes the first event into it, `gtm.js`. When the container arrives, that event is already waiting for it. There’s another detail: if the array isn’t called `dataLayer`, its name is passed in the script URL (`&l=`), because the library can’t guess it. relayer does the same with a `data-layer` attribute on the script tag.

So the data layer stops being a simple list of data and becomes an event log, where every entry is processed in order.

## Data, events and functions

The new `push` doesn’t put items straight into the array: first it classifies them, with a function called `createItem`. Every item can be only one of three things.

| Item | Kind | What happens |
| --- | --- | --- |
| An object without `event` | data | merged into the state |
| An object with a string `event` | event | merged into the state, then passed to whoever listens for that event |
| A function | command | run once, never stored in the array |

Anything else is dropped with a `console.warn`.

```js
relayer.push({ page: { name: 'home' } });                // data
relayer.push({ event: 'add_to_cart', item: { id: 7 } }); // event
relayer.push((dl) => console.log(dl.getState('page')));  // function
```

Data describes what the page is like. Events describe something that happened. And functions?

### What a function is for in a data layer

This was the part I understood least. A function isn’t data: it’s a command, and it solves the same problem as before, seen from the other side.

If my code runs before the library has loaded, `relayer.on` and `relayer.getState` don’t exist yet: `relayer` is still a plain array. But I can push a function into it. It waits in line like everything else, and when the library reaches it, it calls the function with the data layer and all its methods:

```javascript
window.relayer = window.relayer || [];
relayer.push((dl) => {
  dl.on('add_to_cart', (event) => { /* ... */ });
});
```

It’s the same pattern Adobe documents for registering event listeners: `adobeDataLayer.push(function(dl) { dl.addEventListener(...) })`.

There’s a subtler effect too: the function runs at the point in the queue where it was pushed. If it reads the state, it sees only what the items before it have built.

## From functions to event listeners

Which brings us back to the question I started with: why does a data layer need an event listener?

Because whoever consumes the data (a tag manager, an analytics script, an A/B test) needs to know **when** something happens, without checking the array every hundred milliseconds. A listener is a function registered for an event name, and it is called every time that event arrives:

```js
const off = relayer.on('cta_click', (event) => {
  console.log(event); // { event: 'cta_click', eventInfo: { id: 'hero' } }
});
off(); // stop listening
```

If you work with a tag manager, you already know them by another name: triggers. A custom event trigger in GTM, or a rule on “Data Pushed” in Adobe Tags, is essentially a listener on an event name. `relayer.on('*', ...)` is the equivalent of a trigger that fires on every event.

But there’s one piece that Chromium’s source code (or Adobe’s documentation) couldn’t explain to me, and it’s why I didn’t get it. A DOM listener only receives events that happen **after** it’s registered: if you click a button before the script has added the listener, that click is gone. A data layer can’t work like that. The tag manager might load a minute after the page, and it still needs to see the `page_view`.

That’s why a data layer’s listener has a memory. relayer, like Adobe’s data layer, keeps a copy of every event and lets you choose what to receive:

| scope | Past events | Future events |
| --- | --- | --- |
| `'all'` (default) | yes, replayed in order | yes |
| `'past'` | yes | no |
| `'future'` | no | yes |

```js
relayer.on('page_view', handler, { scope: 'future' });
```

Replay makes load order irrelevant. That’s the difference between a DOM event listener and a data layer’s, and it was the piece I was missing.

## Analytics must never break the site

The data layer has to be vendor agnostic: it shouldn’t know who will push to it or who will consume the data. Above all, it must never throw. It runs on pages it doesn’t control, with data it doesn’t control, and an exception would stop the script that called `push`. Losing a field costs far less than a broken page.

So `push` never throws. An invalid item is skipped with a warning, an invalid key inside a valid item is skipped, and the rest of the same `push` is processed as usual:

```ts
try {
  const item = this.#process(data, queue.length);
  if (!NOT_STORED.has(item.kind)) originalPush.call(queue, data);
} catch (err) {
  console.warn('[relayer] item skipped', err);
}
```

There’s one deliberate exception: `on` throws a `TypeError` if the callback isn’t a function.

```ts
if (typeof callback !== 'function')
  throw new TypeError('[relayer listener] callback parameter should be a function');
```

The difference is who wrote the broken code. The data in `push` comes from the page, from code the data layer doesn’t control. A listener, on the other hand, is written by the developer integrating the data layer: passing something that isn’t a function is a programming error, and a loud error is more useful than a listener that is silently ignored. And if `on` is called inside a function pushed into the array, the error is caught and logged to the console: the site doesn’t break there either.

## State and events

Back to the other question: how are the state and the array different?

The array is the record: it holds, in order, the original objects that were pushed. The state is the result: all those objects merged into one, a snapshot of the page right now. You read it with `getState`:

```js
relayer.push({ page: { name: 'home', language: 'en' } });
relayer.push({ user: { loggedIn: true } });
relayer.getState();            // { page: { name: 'home', language: 'en' }, user: { loggedIn: true } }
relayer.getState('page.name'); // 'home'
```

The merge rules are few:

- nested objects are merged key by key, so each part of the site can push its own section (`page`, `user`, `cart`);
- arrays and every other value **replace** the previous value, because merging a product list by index makes no sense;
- `null` **deletes** a key, `undefined` leaves it as it is (`undefined` is also what you get when a property is missing, so it can’t mean “delete”);
- the `event` key never enters the state: the state describes the page, an event describes something that happened, and keeping `event: 'cta_click'` in the state would make it look like a property of the page.

```js
relayer.push({ page: { name: 'home', language: 'en' } });
relayer.push({ page: { name: null, language: undefined } });
relayer.getState(); // { page: { language: 'en' } }
```

Finally, nobody shares memory with the page. The state, the event history and the listeners’ arguments are all copies. If you change your object after the push, or a listener changes the event it receives, the data layer stays the same.

## Order and time

Everything is synchronous: when `push` returns, the state is up to date and the listeners have already been called. But what happens if a listener, while handling an event, pushes something itself?

The obvious solution is to process it right away. The result, though, is nesting: event `b` would fire halfway through the handling of `a`, before `a`’s other listeners had seen it. Some listeners would see `b` before `a`.

This is where an internal array comes in:

```ts
#waiting: unknown[] = [];
#busy = false;
```

Every `push` puts its items in `#waiting`. If the data layer is already processing something, it stops there, because the running loop will get to them. Otherwise a loop starts and takes one item at a time until the list is empty.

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

Every listener sees events in the order they were pushed, and by the time the outermost `push` returns, everything has been processed.

## Bugs from real pages

The last fixes to the library all came from the same place: real pages, where things happen that never happen in clean tests.

**The library loaded twice.** Two different bundles, a cached version and a new one, one script in the code and one in the tag manager: each would replace `push`, and every event would be processed twice. A `WeakSet` inside the module isn’t enough, because it only protects the same copy of the code. The marker has to go on the array, as a hidden property keyed with `Symbol.for('relayer')`, which is shared across separate copies of the library. Whoever arrives second sees the marker and does nothing.

**Objects from an iframe.** Every window has its own `Object.prototype`. A strict check like `Object.getPrototypeOf(obj) === Object.prototype` would silently drop everything pushed from an iframe. relayer also accepts a prototype that has no prototype of its own: in practice, the only prototype like that is another window’s `Object.prototype`.

**Prototype pollution.** An object coming from `JSON.parse` can contain a `__proto__` key, and copying it blindly can change the prototype of every object on the page. The keys `__proto__`, `constructor` and `prototype` are ignored. `getState` also follows only the state’s own keys: `getState('constructor')` returns `undefined`, not the `Object` function.

**Values that can’t be copied.** `structuredClone` throws if it finds a function or a DOM node. Without a `try/catch`, an object holding an HTML element would have blown up the whole push. Now that key is dropped with a warning, and the rest goes through.

**Methods in plain sight.** `getState`, `on`, `off` and `push` are added to the array as non-enumerable properties. Otherwise `Object.keys` and `for...in` would list them alongside the items.

## How I worked

As I mentioned, I started from the entry point, the part I know best: the array and its `push`. From there I slowly built the internal logic. I spent a good while thinking about the shape of the data sent with `push` and the timing of its arrival: the array has to process in order, synchronously, on every push.

I’m a strong believer in data modeling that is as transparent as possible, and I don’t like custom solutions: a data layer doesn’t have to serve marketing or tag management. That doesn’t mean covering every use case, though, and I deliberately chose not to. An event doesn’t expect any particular data: it’s a name, plus whatever you decide to put in it, with no schema to follow. Arrays replace rather than merge, and they’re all or nothing: if an array contains something that can’t be copied, I drop the whole array and keep the previous value. Keeping only the valid items would leave a product list in the state that never existed on the page. Better the last complete value.

These limits are intentional. I didn’t want something extremely flexible, and therefore fragile. Generalizing the data model is fine, but not at the expense of robustness.

I didn’t really split the work into phases. I started writing code almost right away and fixed problems as I found them. When the code got too convoluted, I rewrote it from scratch in a [better shape](https://www.reddit.com/r/explainlikeimfive/comments/1qkwmr/comment/cdducjk/). The same happened with the language: I started in TypeScript, switched to JavaScript to lay down the logic without fighting the types, and went back to TypeScript at the end, once I knew what I was typing.

For every problem I solved, I wrote a small set of tests. The small set became [fairly large](https://github.com/paolobietolini/relayer/blob/main/tests/relayer.test.ts) (about 700 lines of tests for under 300 lines of code), because I knew exactly what behavior I wanted. At the end I wrote down the decisions and their reasons in a [DESIGN.md](https://github.com/paolobietolini/relayer/blob/main/DESIGN.md).

## Wrapping up

The questions I started with have simpler answers than I thought. Tags fire because `push` is replaced and calls the listeners. The data layer has an event listener because whoever consumes the data needs to know when something happens, even if they show up late: that’s why it remembers past events. And the state is a snapshot of the moment, while the array is the story of how it got there.

In the end, the data layer doesn’t invent anything. It’s an event log: it brings together, and makes consistent, tools that the browser and JavaScript already provide. Listeners follow the same idea as `EventTarget`, a browser API; they live in a `Map` of `Set`s; `structuredClone` makes the copies.

Today relayer does one thing: it collects data in the browser and keeps it in order. It has known limits, and for now the data never leaves the page. In the next post I’ll cover those limits and the collector, the piece that takes these events out of the browser.