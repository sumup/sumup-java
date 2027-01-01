<div align="center">

# SumUp Java SDK

[![Maven Central](https://img.shields.io/maven-central/v/com.sumup/sumup-sdk)](https://central.sonatype.com/artifact/com.sumup/sumup-sdk)
[![Documentation][docs-badge]](https://developer.sumup.com)
[![CI Status](https://github.com/sumup/sumup-java/actions/workflows/ci.yaml/badge.svg)](https://github.com/sumup/sumup-java/actions/workflows/ci.yaml)
[![License](https://img.shields.io/github/license/sumup/sumup-java)](./LICENSE)

</div>

_**IMPORTANT:** This SDK is under heavy development and subject to breaking changes._

The Java SDK for the SumUp [API](https://developer.sumup.com) generated from the canonical OpenAPI specification. Requires Java 17 or newer.

## Installation

### Gradle (Kotlin DSL)

Add the dependency in your `build.gradle.kts` file:

```kotlin
dependencies {
    implementation("com.sumup:sumup-sdk:0.1.6")
}
```

### Gradle (Groovy)

Add the dependency in your `build.gradle` file:

```groovy
dependencies {
    implementation 'com.sumup:sumup-sdk:0.1.6'
}
```

### Maven

Add the dependency in your `pom.xml` file:

```xml
<dependency>
  <groupId>com.sumup</groupId>
  <artifactId>sumup-sdk</artifactId>
  <version>0.1.6</version>
</dependency>
```

## Getting Started

Authenticate with a personal access token before making calls:

```bash
export SUMUP_API_KEY="my-token"
```

Create clients using the default constructor (reads `SUMUP_API_KEY`):

```java
SumUpClient client = new SumUpClient();
SumUpAsyncClient asyncClient = new SumUpAsyncClient();
```

Or pass the API key explicitly:

```java
SumUpClient client = new SumUpClient("api-key");
```

If you need more configuration, use the builder (for example, to override the base URL):

```java
SumUpClient client =
    SumUpClient.builder()
        .baseUri("https://api.sumup.com")
        .build();
```

## Usage

### Creating an Online Checkout

Synchronous example:

```java
import com.sumup.sdk.SumUpClient;
import com.sumup.sdk.models.CheckoutCreateRequest;
import com.sumup.sdk.models.Currency;
import java.util.UUID;

SumUpClient client =
    SumUpClient.builder()
        .build();

String merchantCode = client.merchant().getMerchantProfile().merchantCode();
String checkoutReference = "checkout-" + UUID.randomUUID();

CheckoutCreateRequest request =
    CheckoutCreateRequest.builder()
        .amount(10.00f)
        .currency(Currency.EUR)
        .checkoutReference(checkoutReference)
        .merchantCode(merchantCode)
        .description("Test payment")
        .redirectUrl("https://example.com/success")
        .returnUrl("https://example.com/webhook")
        .build();

var checkout = client.checkouts().create(request);
System.out.printf("Checkout %s created with id %s%n", checkout.checkoutReference(), checkout.id());
```

Asynchronous example:

```java
import com.sumup.sdk.SumUpAsyncClient;
import com.sumup.sdk.models.CheckoutCreateRequest;
import com.sumup.sdk.models.Currency;
import java.util.UUID;
import java.util.concurrent.CompletableFuture;

SumUpAsyncClient client =
    SumUpAsyncClient.builder()
        .build();

CompletableFuture<Void> checkoutFuture =
    client
        .merchant()
        .getMerchantProfile()
        .thenApply(profile -> profile.merchantCode())
        .thenCompose(
            merchantCode -> {
              String checkoutReference = "checkout-" + UUID.randomUUID();
              CheckoutCreateRequest request =
                  CheckoutCreateRequest.builder()
                      .amount(10.00f)
                      .currency(Currency.EUR)
                      .checkoutReference(checkoutReference)
                      .merchantCode(merchantCode)
                      .description("Test payment")
                      .redirectUrl("https://example.com/success")
                      .returnUrl("https://example.com/webhook")
                      .build();

              return client.checkouts().create(request);
            })
        .thenAccept(
            checkout ->
                System.out.printf(
                    "Checkout %s created (%s)%n",
                    checkout.checkoutReference(), checkout.id()));

checkoutFuture.join();
```

### Creating a Card Reader Checkout

Synchronous example:

```java
import com.sumup.sdk.SumUpClient;
import com.sumup.sdk.models.readers.checkouts.CreateReaderCheckoutRequest;
import com.sumup.sdk.models.readers.checkouts.CreateReaderCheckoutRequestTotalAmount;
import java.util.Optional;
import java.util.UUID;

String merchantCode = System.getenv("SUMUP_MERCHANT_CODE");

SumUpClient client =
    SumUpClient.builder()
        .build();

String readerId =
    Optional.ofNullable(System.getenv("SUMUP_READER_ID"))
        .orElseGet(
            () ->
                client.readers().list(merchantCode).items().stream()
                    .findFirst()
                    .map(reader -> reader.id())
                    .orElseThrow(() -> new IllegalStateException("No paired readers found.")));

CreateReaderCheckoutRequest request =
    CreateReaderCheckoutRequest.builder()
        .description("sumup-java reader checkout " + UUID.randomUUID())
        .totalAmount(
            CreateReaderCheckoutRequestTotalAmount.builder()
                .currency("EUR")
                .value(1000L) // €10.00
                .build())
        .returnUrl("https://example.com/webhook")
        .build();

client.readers().checkouts().create(merchantCode, readerId, request);
System.out.println("Reader checkout created.");
```

Asynchronous example:

```java
import com.sumup.sdk.SumUpAsyncClient;
import com.sumup.sdk.models.readers.checkouts.CreateReaderCheckoutRequest;
import com.sumup.sdk.models.readers.checkouts.CreateReaderCheckoutRequestTotalAmount;
import java.util.Optional;
import java.util.UUID;
import java.util.concurrent.CompletableFuture;

String merchantCode = System.getenv("SUMUP_MERCHANT_CODE");

SumUpAsyncClient client =
    SumUpAsyncClient.builder()
        .build();

CompletableFuture<String> readerIdFuture =
    Optional.ofNullable(System.getenv("SUMUP_READER_ID"))
        .map(CompletableFuture::completedFuture)
        .orElseGet(
            () ->
                client
                    .readers()
                    .list(merchantCode)
                    .thenApply(
                        response ->
                            response.items().stream()
                                .findFirst()
                                .map(reader -> reader.id())
                                .orElseThrow(
                                    () ->
                                        new IllegalStateException("No paired readers found."))));

readerIdFuture
    .thenCompose(
        readerId -> {
          CreateReaderCheckoutRequest request =
              CreateReaderCheckoutRequest.builder()
                  .description("sumup-java reader checkout " + UUID.randomUUID())
                  .totalAmount(
                      CreateReaderCheckoutRequestTotalAmount.builder()
                          .currency("EUR")
                          .value(1000L)
                          .build())
                  .returnUrl("https://example.com/webhook")
                  .build();

          return client.readers().checkouts().create(merchantCode, readerId, request);
        })
    .thenAccept(
        response ->
            System.out.printf(
                "Reader checkout created: %s%n",
                Optional.ofNullable(response.data())
                    .map(data -> data.clientTransactionId())
                    .orElse("<unknown>")))
    .join();
```

## API deprecation warnings

When a response includes a valid `Deprecation` or `Sunset` date, the client warns through `System.Logger` once per operation. It warns again if the dates or links change. The notice includes the OpenAPI operation ID, available dates, and any replacement and documentation links.

On the `SumUpClient` or `SumUpAsyncClient` builder, call `.deprecationHandler(null)` to disable warnings or `.deprecationHandler(notices::add)` to collect `DeprecationNotice` records.

## Handling errors

Catch `ApiStatusException` to inspect an unsuccessful API response:

```java
import com.sumup.sdk.core.ApiStatusException;

try {
    client.checkouts().get("your-checkout-id");
} catch (ApiStatusException error) {
    error.getProblem().ifPresent(problem ->
        System.out.println(problem.type() + ": " + problem.detail()));
}
```

`getStatusCode()`, `getResponseBody()`, and `getResponseHeaders()` provide the HTTP
status, original response text, and headers. Connection failures raise
`ApiConnectionException`; timeouts raise `ApiTimeoutException`. Both keep the original cause.

## Handling events

```java
var events = client.eventsHandler(secret, event ->
    System.out.printf("Unhandled event %s: %s%n", event.id(), event.type()));

events.onMemberUpdated(event -> {
    var member = event.fetchObject();
    System.out.printf("Member updated: %s%n", member.id());
});

events.handle(rawBody, signatureHeader);
```

Pass the original request bytes and the `X-SumUp-Webhook-Signature` header.
The SDK verifies the signature and its fixed five-minute delivery window before processing.
Register callbacks before serving requests and acknowledge delivery only after processing succeeds.
Deliveries may repeat; use event IDs to deduplicate processing.

`SumUpAsyncClient.eventsHandler` accepts callbacks returning a `CompletionStage<Void>`.
Call `handleAsync` and wait for its future to complete before acknowledging delivery.
Use `event.fetchObjectAsync()` for asynchronous resource fetches.

Notifications wrap the generated `Event` model, available through `event.payload()`. Compare `event.type()` with constants such as `EventType.MEMBERS_UPDATED`; `event.object()` returns the generated `EventObject` reference. Unknown event and resource type names remain available through `getValue()`.

For manual dispatch, use `client.parseEventNotification(rawBody, signatureHeader, secret)`
and match the notification type. Unknown event types remain available as `EventNotification`.
Resource fetches require an HTTP client with redirects disabled (the default).
`fetchObject` retrieves the resource's current state; deleted resources may return an API error.

See the [standalone HTTP-server example](examples/events) for a complete receiver.

## Examples

- [examples/events](examples/events) – receives signed events using the JDK HTTP server.
- `examples/basic` – lists recent checkouts to verify that your API token works.
- `examples/card-reader-checkout` – lists paired readers and creates a €10 checkout on the first available device.

To run the card reader example locally:

```bash
export SUMUP_API_KEY="your_api_key"
export SUMUP_MERCHANT_CODE="your_merchant_code"
# Optional: pick a concrete reader instead of taking the first
# export SUMUP_READER_ID="your_reader_id"
./gradlew :examples:card-reader-checkout:run
```

For development instructions, see [Contributing](CONTRIBUTING.md).

[docs-badge]: https://img.shields.io/badge/SumUp-documentation-white.svg?logo=data:image/svg+xml;base64,PHN2ZyB3aWR0aD0iMjQiIGhlaWdodD0iMjQiIHZpZXdCb3g9IjAgMCAyNCAyNCIgZmlsbD0ibm9uZSIgY29sb3I9IndoaXRlIiB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciPgogICAgPHBhdGggZD0iTTIyLjI5IDBIMS43Qy43NyAwIDAgLjc3IDAgMS43MVYyMi4zYzAgLjkzLjc3IDEuNyAxLjcxIDEuN0gyMi4zYy45NCAwIDEuNzEtLjc3IDEuNzEtMS43MVYxLjdDMjQgLjc3IDIzLjIzIDAgMjIuMjkgMFptLTcuMjIgMTguMDdhNS42MiA1LjYyIDAgMCAxLTcuNjguMjQuMzYuMzYgMCAwIDEtLjAxLS40OWw3LjQ0LTcuNDRhLjM1LjM1IDAgMCAxIC40OSAwIDUuNiA1LjYgMCAwIDEtLjI0IDcuNjlabTEuNTUtMTEuOS03LjQ0IDcuNDVhLjM1LjM1IDAgMCAxLS41IDAgNS42MSA1LjYxIDAgMCAxIDcuOS03Ljk2bC4wMy4wM2MuMTMuMTMuMTQuMzUuMDEuNDlaIiBmaWxsPSJjdXJyZW50Q29sb3IiLz4KPC9zdmc+
