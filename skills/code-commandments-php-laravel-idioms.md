---
name: code-commandments-php-laravel-idioms
description: "Read for PHP work or a Code Commandments finding involving Laravel idioms — typed access, injected deps, behaviour on the model."
---

# Laravel idioms — typed access, injected deps, behaviour on the model

## `facade-call`

Applies when the project uses `illuminate/support`.

Laravel facade call (`Cache::`, `Log::`, `Mail::` …)

Inject the dependency; never call a Laravel facade (`Cache::`, `Log::`, `Mail::`) inside a class.

## `model-throws-outside-assert`

Applies when the project uses `illuminate/support`.

A model method that throws without being an assert method

A model throws only inside a method named assert<What>, which its other methods call.
