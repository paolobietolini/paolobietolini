---
title: Doing more, not doing new
date: 2026-11-28
lang: en
description: "This post comes from a feeling of irritation, maybe disappointment, at the gap between the story we're told about AI and LLMs and the way they're actually used. Research labs and big companies present LLMs as an incredible, disruptive technology that will change the world. Meanwhile the average user still works exactly as before."
tags: [essay, ai, productivity, llm]
---
In mid-November 2026 Gartner published an article on [disposable applications](https://www.gartner.com/en/articles/disposable-applications-ai) and listed them among its [strategic technology trends for 2027](https://www.gartner.com/en/articles/top-technology-trends-2027). It's an interesting read, but it takes a strategic, managerial angle: deciding which apps to keep and which to retire based on your needs and resources. That's not what I am focusing on here.

This post comes from a feeling of irritation, maybe disappointment, at the gap between the story we're told about AI and LLMs and the way they're actually used.
Research labs and big companies present LLMs as an incredible, disruptive technology that will change the world. Meanwhile the average (or rather, the median) user still works exactly as before: one more tool in the box, more output and more throughput, and everything else left where it was.
In my bubble we talk about AI a lot. Too much. MeasureCamps are now mostly about AI, and yet nobody, me included, has actually innovated anything in our field. Conversational analytics, or my own [MCP server](https://github.com/paolobietolini/gtm-mcp-server), aren't new ideas. They're tools built on top of an operating model we already had.

## Everyone can build software

In a world where anyone can build their own custom app, software becomes disposable, and so do ideas. Nobody is going to build the next Twitter over a weekend, and spinning up an e-commerce site in two hours won't make anyone rich. If everyone can build the same things, nobody stands out. Especially when the tool everyone has is used to churn out the same old, stale ideas.

While I was thinking about this post, LinkedIn showed me [a post by Jon Schlebach](https://lnkd.in/p/d_xnkQjP) that touches on part of what I'm yapping about here. Disposable software already exists, and it's called Excel: a forty-year-old program that does what it has to do, built on an idea borrowed from the physical world, continuous-form printer paper (which I loved handling as a kid, especially tearing off the perforated strips on the sides). We don't need twenty more copies of it, badly vibe-coded and even worse maintained. Building is getting cheap. Maintaining what we build is not.

We don't need more apps. We need new ideas that genuinely change how we work and how we use our creativity, and then we need to be able to maintain what we've made. As always, and I know it's obvious: quality over quantity.

## The rearview mirror

The core of this post is the disconnect between a tool the general public has never seen before (AI) and our inability to innovate with it.

In *The Medium Is the Massage: An Inventory of Effects* (1967), Marshall McLuhan wrote: "We look at the present through a rearview mirror. We march backwards into the future." In other words, we look at new things, and use them, through the habits and beliefs of the past.

In [*The Dynamo and the Computer: An Historical Perspective on the Modern Productivity Paradox*](https://www.almendron.com/tribuna/wp-content/uploads/2018/03/the-dynamo-and-the-computer-an-historical-perspective-on-the-modern-productivity-paradox.pdf), Paul David uses the electric dynamo to explain why new technologies take decades to visibly raise productivity. Factories first swapped the steam engine for a dynamo and left everything else as it was. The real gains came only when someone redesigned the factory around the new motor.

Brynjolfsson, Rock and Syverson make a similar point with their [Productivity J-Curve](https://www.nber.org/papers/w25148): general purpose technologies like AI require large complementary investments, often intangible and poorly measured. So, quotes aside, I'd expect an invention like this to still be used in an immature way. It happened with computers and with the early internet, which at first simply imitated the physical world (see Excel above).

My own field is a good example. Web analytics still thinks in pageviews and sessions, concepts inherited from the server log analyzers of the nineties. Even GA4, supposedly event-based, still revolves around `page_view` and `session_start`. When a site becomes a single page application there are no page loads anymore, so we fake them: we push a virtual pageview into the dataLayer to simulate something that no longer exists. And now we're putting AI on top of that same model, asking a chatbot to read our sessions for us. Innovation would be rethinking what we measure, not getting faster at measuring the old thing.

## Wrappers and shadows

I often see companies, startups and products calling themselves innovative when they're just [wrappers around an LLM](https://www.techradar.com/pro/when-the-model-takes-away-the-moat): services with someone else's model API key in the backend.

Far be it from me to say the technology is useless. I won't make [Clifford Stoll's mistake](https://www.nysaflt.org/workshops/colt/2010/The%20Internet.pdf). My bitterness (and mild misanthropy) is about us humans, not the tool. We shout about Prometheus's fire while staring at the shadows on the wall of Plato's cave.

## Survivorship bias

Thinking out loud about this post, I told myself that maybe we're just in a first phase, and that this very stagnation will lead to real innovation. Then I realized that's survivorship bias. There have been, and there will be, technologies that went nowhere: Google Glass (and now Meta's perv-glasses), 3D TVs, VR, and so on. Nothing guarantees that AI will bring real change. In theory we could stay stuck forever, and in many fields it already feels like we've been stuck for years.

## Where things are actually moving

But while one side stagnates, the other is making real progress.

Between 2025 and 2026, AI tools surfaced [a wave of vulnerabilities](https://www.stingrai.io/blog/zero-day-statistics-2026), many of them remote code execution bugs. Half of the vulnerabilities that Google's threat intelligence group identified as AI-discovered lead to RCE, against 26% across CVEs in general. Some of these bugs had been sitting in widely used code for years.

Here I agree with Daniel Stenberg and his FOSDEM talk [*Open Source Security in spite of AI*](https://archive.fosdem.org/2026/schedule/event/B7YKQ7-oss-in-spite-of-ai/): AI tools have amplified power users, letting them improve infrastructure that would otherwise never have seen those fixes (no time, no money, things simply overlooked). curl itself merged [around 50 bug fixes](https://www.theregister.com/2025/10/02/curl_project_swamped_with_ai/) from a single researcher's AI-assisted reports, from the same maintainer who had to shut down his bug bounty because of AI slop.

Antirez, Linus Torvalds, [DHH](https://world.hey.com/dhh/promoting-ai-agents-3ee04945): incredible programmers who, with AI, are either exploring ideas they've had for years or simply [publishing projects](https://github.com/antirez/c64-hw-simulator) that would otherwise have sat gathering dust.

Math too. From the [Erdős problems](https://www.quantamagazine.org/why-the-legendary-erdos-problems-are-falling-to-ai-20260803/) to an [apparent proof of the Riemann hypothesis](https://www.sciencenews.org/article/riemann-hypothesis-solved-math-ai), there has been significant progress. Part of it is a remix of the past: many Erdős "solutions" turned out to be forgotten results dug out of old papers. But not all of it, and even the remix lets us look at problems from a different angle. These results don't come from someone typing "solve this" into a chat box. They come from experts working back and forth with the model. The tool in the right hands, again.

## The Matthew effect

Which brings me to the Matthew effect: [the more popular a language or framework, the better LLMs are at it](https://arxiv.org/abs/2509.23261). Models are noticeably weaker in Rust than in Python or JavaScript, and some JavaScript snippets get reused by different models just because dozens of pages quote that exact example (search for how to escape HTML entities in JS: plenty of articles use a Tom & Jerry example, and so do the AIs).
And even when they know a language well, they often know an old version of it: ask for Go and you'll frequently get `ioutil` and `interface{}`, idioms the language itself has already moved past.

It's no coincidence that so many LLM-built web apps are written in Next.js. The loop is vicious: old sources produce already-old code for stale programs. Nothing new, and the old tastes older every round. Like an MP3 re-encoded from an MP3 a hundred times.

## Ideas are the bottleneck

The bottleneck is ideas, not tools. Over the last fifteen years we've invented too many JavaScript frameworks, too many abstractions of abstractions of abstractions, too many useless SaaS products. The future can't be a way of thinking that tastes old, something we've already seen in the rearview mirror.

I hope I get to see real innovation. Not the nonsensical claims of frontier lab CEOs, and not the blind hope of companies that want to replace their employees with a model that regurgitates instead of innovating.

For my part, I'm building my own analytics tool, tailored to what I actually need, without jumping through hoops for yet another new, already stale web analytics product. I'm doing it to understand how software of that calibre works: how the pieces are glued together, how the internal APIs and the external endpoints work (which is why I'm also writing an HTTP server in C). I'll never try to monetize it, precisely because if I can build it, anyone can. And our industry certainly doesn't need the same old solutions: the most "groundbreaking" novelty of recent years has been sending data server-side. Which is the same old hits, sent from a different place.