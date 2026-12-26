---
title: Running server-side GTM in production (1/3) – Infrastructure and releases
description: How to rebuild a tagging server and trace a container change six months after you published it. With examples for Docker and Cloud Run.
lang: en
date: 2026-12-19
tags: [sgtm-handbook, server-side]
featured: true
---

At Dyson we didn’t publish on Fridays. Come to think of it, between Black Friday and 8 January we didn’t publish at all.

That’s where I learnt to apply software engineering practices to data collection. A colleague reviewed every change before it went live, we rolled changes out gradually and we wrote all our scripts in-house so we knew exactly what we were putting on the site. I took that last habit with me to Aldi, where I hardly use any extensions.

We were already on Google Cloud and were lucky enough to be among the first to try server-side tagging. Google had announced it the year before I joined. We had an App Engine instance that we managed almost entirely ourselves.

The odd thing, looking back, is how little our way of working changed. We’d moved part of our data collection to a server and we were still looking at almost everything through the browser.

## How far can you see from the browser?

Say marketing asks me to send newsletter sign-ups to Meta as well as GA4. I open the site, sign up and see a request go out to `analytics.example.com` in the Network tab. The server comes back with a nice reassuring `200`.

How many requests did it send to Meta?

I could sit there staring at the Network tab all day. The application making that request is running on another machine.

At Dyson we mostly used sGTM as a proxy. The tagging server did little more than pass messages along. Even then, someone has to keep it running, update it and notice when the messages stop getting through.

