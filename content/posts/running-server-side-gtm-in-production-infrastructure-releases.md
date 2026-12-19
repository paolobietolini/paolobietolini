---
title: Running server-side GTM in production (1/3): infrastructure and releases
description: Your tagging server is an application. How to make it reproducible and reviewable wherever it runs. Part 1 of a series, with an example repository.
lang: en
date: 2026-12-19
tags: [sgtm-handbook, server-side]
---

The first time I did data collection professionally was at Dyson. As soon as I joined the team, I realised people there worked differently from what I was used to: many practices came straight from software engineering culture. Peer review before every release, no external dependencies, every script written in-house so we had full control over what we published (a habit I brought to Aldi: I use practically no extensions of any kind). Then gradual rollouts, no releases on Fridays, and a freeze from Black Friday to 8 January.

Since we were already on Google Cloud, we were lucky enough to be among the first to use server-side tagging, which had been announced the year before I arrived. We ran an App Engine instance, managed almost entirely by the team.

Server-side tagging changed the way tagging works, because it moves collection to a server. The logic changes: you go from a frontend approach to a backend one, and what matters now are HTTP requests and responses, not the interaction with the browser.

And yet, however different the approach was, our process stayed exactly the same. We kept using sGTM as an extension of the client side. Our observability was basic and mostly browser-side: in practice sGTM was a proxy, and the real power of server-side tagging went unused.

## Proxy or application?

