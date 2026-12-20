---
title: Running server-side GTM in production (2/3) – Testing, updates and observability
description: The browser records a hundred newsletter sign-ups and the server counts a hundred. Are they the same ones? How to test a form and spot missing or duplicate events.
lang: en
date: 2026-12-20
tags: [sgtm-handbook, server-side]
---

Say the browser recorded a hundred newsletter sign-ups yesterday. I go and look at how many the tagging server recorded. A hundred.

I’d be quite happy to close the ticket at this point. Before I do, let’s pick three of those sign-ups and look at them individually.

| Sign-up | Browser | Server |
| --- | ---: | ---: |
| A | 1 | 1 |
| B | 1 | 0 |
| C | 1 | 2 |
| **Total** | **3** | **3** |

I’ve lost B somewhere along the way and counted C twice. I could spend months comparing totals without ever noticing.

In [part 1](/posts/running-server-side-gtm-in-production-infrastructure-releases/) I added a tag to send newsletter sign-ups to Meta, under ticket `TRK-142`. Six months later it took a call from marketing for me to find out I was counting them twice.

I’d tested the form before publishing, though. It worked.

## What did I test on the form?

I open the site in Preview, enter my email address, click *Subscribe* and see the tag fire. All good?

I try again, leaving the @ out of my address. The form tells me I’ve mistyped my email. If the tag fires again, I’ve got a problem.

On my first attempt, a tag firing on the button click and one firing on confirmation of a successful sign-up would have looked identical. All it took to tell them apart was one missing character.

That’s why I keep the three test cases from `TRK-142` in front of me.

| Test | How many new sign-ups should I send to Meta? |
| --- | ---: |
| The site confirms my subscription | 1 |
| The form rejects my address | 0 |
| I reload the confirmation page | 0 |

At Dyson we ran all the tests again after every release. We called it *post-publish validation*. It’s a remarkably effective way of finding out I’ve thoroughly tested one workspace and published another.

Back then we used sGTM mostly as a proxy and most of our checks stopped at the browser. Here the Meta tag runs on the server. How do I know it fired exactly once?

### Following a sign-up

Say the site writes these two pieces of information to the data layer when it receives confirmation of a sign-up.

```js
dataLayer.push({
  event: 'newsletter_signup',
  event_id: 'C'
})
```

`newsletter_signup` tells me somebody signed up. `C` tells me **which sign-up I’m looking at**. On a real site I’d use a unique ID generated at sign-up. If I reload the page and the site shows me the same confirmation, the ID should stay the same.

In the web container’s Preview mode I look for the event and check which tags fired. I open the browser’s *Network* tab, where I can see the requests the browser made. Did the one going to my collection domain take `C` with it? For that to happen I need to configure the tag to read the ID and pass it on.

