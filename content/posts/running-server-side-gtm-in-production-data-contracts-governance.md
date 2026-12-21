---
title: Running server-side GTM in production (3/3) – Data contracts and governance
description: Two events with the same ID. How many sign-ups is that? Deciding what to collect, handling rejected events in sGTM and counting subscriptions in BigQuery.
lang: en
date: 2026-12-21
tags: [sgtm-handbook, server-side]
---

I’m keeping the second C.

In [part 2](/posts/running-server-side-gtm-in-production-testing-updates-observability/) I followed three newsletter sign-ups from the browser to the tagging server.

| Sign-up | Browser | Server |
| --- | ---: | ---: |
| A | 1 | 1 |
| B | 1 | 0 |
| C | 1 | 2 |
| **Total** | **3** | **3** |

I left one question open. Now that I know I’ve counted C twice, what do I do with the second one?

If the person who runs the newsletter asks me tomorrow morning how many distinct sign-ups I saw on the server, my answer is two, A and C. If a developer asks me five minutes later how many times the server recorded C, I’d like to be able to say two again.

Had I thrown away the second C on arrival, I’d already have got one of those answers wrong.

## Who am I making a contract with?

If somebody asked me to design data collection for an online shop today, one of the first things I’d do is talk to the people who’ll use the data.

I have a soft spot for data modelling. Left to my own devices, I could spend quite some time designing a beautiful data model only to find I’m the only person querying it.

Take a `purchase`. Whoever runs the campaigns wants to know as soon as possible that somebody placed an order. The product team might want to know which product list the customer started from. Whoever works out net revenue for the month will also need to know whether the order was cancelled or refunded.

If the customer returns a pair of shoes a week later, what do I do with last week’s `purchase`? If I’m studying how people use the site, I still want to know that the customer completed checkout. To find out how much money we made on those shoes I’d also want to see what happened in the order management system.

Strictly speaking, receiving a `purchase` tells me somebody sent me a `purchase`. Even to establish whether there’s an order behind it, I could do with an ID the order management system recognises.

## What goes in the data layer?

A while ago I wrote about [how I’d design an ecommerce data layer](/posts/consistent-ecommerce-data-layer/). One small detail still bothers me. In `page_view` the action comes after the object. In `add_to_cart` it comes first. I prefer to stick to one order and write `productView`, `cartAdd` and `orderComplete`. When I send the events to GA4 I translate the names into the ones Google expects.

We can argue about naming conventions for hours. I’d settle what `productId` means before writing the first line of code.

Say I’m looking at a shoe that comes in three colours and eight sizes. Does the ID identify the model, the red shoe or the red shoe in a size 42? If the warehouse tracks stock by size and I give it the model number, I can write the most elegant query in the world and still have no idea which pair left the warehouse.

Let’s say we’ve agreed to use the variant ID. Do I also need to send the category?

