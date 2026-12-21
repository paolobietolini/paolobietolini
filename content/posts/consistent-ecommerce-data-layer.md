---
title: "A consistent data layer for your ecommerce site: getting past the limits of Google's standard"
description: How to design a consistent ecommerce data layer that gets past the limits of Google's GA4 standard, with a data structure that scales and is easy to maintain.
lang: en
date: 2026-12-21
tags: [data-layer, ga4, ecommerce]
---

If you work in digital marketing, you know how crucial **precise, reliable tracking** is for making strategic decisions and optimising performance. But anyone who has implemented GA4 ecommerce tracking will have run into a few issues that can make managing the data more complex than it needs to be.

The standard Google proposes is a useful starting point, but it has several problems:

- **Inconsistent structure between events**: events such as `add_to_cart` and `page_view` follow different patterns (`action_object` vs. `object_action`), which makes it harder to standardise data collection.
- **Unnecessary repetition**: some data is only available in specific events when it could be available globally (e.g. `user_id`, `currency`).

### Why is this a problem?

For **marketers**, it means little flexibility and little scalability. Google no longer has a monopoly on analytics tools, and a more flexible setup makes it easier to integrate other analytics systems in parallel (e.g. Adobe Analytics, Mixpanel), as well as Customer Data Platforms (CDPs) and marketing automation tools. A clearer data structure also makes it easier to build custom audience segments and to analyse the customer journey.

For **developers**, it means writing more convoluted code to comply with a standard that could be improved. A consistent data layer reduces redundant code, simplifies maintenance and makes it easier to onboard new developers to the project. A well-structured data layer can also improve site performance by reducing the amount of unnecessary data sent.

### The solution: a clean, consistent and efficient data layer

In this article we'll look at an **alternative approach** to building a tidier, more practical data layer that:

✅ Keeps a uniform structure for every event

✅ Avoids duplicating unnecessary data

✅ Always uses the same key for items (e.g. `items[]`), whatever the event

✅ Simplifies the GTM setup by reducing the number of custom variables you need

✅ Makes it easier to integrate third-party platforms

✅ Makes the code easier to read and maintain

If you want to make your tracking less complex and get cleaner data that's easier to manage, read on. I'll show you step by step how to implement a **smarter, more scalable** data layer for your website or ecommerce site.

---

## Persistent variables in the data layer

In Google Tag Manager, every variable is defined at event level. This means that whenever an event carries one or more variables, GTM reads their values and keeps them until a new event sends a new value.

For example, say we have a `user_id` variable. If it's sent with a `login` event, GTM will keep that value for subsequent events too, unless another event updates it. You can use this behaviour to **avoid sending the same information repeatedly** and cut down on superfluous data. It's essential to define which information is genuinely "persistent" and which might change during the user's session.

## Naming convention

When it comes to data collection, the best way to set it up is to establish a naming convention for the data layer. This not only makes the code easier to read, it also means every stakeholder can easily understand what events and properties mean. A well-defined naming convention is the foundation of effective data governance.

In this section you'll see why the *object-action* framework, proposed by [Segment](https://segment.com/academy/collecting-data/naming-conventions-for-clean-data/), is an effective and scalable solution.

### The benefits of consistent naming

If you really want to get the most out of your data (and your investment in tracking), it's important to pay attention to how events are named. If you don't, your data will become messy, because different developers will implement tracking at different times and with different preferences. The result is a jumble of events that are hard to read and analyse. That inconsistency can lead to misinterpreted data and ineffective marketing decisions.

There are many different ways to name the same user interaction. Take the simple action of a user signing up to a newsletter. You could implement the event as "Subscription", "Signup" or "User Subscribed". As you can imagine, inconsistent naming makes analysis difficult, especially with large data sets. A consistent naming convention has the following benefits:

- **Consistency**: The main advantage of using a clear framework is consistent data. If all your different types of data and events are named in the same way, it becomes easier to compare them across tools. It's also easier to implement a single data layer for several tools. This consistency extends to documentation and team training too.
- **Convenience**: You'll probably keep adding new tracking as your company launches new features and products. With a standard convention for names and events, developers won't have to think about how to do it every time they implement new tracking. This speeds up implementation and reduces the risk of errors.
- **Clarity**: Data sets grow along with the company, and as more teams get involved (marketing, analytics, product and so on), sticking to standards means everyone can easily understand what each event means. You and your colleagues can run ad hoc analyses and launch experiments using data that's organised and easy to understand. Clear naming makes communication between teams easier and reduces ambiguity.

## The object-action framework