I open [Preview in the server container](https://developers.google.com/tag-platform/tag-manager/server-side/debug) and look for the same request. The *client* is the part of sGTM that reads the request and turns it into event data. Is `C` still there? Good. Now I can open the Meta tag, count the outgoing requests and read the responses.

If `C` reached the server but disappeared from the event data, I already know where to look. I can leave the developer who wrote the form alone.

### How to repeat the test without filling in the form

By the third or fourth change to the server tag, even the most enthusiastic advocate of manual testing will have had enough of subscribing to the newsletter.

I already know what the browser sent. I can repeat that request from the terminal with `curl` and see what the server does with it.

The server Preview menu has an option called *Send requests manually*. It gives me the value of a [header to add to the request](https://www.simoahava.com/gtmtips/preview-server-side-google-tag-manager/) so it shows up in my Preview session. Here’s an example for the GA4 client.

```bash
curl -i -G 'https://analytics.example.com/g/collect' \
  -H "X-Gtm-Server-Preview: ${PREVIEW_HEADER}" \
  --data-urlencode 'v=2' \
  --data-urlencode 'tid=G-TEST123456' \
  --data-urlencode 'cid=123.456' \
  --data-urlencode 'en=newsletter_signup' \
  --data-urlencode 'ep.event_id=C'
```

Replace the domain and measurement ID with your test values and set `PREVIEW_HEADER` to the value from your current session. Tags can still send data in Preview, so check that they point to test destinations first.

For a single request I expect to see one event and, with the setup in `TRK-142`, one outgoing request to Meta. If I run `curl` twice, I’ve sent two requests myself. That detail starts to matter when I’m working out who’s duplicating what.

I could delete the form from the site altogether and this test would still pass. After all, I’ve just gone to some trouble to skip it.

## Which checks are worth automating?

On Thursday I publish and run all three tests again on the live site, outside Preview. I use recognisable test data and check what Meta receives too. Everything works.

On Monday somebody updates the confirmation page. People can still sign up, but the site has stopped writing `newsletter_signup` to the data layer. Nobody’s touched GTM. What would prompt me to run the tests again on Monday?

While I’m working on the form it’s only natural to test it. Once I’ve closed the ticket I’d have to remember to come back to it while I’m busy doing something else.

I’d automate the successful sign-up first. Every morning I’d have a browser fill out the form. I’d use a fresh test address each time, or from day two I might only be testing the “You’re already subscribed” message. After confirmation I expect a request to my server. If it’s missing or the server returns an error, I want an email.

[Playwright](https://playwright.dev/docs/network) lets me drive a browser and watch the same requests I was checking by hand in the Network tab. Here’s the part of the test that waits for the response. The form is already filled in and, in this example, the event name is in the URL.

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

I start waiting **before** the click. Otherwise I might miss the response. If your tag sends the event name in a POST body, that’s where you’ll need to look. Start with what you see in the Network tab on your own site.

This check would catch Monday’s problem. It would also happily pass if the browser sent two requests and the first one succeeded. To cover the third case in the table I’d count the requests for the same sign-up throughout the test, including the reload. The total should still be one.

Who runs the test every morning? If the developers already have automated tests for the site, I’d ask them to include ours and email me on failure. Then I’d deliberately misspell the event name in the test. I want to see that email arrive.

## What can change without anyone publishing in GTM?

The site can change, as it did on Monday. So can the software running the server container. If I ask you which version you have in production, there are two perfectly good answers.

| What I want to know | Where I look in GTM |
| --- | --- |
| Which tags, triggers and variables are live | Under *Versions* I look for the published container version |
| Which software runs them on the server | In the server container I open *Admin → Container settings* and check the Docker image version |

I can publish in GTM every week and have the same Docker image running on the server for a year.

Even if it’s called `stable`? Yes. On [Cloud Run](https://docs.cloud.google.com/run/docs/deploying) the name resolves to a specific image when I deploy the service. If Google points `stable` at a more recent image tomorrow, my service keeps running the old one until I deploy a new revision with the updated image.

### How long can I wait before updating?

Google [recommends updating at least on every major release](https://developers.google.com/tag-platform/tag-manager/server-side/cloud-run-setup-guide?provisioning=manual). The first number tells me the major version. If I’m running `4.6.0`, the next major release is `5.0.0`.

The interesting bit in Google’s recommendation is *at least*.

On 11 November 2026 [Node.js 24.22.3](https://nodejs.org/en/blog/release/v24.22.3/) came out with security fixes for the software sGTM runs on. On 17 November Google included it in version `4.7.0` of the tagging server image.

Had I stayed on `4.6.0` waiting for `5.0.0`, my server would have kept running the older version of Node.js without those fixes. I could have installed them as early as 17 November.

Between 2 February and 14 December 2026 I count nine versions in the [release notes](https://developers.google.com/tag-platform/tag-manager/server-side/release-notes), from `4.2.0` to `4.10.0`. All nine mention security updates.

With managed hosting, ask your provider who updates the image and how you’ll know when it changes. If you manage it yourself, [check-image-update](https://github.com/paolobietolini/sgtm-handbook/tree/main/tools/check-image-update) in the repository tells you when a new image is available. You decide when to install it.

I’d update both the tagging server and the preview server, then repeat the three newsletter tests. This time I haven’t published a thing in GTM.

## The server is up. How are the sign-ups doing?

Here’s a thought experiment. I pause the Meta tag. What happens to the server?

It keeps receiving requests and responding to them. The browser test can pass, the newsletter keeps gaining subscribers and nothing reaches Meta.

That’s what interests me about *observability*. If twenty sign-ups are missing tomorrow morning, can I use the information I collected today to work out where they stopped?

I’d start with two checks I can make even if I manage GTM on my own.

- **Does the server respond?** I can have a monitoring service visit [`/healthy`](https://developers.google.com/tag-platform/tag-manager/server-side/manual-setup-guide) on my collection domain at regular intervals. If several checks in a row fail, I get an email. Google shows [how to set up the check and notification](https://docs.cloud.google.com/monitoring/monitoring-uptime).
- **Does the sign-up reach its destination?** I make a recognisable test sign-up and look for it among the events the platform received. If the platform exposes the sign-up ID, I can search for it.

For a site with three sign-ups a week I’d start here. A Tuesday without sign-ups could be any Tuesday. If the nine o’clock test sign-up is missing, I have a good reason to investigate.

### Where do I look on Cloud Run?

In the Cloud Run console I open the tagging service and look at the graph of [requests by response code](https://developers.google.com/tag-platform/learn/sst-fundamentals/9-sst-monitoring?hl=en). Did the server return more errors than usual during the hour I lost the sign-ups?

If server errors (`5xx`) went up, I check how many copies of the tagging server were running (the instances) and how much CPU they were using. Then I open [Logs Explorer](https://docs.cloud.google.com/logging/docs/view/logs-explorer-interface). The graph tells me *when* to look. The logs, if I kept them, let me examine individual requests.

| Logs Explorer filter | What I’m looking for in that time range |
| --- | --- |
| `httpRequest.status >= 400` | Which requests failed and where they were going |
| `severity = "ERROR"` | Other errors the service logged |
| `logName: "stdout"` | Any messages the templates wrote with `logToConsole` |

If the server is responding normally I’m back to the table at the start of this article. How do I build it for yesterday’s sign-ups, when Preview was closed?

## Where did I lose B?

Imagine two spreadsheets. I add a row to the first whenever the web container sees confirmation of a sign-up. I add a row to the second when the server client has built the event from the request. Both rows include the time and the sign-up ID. I have no use for the email address here.

What matters is **who writes to the first sheet**. If the tagging server fills in both sheets, a request that gets lost on the way to the server leaves B out of both of them. And the numbers add up again.

I’d send the first observation to a separate endpoint on the site, independent of sGTM. I’d have both sources write to BigQuery, where I can compare the tables with a query. On the server side there’s also a [template published by Google](https://github.com/google/sgtm-ga4-to-bigquery), without official support, that writes a row for each GA4 hit.

To try the comparison yourself, run this query in BigQuery. It contains all three sign-ups so you can run it without connecting your site.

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

That leaves B and C. Try adding a server row for B. Then add a second web row for C. C still shows up, because two hits on each side still means two hits for one sign-up.

With real data I’d compare only sign-ups for which I expect both observations. I’d allow time for both sources to write their rows and check rows with missing IDs separately. If a sign-up is absent from both tables, I need an independent record, such as the subscriptions the site confirmed.

Remember the Meta tag I paused? The two tables could still match perfectly. For `TRK-142` I’d add a third sheet with a row for each attempt to send an event to Meta and the outcome. To find out what Meta actually processed, I check the destination too.

## How do I get an alert?

I’ve managed to avoid filling in the form every morning and now I have to remember to open BigQuery. I reckon I can do better.

The query returns one row per sign-up that needs investigating. In the example we get two, B and C. If all goes well tomorrow, how many rows do I expect? Zero.

1. In BigQuery I [schedule the comparison](https://docs.cloud.google.com/bigquery/docs/scheduling-queries) on real data, say once an hour, allowing time for late arrivals.
2. In [Cloud Monitoring](https://docs.cloud.google.com/bigquery/docs/create-alert-scheduled-query) I select the newsletter query and set an alert on the number of rows it returned. One row is enough in our example. On a site where some discrepancies are normal I’d watch the traffic before choosing a threshold.
3. I choose who gets the email. To test it I use my own address and the sample data for A, B and C, with the threshold set to zero.

The email tells me there’s something to investigate. The query results tell me what it is. For B I trace where the journey stopped. For C I check whether the server received two requests or whether I got two rows out of one request.

One last thing. If the query stops working, Cloud Monitoring can keep showing the last available count. If that was zero, I could sleep soundly for quite some time. I’d also get an alert if the comparison fails and check that both sources are still writing data.

We’ve found C twice. What do we do with the second one? What if the ID is missing or I don’t have consent to send the event to Meta? Part 3 brings those cases together with the rules that determine which data can leave the tagging server.

The examples and tools are in [sgtm-handbook](https://github.com/paolobietolini/sgtm-handbook). You’ll find the series under [#sgtm-handbook](/tags/sgtm-handbook/).