It depends. If I need it for an analysis in BigQuery and I have the catalogue, I can look it up there. If the team lives in the GA4 ecommerce report, I can send it with the event or look at [item data import](https://support.google.com/analytics/answer/10071144?hl=en). Either way I’d use the company’s catalogue classification.

I’d ask whoever requested the category one more question. Do you want to know which category the shoes are in today or where the customer found them in January?

By June the shoes might be in the outlet. To reconstruct January’s category I need the catalogue as it was then or a record of the category at the time. And the catalogue may be no help at all in establishing that the shoes were third in the list of recommended products.

That’s how I’d decide what to collect while I still have the chance. If all I had tomorrow was the ID, what could I reconstruct? I’ll leave the mechanics of enriching events with backend data for a separate article.

## Back to the newsletter

In [part 1](/posts/running-server-side-gtm-in-production-infrastructure-releases/) marketing asked me to send the newsletter sign-ups I was already tracking in GA4 to Meta. We called the ticket `TRK-142`. Imagine assigning it tomorrow to a developer who hasn’t read either article.

When should the event fire? When the form displays a success message? What if the site shows exactly the same message to somebody who’s already subscribed?

For this example the newsletter team and I agree to count **a new subscription confirmed by the service that manages the list**. An address already on the list doesn’t count again. If I unsubscribe and sign up again six months later, that’s a new subscription.

Here’s what I’d put on the site.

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

And here’s the contract I’d attach to the ticket.

| Field | Who supplies it and what I can rely on |
| --- | --- |
| `eventId` | The subscription service generates an ID for each new sign-up. If it repeats the confirmation, it reuses the ID. IDs are unique across all lists. |
| `listId` | Identifies the newsletter. For now we accept `weekly` and `monthly`. |
| `schemaVersion` | The site tells me which version of the agreement it’s using. This is `v1`. |

The ID identifies the subscription. If I used the email address, two sign-ups by the same person six months apart would look like a duplicate. I don’t need the email address to do this count anyway.

In the web container I map `newsletterSignup` to `newsletter_signup` from part 2 and send `event_id`, `list_id` and `schema_version`. If we launch a daily newsletter tomorrow, I’d better update the systems that read `list_id` before we go live. Otherwise on launch day I’ll reject every single sign-up to the new list. Very efficiently, too.

## What do I do with bad data?

I’ve received data in production in a different format from the one we agreed on and collected it anyway. Why? Because I didn’t have time to do anything else.

The trouble is that every analyst who uses the data may end up spending the time I saved. And each may solve the same problem slightly differently.

I’d check the newsletter event in three places.

1. **On the site.** I ask the developer to test a confirmation with a missing ID. The test should fail before release. If it happens in production the person should still be able to subscribe.
2. **In the web container.** I check that the variables GTM reads belong to the current confirmation. I try two consecutive sign-ups, the second with no ID. If I can still see the first ID, I’ve just invented a duplicate.
3. **On the server, before routing the event.** I check what actually arrived. Calling the field `eventId` on the site and the outgoing parameter `event_id` has already given me an excellent opportunity to get it wrong.

If the ID is missing, in this implementation I stop the event from reaching the destinations. Where permitted, I record the time, the event name and the reason for rejection, `BAD_ID`. I could have received just about anything in that field. I’d rather keep its contents out of the logs.

There’s a small catch. If the site blocks the event because the ID is missing, how many rows will I find in the server’s rejection table? Zero. Whichever check rejects an event needs a way to report it. In the example the function on the site returns the reason to the caller. On the server I have a dedicated tag.

On Cloud Run I can start with a [log-based counter](https://docs.cloud.google.com/logging/docs/logs-based-metrics/counter-metrics). The template needs [permission to log in production](https://developers.google.com/tag-platform/tag-manager/server-side/permissions#logging). To investigate rejections over time I can also write to a separate table with [`BigQuery.insert`](https://developers.google.com/tag-platform/tag-manager/server-side/api#bigquery).

This table lets me count and diagnose errors. There’s no way I can reconstruct the missing sign-up from `BAD_ID` alone. For that I’d go back to the service that confirmed it.

## What if C is valid but I can’t send it to Meta?

Say the person who signed up declined advertising consent. For this example, assume I’m allowed to send C to GA4 for site analytics and record it in BigQuery.

C reaches the tagging server twice. Both times it has a valid ID, the right list and the schema version I expect. I open Preview in the server container. What should I see?

- **GA4.** The tag sends `newsletter_signup` on each arrival. I expect two outgoing requests.
- **BigQuery.** I write two rows to the arrivals table. For each one I record the time it arrived, the event name, `event_id`, `list_id` and `schema_version`.
- **Meta.** The tag never fires. I check the outgoing requests too. I expect exactly zero going to Meta.

How many rows do I find for C in the rejection table? Zero there too. The sign-up is valid and the Meta tag did exactly what I asked it to do.

If I’d set up an alert in [part 2](/posts/running-server-side-gtm-in-production-testing-updates-observability/) for every sign-up I saw on the server that was missing from Meta, I’d have a false alarm on my hands. For that comparison I need to start with just the sign-ups I was allowed to send to Meta. I still want to know that C arrived twice, though.

## How many times do I count C?

The first thing I’d do in BigQuery is give the things I’m counting two different names. In one table a row represents an arrival at the server. In another it represents a distinct sign-up the server observed.

If you’ve worked with Databricks you’ll recognise the [medallion architecture](https://docs.databricks.com/gcp/en/lakehouse/medallion). I’m borrowing the names for the newsletter.

| Layer | What I keep | Result |
| --- | --- | --- |
| Bronze | Every valid arrival I’m allowed to record, including repeats | A, C, C |
| Silver | One row per sign-up, with the number of times I saw it | A × 1, C × 2 |
| Gold | A count of distinct sign-ups per newsletter | 2 for `weekly` |

My Bronze table is already limited to permitted fields and events. Rejections get a table of their own. At this scale two views will do nicely for Silver and Gold.

The interesting bit of the query is quite small.

```sql
SELECT event_id,
       COUNT(*) AS observations,
       COUNT(DISTINCT list_id) AS list_count
FROM sgtm_demo.bronze
WHERE event_name = 'newsletter_signup'
  AND schema_version = 'v1'
GROUP BY event_id
```

For C I expect two observations and one list. Now send another C, this time for the `monthly` list.

If I’d simply taken the first row, I’d have decided which newsletter the customer subscribed to based on the order in which contradictory messages reached me. I’d rather flag C for investigation and temporarily leave it out of the count. I’m left with one unambiguous sign-up, A, and one conflict to resolve.

That’s why I’d keep the deduplication rule in a shared view. Whoever knows the data writes it and we review it with the people who’ll use it. If two analysts query that view in six months’ time, at least they should agree on how many times to count C.

What about B? Still missing. If somebody asks me how many new subscribers the newsletter actually gained, it’s time to open the system that manages the list.

### Does anybody tell the advertising platforms?

I’ll change one thing for this test. This time I have permission to send C to Meta too. If the tag fires on every valid arrival, the server sends two requests. A query in BigQuery can’t recall the second one.

For web purchases, [GA4 deduplicates `purchase` events from the same user with the same `transaction_id`](https://support.google.com/analytics/answer/12313109?hl=en).

The newsletter ticket was about Meta, though. [Meta documents how it deduplicates an event](https://developers.facebook.com/documentation/ads-commerce/conversions-api/deduplicate-pixel-and-server-events) received from both the browser Pixel and the Conversions API on the server. Both copies must reach the same Pixel ID within 48 hours of each other. The event name and ID must match (`event` and `eventID` in the browser, `event_name` and `event_id` on the server).

In C’s case, both requests come from the server. For this method, the guide doesn’t say what happens if I send the same `event_name` and `event_id` twice through the Conversions API. I wouldn’t assume Meta counts just one sign-up.

For `TRK-142` I’d send the same confirmation twice from the server to a test destination and check how many sign-ups Meta counts. If I need to guarantee a single send, I have to intervene before the second request goes out. The Silver view can wait until tomorrow morning. The tag can’t.

## Who decides whether we can ship?

During my last year at Dyson the developers would ask me before a release whether everything was OK on the analytics side.

Looking back, some of the governance I’m trying to describe was already there in that question. What happens when the person they used to ask changes jobs?

For the newsletter I’d like to open the ticket and find who decided what counts as a sign-up, who generates the ID, who checks the event before release and who gets the alert if we start rejecting every `daily` sign-up tomorrow morning. They might all be the same person. And if my involvement ends at handover, I’d like whoever gets that alert to know about it before it arrives.

## How much of this would I actually do?

For a single site I’d start with the three tests from part 2. I’d add a confirmation with a missing ID and a test without permission to send the advertising event. I’d write the expected results in the ticket and make sure the first alert reaches a named person.

If the site changes often, I’d add the tests to the developers’ release process. Once several people start doing the same calculations I’d share the views and track changes to the contract.

I’ve put together `examples/newsletter` for [sgtm-handbook](https://github.com/paolobietolini/sgtm-handbook). The local demo uses synthetic data. For Cloud Run there’s template code, BigQuery SQL and instructions for testing the alerts. The advertising destinations still need configuring for each project.

With Python and Node.js installed, run `python3 tests/check.py` from the example directory. The test also adds a C for the wrong list. To see what happened to B look at the first line of output, before deduplication.

In three articles we’ve managed to make subscribing to a newsletter quite complicated. Before opening a Google Cloud project I’d try one last test. It takes ten minutes and requires no infrastructure.

Pick an event you use every day. Ask the person who implemented it and the person who uses it in a report to write down, separately, what has to happen for it to count once.

That’s where I’d start.

[Part 1 · Infrastructure and releases](/posts/running-server-side-gtm-in-production-infrastructure-releases/) · [Part 2 · Testing, updates and observability](/posts/running-server-side-gtm-in-production-testing-updates-observability/) · [All articles](/tags/sgtm-handbook/)