That’s the bit I want to explore in this series. There’s [plenty of documentation](https://developers.google.com/tag-platform/learn/sst-fundamentals/2-what-is-sst) on setting up a tagging server. There’s considerably less on what it’s like to live with one for the next five years.

## Six questions I’d ask today

1. **Infrastructure.** If I had to rebuild the service tomorrow, what would I need besides the repository?
2. **Releases.** Does anybody review changes before they go live? Six months from now, will I still know why we made them?
3. **Testing.** What do I check before and after publishing? Which checks can I automate?
4. **Observability.** If sign-ups stop reaching Meta, will I find out before marketing calls?
5. **Updates.** Which version of the tagging server am I running? When did I last update it?
6. **Data contract.** What can I send, in what format and with whose consent? How do I avoid counting a sign-up twice?

I’ll cover the first two here. Part 2 tackles the next three. In part 3 I’ll look at the data contract, who gets to do what and how much of this is worth implementing for teams of different sizes.

The examples live in [sgtm-handbook](https://github.com/paolobietolini/sgtm-handbook), the companion repository for what will eventually be a three-chapter handbook.

## What goes in a workspace?

I’ll start with the second question because I already have everything I need to tidy up my releases in GTM.

At Dyson we used GTM 360. Whoever picked up a ticket opened a workspace and named it after the ticket number. Let’s call our newsletter ticket `TRK-142`.

Simple enough. Then I open the container, notice I could simplify a condition in the form trigger and tidy it up while I’m there. Four other tags use that trigger.

How do I publish just the newsletter change now?

That’s how I decide what belongs in a workspace. I keep changes together if I want to publish them together and, if necessary, undo them together. That applies even when I’m working on my own. [Standard GTM](https://support.google.com/tagmanager/answer/7059647) gives me the default workspace and two more. If both are taken, that little bit of housekeeping can wait.

Before I create the tag, I write down how I’ll know it works. Three lines will do for `TRK-142`.

| What I do | What I expect |
| --- | --- |
| Submit the form and get confirmation that I’ve signed up | One event goes to Meta. GA4 receives the event as before. |
| Submit an invalid email address | No sign-up event. |
| Reload the confirmation page | No further event. |

Those three lines already help with the review. If I open the workspace and find a click trigger on the *Subscribe* button, I can stop right there. I clicked that button in the second test too.

Sometimes the most useful thing to review is a decision that’s hard to read out of the code. I once had to collect phone numbers for Google Ads enhanced conversions from a form that didn’t ask for the country code. I built a lookup table to infer it from the first few digits and included only the countries the shop’s customers came from.

How would a colleague looking at the table know whether I’d left a country out deliberately or simply forgotten about it? In that case I documented the decision, covered it in QA and discussed it with the client.

## Who looks after the tagging server?

Back to the first question. To work out how I’d rebuild the service, I need to know how much of it I manage myself.

With a provider like Stape or TAGGRS I’d ask who updates the image, which logs I can see and what I’d have to set up again if I moved elsewhere. On Cloud Run I choose the image to deploy and how many instances to keep running. With [Docker on my own server](/posts/on-premise-sgtm-docker-implementation/) I also look after the machine running Docker.

In all three cases, the provider is unlikely to notice that my trigger counts people who mistype their email address as subscribers. That bit is still my job.

<img src="/images/blog/2026/sgtm-professional-diagram-en.png" alt="The tagging server routes website events to their destinations. The repository, tests, monitoring and data warehouse sit beneath the event flow.">

The examples in the repository use Google’s Docker image to run two services. The *tagging server* receives traffic from the site. The *preview server* lets me see what’s happening inside the container while I work on it. Both use the same image version and the same container configuration string, `CONTAINER_CONFIG`.

The tagging server needs the address of the preview server. I also need a domain for collection, HTTPS and a periodic check on `/healthy` to make sure the service responds.

### How much would this cost on Cloud Run?

[Google’s guide](https://developers.google.com/tag-platform/tag-manager/server-side/cloud-run-setup-guide?provisioning=manual) starts the tagging service with a minimum of 2 instances and a maximum of 10, each with 1 vCPU and 512 MiB of memory. Google estimates that this will handle 35 to 350 requests per second, depending on how many tags I run and what they do.

With CPU always allocated, [the estimate](https://developers.google.com/tag-platform/tag-manager/server-side/cloud-run-setup-guide?provisioning=manual#cloud_run_cost) is about $45 a month per instance. That’s $90 for the two minimum instances before I’ve added the load balancer or anything else. To handle more traffic, Google recommends adding instances and keeping each at one vCPU.

There’s one setting I’d check even before the price. If I let Tag Manager provision everything for me, the service ends up in [`us-central1`](https://developers.google.com/tag-platform/learn/sst-fundamentals/7-planning-infrastructure), in the US. If most of the site’s traffic comes from Europe, it’s worth choosing the region up front. Changing it later means creating another service.

## Infrastructure as code

Imagine going through that setup again six months from now. How many of those defaults will I remember to change?

I’ve put [three ways to recreate the service](https://github.com/paolobietolini/sgtm-handbook#side-by-side) in the repository. To see what’s happening on Cloud Run I’d start with the `gcloud` script, where each step is a command. For infrastructure I’m going to maintain I’d use [Terraform](https://github.com/paolobietolini/sgtm-handbook/tree/main/deploy/terraform-cloudrun). For my own server there’s Docker Compose.

[Square](https://developer.squareup.com/blog/deploying-server-side-google-tag-manager-on-cloud-run/) does something interesting with Terraform. They use one configuration for development, staging and production and spell out the differences in code. If I want to know why production gets more memory, I know where to look and I can trace the change in Git.

I’ve collected the requirements for all three examples in [one spec](https://github.com/paolobietolini/sgtm-handbook/blob/main/SPEC.md), with a link to the documentation behind each one. A couple of details are easy to miss.

- **Image version.** With `stable` I could deploy again tomorrow and get a different version from the one I tested today. The examples specify the version explicitly. I’ve also pinned the Terraform provider and checked in the lock file.
- **Preview.** The preview server has its own address and runs at most one instance. A second instance breaks preview. If there’s a load balancer or CDN in front, [the timeout needs to exceed 20 seconds](https://developers.google.com/tag-platform/tag-manager/server-side/manual-setup-guide).

One thing you **won’t** find in Git is the value of `CONTAINER_CONFIG`. It contains a token and needs to stay out of the repository. In the Cloud Run examples anyone who can read the service configuration can read that variable. With Terraform it also ends up in the state file. The [spec](https://github.com/paolobietolini/sgtm-handbook/blob/main/SPEC.md#container_config) explains how I’d use Secret Manager. I’ve yet to try that part.

I’ve run all three examples, none with live traffic. The [README](https://github.com/paolobietolini/sgtm-handbook#tested-on) lists exactly what I checked for each. With Terraform, for instance, I verified that both services responded over HTTPS, but I didn’t test Preview mode. The difference between those two checks will come in handy in part 2.

## What do I gain by putting the container in Git too?

GTM already keeps a version history. For `TRK-142` I could open the workspace summary, review the changes with a colleague, run the tests and publish with a version note like this.

> **TRK-142 – Send newsletter sign-ups to Meta**
>
> The tag fires on confirmation of a successful sign-up. Also tested submitting an invalid address and reloading the confirmation page. No changes to the GA4 tag.

If I were working on my own I’d be quite happy to stop there. I’d come back to the changes with fresh eyes and those three test cases in front of me. Git starts to earn its keep when I want the developer who wrote the form to review my trigger in the same place I review their code.

A workspace is a bit like a branch, with one limitation. GTM has a single version history per container. If somebody publishes while I’m working, I need to [update my workspace and resolve any conflicts](https://support.google.com/tagmanager/answer/7059647) before I finish the review.

I can [export the container as JSON](https://support.google.com/tagmanager/answer/6106997), but reading the diff between two exports is tedious. I wrote [gtm-export](https://github.com/paolobietolini/sgtm-handbook/tree/main/tools/gtm-export) to save each tag, trigger and variable in its own file and strip out fields that change on every save.

For the newsletter, when I compare the workspace with the version I started from, I expect the pull request to show one new tag and one new trigger. If the old form trigger has changed too, I already know what to ask whoever opened the pull request. Probably me.

Once the review is done, I check that the workspace still matches what we reviewed, publish in GTM and merge the pull request. Terraform has nothing to do with this release. The infrastructure hasn’t changed.

If I need to roll out the same change to dozens of containers, I can automate version creation and publishing through the [Tag Manager API](https://developers.google.com/tag-platform/tag-manager/api/reference/rest). At Dyson we’d solved much of that problem with GTM 360 zones. Changing one container let us publish across all countries.

## Six months later

Marketing tells me that sign-ups on Meta have doubled since yesterday. I look up `TRK-142`, pull out the test cases and reload the confirmation page. There goes the event again.

It’s tempting to republish the version immediately before `TRK-142`. That would also wipe out six months of unrelated work. I’d rather open a workspace on the current version and fix the one problem I’ve just reproduced.

Try opening the last version you published. Can you tell why you made that change and how you’d check that it still works today?

I’m left with one question. Between the first duplicate event and the call from marketing, how many more sign-ups did we count twice? In part 2 I’ll try to catch it a little earlier.

The code is in [sgtm-handbook](https://github.com/paolobietolini/sgtm-handbook). You’ll find the series under [#sgtm-handbook](/tags/sgtm-handbook/).