According to several online sources, including [Growth Method](https://growthmethod.com/object-action-framework/#:~:text=The%20object%2Daction%20framework%20states,Submitted%20and%20not%20Form%20Submit), the *object-action* framework is widely recognised as a *best practice* in event tracking. It's worth noting that, although Google Analytics 4 uses its own standard naming, the *object-action* approach can coexist with it and even enrich your analysis.

The underlying concept is simple: every event should follow the *object_action* pattern.

- **Object**: the element we want to track (e.g. a form, a link, a button, a cart, a page).
- **Action**: the interaction that takes place on that element (e.g. click, view, submit).

This approach has an immediate advantage: it simplifies data analysis. For example, if you wanted to analyse user behaviour while browsing a product list, you'd only need to filter for events with the `product` prefix (e.g. `productListView`, `productView`, `productSelect`). This helps keep events in a logical order and makes them easier to read.

📌 *Note:* GA4 uses a different naming convention, but you can get around this by using an **event-scoped custom dimension** to store the original event name from your own naming convention (*object-action*). This lets you analyse data in GA4 using your own logical structure while staying compatible with Google's data model.

### Notation, case and language

To keep things uniform and readable, it's essential to set clear rules on two points:

- **Notation (casing)**: there are different ways to write event names, such as `camelCasing`, `snake_casing`, `PascalCasing` and `kebab-casing`. What matters is choosing one style and using it consistently throughout the data layer. Consistent notation reduces errors and makes the code easier to understand. Personally I prefer `camelCasing` and English names, because both conventions are widely used in web programming and make it easier to work with international teams, but the choice depends on your company's needs and preferences. **It's crucial to document the choice you make.**
- **Spaces**: avoiding spaces in event names is good practice. It prevents misunderstandings, both for people reading the code and for the systems processing the data. For example, some analytics tools might interpret a name containing a space as two separate entities. Spaces can also cause problems with some programming languages and analytics platforms.

Finally, it's essential to pay attention to upper and lower case. In tracking systems, `cart_add` and `Cart_Add` would be treated as **different events**, causing inconsistencies in the data and making it hard to aggregate and analyse. Defining a standard (usually all lower case or `camelCasing`) and following it strictly prevents errors and makes tracking more reliable. Adding **automated validators** to the development process can help ensure these rules are followed.

Some examples of notation:

| Event names | Notation | Language |
| --- | --- | --- |
| productView, cartAdd, formSubmit | Camel casing | English |
| prodotto_visualizzazione, carrello_aggiunta, form_invio | Snake casing | Italian |
| CartAdd, form_invio | Mixed, **not acceptable** | Mixed, **not acceptable** |

## Practical examples and implementation proposals

Now for the practical part! Here are some examples you can copy, customise and adapt to your needs.

As well as following the *object-action* framework, a fundamental principle is to organise the *data layer* logically, separating objects by function. For example, it makes no sense to send general ecommerce data, such as the currency, with every product event. As we saw earlier, variables keep their values until the page is closed or changed. A more efficient solution would be to create a global object for the site, containing basic information that's always available on every page load.

This global object can be pushed to the `dataLayer` when the page initialises.

```js
window.dataLayer = window.dataLayer || [];
window.dataLayer.push({
  event: 'pageLoad',
  platform: {
    environment: 'production',
    country: 'IT',
    currency: 'EUR',
  },
  page: {
    pageCategory: {
      pageType: 'Homepage',
      category: 'home',
    },
    pageInfo: {
      pageLanguage: 'IT',
      cmsPath: 'content~home',
    },
  },
  user: {
    userIdSAP: '12345789',
    userIdSalesforce: '7845646',
    loggedIn: false,
    userId: '001124',
  },
  cart: {
    cartId: '1234546484',
    cartQuantity: 5,
    cartValue: 1000.0,
    cartProductLines: 3,
    items: [
      {
        productId: '12546',
        productSKU: 'ABC',
        productPrice: 12.99,
        productAvailability: 'IN_STOCK',
        productQuantity: 1,
        productCategory: 'home',
      },
      {
        // ... other products in the cart
      },
    ],
  },
});
```

Because events and objects persist in the data layer, there's no need to send these parameters again with subsequent events. If I wanted to send the product view event on the same page, I'd only need to push the `items` array to the data layer:

```js
window.dataLayer.push({
  event: 'productView',
  items: [
    {
      productId: '12546',
      productSKU: 'ABC',
      productPrice: 12.99,
      productAvailability: 'IN_STOCK',
      productQuantity: 1,
      productCategory: 'home',
      productVariantId: 'ABN-125',
      productVariant: 'green',
    },
  ],
});
```

For a product list view, just change the event name and add products to the `items` array:

```js
window.dataLayer.push({
  event: 'productListView',
  items: [
    {
      productId: '12546',
      productSKU: 'ABC',
      productPrice: 12.99,
      productAvailability: 'IN_STOCK',
      productQuantity: 1,
      productCategory: 'home',
    },
    {
      productId: '78901',
      productSKU: 'DEF',
      productPrice: 19.99,
      productAvailability: 'OUT_OF_STOCK',
      productQuantity: 0,
      productCategory: 'electronics',
    },
  ],
});
```

Before every event with `items`, reset the array with `dataLayer.push({ items: null })`. GTM merges arrays instead of replacing them, so products from the previous event can end up in the new one.

```js
dataLayer.push({ items: null })
window.dataLayer.push({
  event: 'cartAdd', // 'cartRemove'
  items: [
    {
      productId: '12546',
      productSKU: 'ABC',
      productPrice: 12.99,
      productAvailability: 'IN_STOCK',
      productQuantity: 2,
      productCategory: 'home',
    },
  ],
});
```

### Extending the `items` object

The `items` object can be extended with other information relevant to your business, such as:

- `productBrand`: Product brand
- `productColor`: Product colour
- `productSize`: Product size
- `promotionId`: ID of the promotion applied
- `promotionName`: Name of the promotion applied
- `itemListName`: Name of the list the item appeared in (e.g. "Related Products", "Search Results")
- `itemListId`: ID of the list
- `itemPosition`: Position of the item in the list

### Standard events for an ecommerce site

Here's a proposed set of actions and objects for an ecommerce site. You're completely free to customise it, so adapt the table to your needs. Consider also how important it is to track events related to the **wishlist**, **reviews**, the **checkout process** (specific steps) and **content interactions** (e.g. product video views).

| Object | Action | Example event names |
| --- | --- | --- |
| Product | View | `productView` |
| Product | Click (selection) | `productClick` |
| Product | Add to favourites | `productFavoriteAdd`, `productFavoriteRemove` |
| Cart | View | `cartView` |
| Cart | Update (quantity) | `cartUpdate` |
| Cart | Share | `cartShare` |
| Cart | Save (to wishlist) | `cartSave` |
| Cart | Delete product | `cartDelete` |
| Cart | Add product | `cartAdd` |
| Cart | Remove product | `cartRemove` |
| Order | Completion | `orderComplete` |
| Order | Update (status) | `orderUpdate` |
| Order | Cancellation | `orderCancel` |
| Order | Refund | `orderRefund` |
| Checkout | Start | `checkoutStart` |
| Checkout | Information step (e.g. shipping) | `checkoutShippingInfo`, `checkoutPaymentInfo` |
| Checkout | Payment completion | `checkoutPaymentComplete` |
| Form | View | `formView` |
| Form | Interaction (e.g. focus on a field) | `formInteract` |
| Form | Submission | `formSubmit` |
| Link | Click (leaving the site) | `linkClickOutbound` |
| Link | Click (internal) | `linkClickInternal` |
| Search | Search box view | `searchBoxView` |
| Search | Query submission | `searchSubmit` |
| Search | Results viewed | `searchResultsView` |
| Video | Playback start | `videoStart` |
| Video | Pause | `videoPause` |
| Video | Completion | `videoComplete` |
| Download | File downloaded | `fileDownload` |

This table can be expanded, modified and customised for other sectors too (Hotels: `hotelView`, `bookingConfirm`; Blogs: `articleView`, `commentSubmit`; Showcase sites: `storeLocationView`, `directionsGet` and so on). What matters is staying consistent with the *object-action* framework.

### Organising events with categories

For companies that collect data through several channels (e.g. website, mobile app, company portal), a further improvement is to add a **category** to events. This lets you segment the data more clearly and simplifies analysis across platforms. The category can be included directly in the event name or as a separate property in the `dataLayer`.

For example, using the first option (in the event name):

- `web:userSignUp` → Sign-up on the website
- `app:userSignUp` → Sign-up through the mobile app
- `crm:userSignUp` → Sign-up recorded in the CRM

Using a separate property:

```js
window.dataLayer.push({
  event: 'userSignUp',
  eventCategory: 'web', // or 'app', or 'crm'
  // ... other event properties
});
```

Both approaches have their advantages. Including the category in the event name makes the source immediately clear, while a separate property gives you more flexibility when filtering and building reports in GA4 and other platforms.

This split lets marketing, development and analytics teams **filter data quickly**, avoiding ambiguity and making the tracked information easier to read. Clear, consistent categories are particularly useful for companies with complex digital ecosystems, because they keep the data layer tidier and more scalable. **Define the categories you'll use clearly from the start.**

### Example setup in Google Tag Manager

Here's an example of how to set up a `productView` event in Google Tag Manager using the proposed data layer structure:

- **Create a Data Layer Variable**:
  - Go to **Variables** > **New**
  - Type: **Data Layer Variable**
  - Name: `dl_product_items`
  - Data Layer Variable Name: `items` *This retrieves the array of `items` objects from the event.*

- **Create a Data Layer Variable for a single parameter (e.g. `productId`)**:
  - Go to **Variables** > **New**
  - Type: **Data Layer Variable**
  - Name: `dl_product_id`
  - Data Layer Variable Name: `items.0.productId` *This retrieves the `productId` of the first element in the `items` array. You may need to create similar variables for other parameters.*

- **Create an event-based trigger**:
  - Go to **Triggers** > **New**
  - Type: **Custom Event**
  - Event name: `productView`

- **Set up a Google Analytics 4 tag**:
  - Go to **Tags** > **New**
  - Type: **Google Analytics: GA4 Event**
  - Configuration tag: *Select your GA4 configuration tag*
  - Event name: `view_item` <- We need to use the naming convention [proposed by Google](https://support.google.com/analytics/answer/9267735?hl=en#online-sales)
  - **Event parameters**:
    - Click "Add row" and create the following parameters (adapting them to your needs):
      - Parameter name: `items`
      - Value: `{{dl_product_items}}` *(the variable that retrieves the whole `items` array)*
  - **Custom dimensions (event-scoped)**:
    - If you want to keep the name of your `object-action` event:
      - Parameter name: `original_event`
      - Value: `productView` *(or use a data layer variable to retrieve the event name dynamically)*
  - Select the trigger you created (`productView`)

### Using the Object Keys Remapper variable

The [Object Keys Remapper](https://tagmanager.google.com/gallery/#/owners/paolobtl/templates/gtm-template-object-remapper) variable can make it much simpler to map the `items` object in your custom data layer to the format GA4 expects. Instead of manually creating a separate data layer variable for each item property, you can configure the Object Keys Remapper variable to transform the `items` object into the correct format (for example, renaming `productId` to `item_id`, `productPrice` to `price` and so on).

### Final thoughts and next steps

Implementing a clean, consistent and efficient data layer takes planning and collaboration between marketing and development teams. Next steps could include:

- **Writing detailed documentation** for the naming convention and data layer structure.
- **Training teams** to use the new data layer.
- **Testing thoroughly** to make sure the tracking is implemented correctly.
- **Monitoring data quality regularly** in GA4 and other platforms.
- **Iterating on and improving** the data layer in response to new needs and feedback.

With this approach you can get more reliable data, simplify your tracking setup and unlock deeper analysis to guide your marketing strategies.

## References and useful resources

- [Google Developers - The data layer](https://developers.google.com/tag-platform/devguides/datalayer)
- [Analytics Mania - Complete Google Tag Manager Data Layer Tutorial](https://www.analyticsmania.com/post/ultimate-google-tag-manager-data-layer-tutorial/)
- [Stape - End-to-end guide on data layer in Google Tag Manager](https://stape.io/blog/end-to-end-guide-on-data-layer-in-google-tag-manager)
- [ObservePoint - Data Layer Best Practices for an Analytics Implementation](https://www.observepoint.com/blog-posts/data-layer-best-practices-analytics/)
- [Segment - Naming Conventions: Why You Need Them for Clean Data](https://segment.com/academy/collecting-data/naming-conventions-for-clean-data/)
- [Segment - Naming Conventions Best Practices](https://segment.com/docs/protocols/tracking-plan/best-practices/)
- [Medium (Alex Ran) - Naming Convention: How to name tracking events](https://alexzran.medium.com/naming-convention-how-to-name-tracking-events-605792071591)
- [Braze - Event Naming Conventions](https://www.braze.com/docs/user_guide/data_and_analytics/custom_data/event_naming_conventions/)
- [[GA4] Set up ecommerce events](https://support.google.com/analytics/answer/12200568?hl=en)
- [Peak Metrics - How to track ecommerce in Google Analytics 4 (in Italian)](https://www.peakmetrics.net/blog/web-analytics/configurazione-ecommerce-ga4/)

**Note**: The links were up to date when this article was first written, in April 2025. Always check the sources directly to make sure the information is still available and current.
