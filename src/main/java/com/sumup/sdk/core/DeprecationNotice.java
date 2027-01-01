package com.sumup.sdk.core;

import java.net.http.HttpHeaders;
import java.time.DateTimeException;
import java.time.Instant;
import java.time.format.DateTimeFormatter;
import java.util.regex.Pattern;

/** Dates and links advertised by an API operation. Missing fields are null. */
record DeprecationNotice(
    Instant deprecatedAt, Instant sunsetAt, String successorVersion, String documentation) {
  private static final Pattern LINK =
      Pattern.compile("<([^<>\\s]+)>\\s*;\\s*rel=\"(successor-version|deprecation)\"");

  static DeprecationNotice from(HttpHeaders headers) {
    Instant deprecatedAt =
        headers.firstValue("Deprecation").map(DeprecationNotice::parseDate).orElse(null);
    Instant sunsetAt =
        headers.firstValue("Sunset").map(DeprecationNotice::parseSunset).orElse(null);
    if (deprecatedAt == null && sunsetAt == null) {
      return null;
    }
    String successor = null;
    String documentation = null;
    for (String link : headers.allValues("Link")) {
      var match = LINK.matcher(link);
      while (match.find()) {
        if (match.group(2).equals("deprecation")) {
          documentation = match.group(1);
        } else {
          successor = match.group(1);
        }
      }
    }
    return new DeprecationNotice(deprecatedAt, sunsetAt, successor, documentation);
  }

  String message() {
    var message = new StringBuilder("SumUp API deprecation notice.");
    if (deprecatedAt != null) {
      message.append(" Deprecated as of ").append(deprecatedAt).append('.');
    }
    if (sunsetAt != null) {
      message.append(" Scheduled for removal on ").append(sunsetAt).append('.');
    }
    if (successorVersion != null) {
      message.append(" Use ").append(successorVersion).append(" instead.");
    }
    if (documentation != null) {
      message.append(" See ").append(documentation);
    }
    return message.toString();
  }

  private static Instant parseDate(String value) {
    return value.matches("@-?[0-9]{1,15}")
        ? Instant.ofEpochSecond(Long.parseLong(value.substring(1)))
        : null;
  }

  private static Instant parseSunset(String value) {
    try {
      return DateTimeFormatter.RFC_1123_DATE_TIME.parse(value, Instant::from);
    } catch (DateTimeException ignored) {
      return null;
    }
  }
}