What do I mean by proxy? The server container is a JavaScript application running on Node.js, inside a Docker image, that collects the data it receives, for example from the browser, and routes it ([Google](https://developers.google.com/tag-platform/learn/sst-fundamentals/2-what-is-sst)). It can be transparent, just passing things along, or it can be a point in the infrastructure that works on the data before it reaches its destination. It is a bridge between the browser and the servers that receive the data.

And if it is an application, someone has to run it and maintain it. It is not only about building the right tags, but about making sure the application fits *correctly* into the rest of the stack. Almost every guide on sGTM stops at the setup; few explain how you live with a tagging server for years.

I wrote “correctly”: what does that mean? Correct means aligned with what the business needs, working and maintained. sGTM is a piece of engineering inside a larger infrastructure, not just a tool to get around ad blockers. Ad blockers know about it anyway: the [EasyPrivacy](https://github.com/easylist/easylist/blob/master/easyprivacy/easyprivacy_general.txt) list has a section on server-side GTM and blocks any address like `sgtm.example.com`. In this series of three articles, which will become the chapters of a handbook, I want to show how to use it professionally. The examples are in the [sgtm-handbook](https://github.com/paolobietolini/sgtm-handbook) repository. All the articles in the series are under the [sgtm-handbook](/tags/sgtm-handbook/) tag.

## What I mean by professional

To me, a setup is professional if the answer to six questions is yes:

1. **Reproducible:** can I rebuild everything from scratch from a repository?
2. **Reviewable:** does every change go through a review and leave a trace?
3. **Tested:** are there tests before and after publishing, beyond clicking through preview by hand?
4. **Observable:** do I notice when it breaks, before someone else tells me?
5. **Maintained:** do I know which server version is running and when I last updated it?
6. **Contractual:** does the outgoing data respect the schema, consent and deduplication?

This article covers the first two. Tests, observability and updates are part 2; the data contract and governance are part 3.

One caveat: not everyone needs everything. A small online shop does not need what a multinational needs. In part 3 I will try to split all of this into maturity levels.

### Reproducible

Reproducible means being able to rebuild the infrastructure from scratch from a repository. If a service breaks, or I need another one just like it, I run the same code again instead of trying to remember which buttons I clicked. I show how later on, in “Infrastructure as code”.

### Reviewable

Reviewable means, first of all, thinking in terms of repositories and branches, as in software. At Dyson we used GTM 360, and whoever made a change created their own branch. In GTM they are called workspaces, and everyone named theirs after their ticket number. It should always be done, even by people who work alone or whose tagging needs are much smaller than a multinational’s.

Ideally you would version the container JSON in Git. That is harder, and I come back to it later. The easy part is using workspaces well and writing a clear note every time you publish. Standard GTM allows at most three workspaces, so the work has to be split: neither one workspace where I do everything, nor everything in the default one. Each workspace should make it possible to roll back a change if we find out it does not work.

Even a small team that does not use Git should at least use workspaces and write good publish notes, because that is where things get lost. Being professional also means this: six months from now we find out something broke, and we need to know when it was changed. It takes time, but today LLMs, MCP and APIs can speed the work up a lot.

Every change, whether it lives in a workspace or in a Git branch, goes through a review before it reaches production. A colleague can do it, an LLM, or even me, but before the release I have to write down the test cases, even in a separate document: what I want to achieve, which edge cases I cover, which choices I made.

An example. For Google Ads enhanced conversions I had to collect the phone number, but the form had no field for the country code. I built a lookup table that derived the international prefix from the start of the number, and I chose not to include every country in the world: only the ones that shop’s customers came from. It was a design choice; I covered it in QA and told the client. That is also what review is for: checking that design choices match what we expect.

Reviewable also means working in logical blocks. If I have to track a form and find out it needs many subcategories, I split the work into several parts and publish them one at a time, because each one could break something. I open a branch every time a change could break something else, so six months from now I know where to look. The right word is *atomic*, like a database transaction: a change that is self-contained and reproducible.

## Where it runs doesn’t matter

Server-side does not mean Stape or another vendor, nor Cloud Run. Those are ways of hosting the application, which is always the same. Wherever it runs, the pieces are the same:

- Google’s Docker image
- two services (one that receives traffic and one for preview)
- the container config string
- the address of the preview server
- TLS on your own domain
- a health check

Choosing a hosted service changes who manages these pieces, not the pieces themselves.

Every choice has pros and cons. A provider like Stape or Taggrs makes maintenance easier because it is managed. On Cloud Run I manage it myself; with Docker on my own server even more so, because I am closer to the metal. I described that last case in a [dedicated article](https://paolobietolini.com/posts/on-premise-sgtm-docker-implementation/).

It depends on how much control I want and on the business. A bank might want everything on-premise; an online shop can afford a managed service. Managed services offer dashboards and ready-made settings, which may or may not fit our needs: that has to be decided when choosing. Four things stay ours in any case, though: the container, the tests, the data contract and governance. You can delegate the infrastructure, not the responsibility.

So server-side is not just a way to get data to marketing platforms. It is a piece of software whose role has to be decided.

<img src="/images/blog/2026/sgtm-professional-diagram-en.png" alt="Diagram: the tagging server between site and vendors, with client, contract and tags; below, repository and CI, observability and warehouse">

A few numbers help. On Cloud Run, Google suggests a minimum of two instances and a maximum of ten, each with 1 vCPU and 512 MiB, for a load between 35 and 350 requests per second depending on the tags ([guide](https://developers.google.com/tag-platform/tag-manager/server-side/cloud-run-setup-guide?provisioning=manual)). Google estimates about 45 dollars a month per instance with CPU always allocated ([costs](https://developers.google.com/tag-platform/tag-manager/server-side/cloud-run-setup-guide?provisioning=manual#cloud_run_cost)): with two instances that is about 90, load balancer excluded. The one-vCPU limit per instance applies everywhere: to handle more traffic you add instances, not CPUs.

There is also a concrete trap: automatic provisioning from Tag Manager creates everything in the `us-central1` region, in the United States ([Google course](https://developers.google.com/tag-platform/learn/sst-fundamentals/7-planning-infrastructure)). For a European site that means extra latency and data processed overseas, so it is the first default not to accept.

## Infrastructure as code

If the tagging server is an application, its infrastructure should live in a repository like any other service’s. Square, for example, runs development, staging and production from a single Terraform configuration: fewer human errors and a history of changes in git ([Square](https://developer.squareup.com/blog/deploying-server-side-google-tag-manager-on-cloud-run/)).

The series repository has three examples that do exactly the same things: Docker Compose for your own server, and Terraform and a gcloud script for Cloud Run. All three follow a shared [spec](https://github.com/paolobietolini/sgtm-handbook/blob/main/SPEC.md), where every requirement links to the Google documentation it comes from. I actually ran them, and the README says what was tested and what was not.

Some choices apply to any implementation:

- **Pinned version.** Google’s guides use the `stable` tag, which changes version without asking you. In the examples the version is written out: an update becomes a change you make, review and can undo. How to keep it up to date is a topic for part 2.
- **A chosen region, never the default.** The `us-central1` point applies.
- **Separate preview.** The preview server has its own address and never runs more than one instance, otherwise preview breaks. With a load balancer or a CDN in front, the timeout must be longer than 20 seconds.
- **Environments.** In a server container you won’t find the Environments option of the web container: there is production and preview, and the config string is always the same.

One detail struck me: on some points, Google Cloud’s general documentation recommends different things from the sGTM guide, for example on who can reach the service when a load balancer sits in front of it. The spec has [a table](https://github.com/paolobietolini/sgtm-handbook/blob/main/SPEC.md#where-googles-docs-disagree) comparing them. It is the kind of thing you only discover when you treat sGTM as a service and not as a plugin.

An honest warning: in the Cloud Run examples the config string is a plain environment variable, and with Terraform it also ends up in the state. For sensitive values Google recommends Secret Manager; the [spec](https://github.com/paolobietolini/sgtm-handbook/blob/main/SPEC.md#container_config) explains how to use it, but I have not tested it yet.

The tool you write your infrastructure with is also part of the chain you have to govern: in December 2026 HashiCorp suspended Terraform’s cloud service for a few days after finding unauthorised access to the service itself, four days after an attack on its CI systems ([bulletin](https://discuss.hashicorp.com/t/78844)). Here too it pays to pin versions: the [Terraform example](https://github.com/paolobietolini/sgtm-handbook/tree/main/deploy/terraform-cloudrun) does it for the provider and keeps the lock file in the repository. I cover this in part 3.

## The container as code

The infrastructure is the easy part. The container, meaning tags, triggers, variables and clients, is where the real work happens, and that is where review and history matter.

The software analogy holds up fairly well: the workspace is a branch, the version is a release, publishing is the deploy. With one limit: GTM has a single stream of versions per container, so there are no parallel release branches as in Git. A workspace can still pick up changes that have already been published, and if there are conflicts, Tag Manager shows them and asks you to resolve them ([Google](https://support.google.com/tagmanager/answer/7059647)).

Google itself points people who work with diffs and Git to container export and import. In practice, though, it is hard. The exported JSON is noisy, and exporting and importing on every change gets heavy. The API helps, because it lets you read only the relevant parts instead of the whole container. The repository has a tool, [gtm-export](https://github.com/paolobietolini/sgtm-handbook/tree/main/tools/gtm-export), that saves one file per tag, trigger and variable and removes the fields that change on every save, so the diff shows only real changes.

The full pipeline, with export, pull request, review, version creation and publishing through the API ([reference](https://developers.google.com/tag-platform/tag-manager/api/reference/rest)), makes sense above all in a large infrastructure or in an agency that has to roll out many containers. At Dyson, with GTM 360, zones almost solved the problem: by changing a single container we deployed to every country.

The advantage of a repository is still real. You can work locally and push to a shared repository that developers can see too, so Tag Manager stops being a black box. LLMs and agents can work on it as well, using the same API: for example my [GTM MCP Server](https://github.com/paolobietolini/gtm-mcp-server), now archived, or the one maintained by [Stape](https://stape.io/solutions/gtm-mcp-server). With its own account and only the Edit permission, an agent opens a proposal to review, but it cannot create versions or publish ([Google](https://support.google.com/tagmanager/answer/6107011)).

## An example, from start to finish

Let’s put the pieces together with an ordinary change: marketing asks to send newsletter sign-ups to Meta as well as GA4.

1. **The ticket.** The request becomes a ticket, for example TRK-142, with what is needed and why.
2. **The workspace.** I open a workspace called TRK-142. It contains only this change, nothing else.
3. **The test cases, before touching anything.** What must happen: the event fires only after a successful sign-up, and only once. I also write down the choices I make and the edge cases I leave out.
4. **The trace.** Once the change is done, I export the TRK-142 workspace with gtm-export and open a pull request: the diff shows a new tag and a new trigger, nothing else. The infrastructure has not changed, so Terraform stays as it is.
5. **The review.** A colleague, an LLM or me with fresh eyes: does the change do what the ticket says, and nothing more?
6. **Publishing.** The version name and description say what changes and refer to TRK-142. Then I merge the pull request.

Six months later someone notices that sign-ups on Meta have doubled. I search for TRK-142, find the version, the diff and the test cases, and within minutes I know whether the problem is in the change or somewhere else. If needed, I remove just that change in a new workspace. Republishing a six-month-old version would also undo everything that came after it. None of this needs special tools: just the habit of working this way. Tests, observability and the data contract are left out on purpose: in the last article I put everything together in a complete implementation, on one of the infrastructures in the repository.

## Where we are

At this point we have a service that can be rebuilt from a repository and a container that only changes after a review. Now that it is code, it can be tested, updated and observed: that is part 2.

The code for this article is in [sgtm-handbook](https://github.com/paolobietolini/sgtm-handbook); the other parts will follow under the [#sgtm-handbook](/tags/sgtm-handbook/) tag.
