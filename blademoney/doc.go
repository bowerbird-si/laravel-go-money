// Package blademoney provides optional Goblade template directives, components,
// and view helpers for github.com/bowerbird-si/laravel-go-money.
//
// It ports Akaunting\Money's @money and @currency Blade directives, <x-money>
// and <x-currency> Blade components, and money() / currency() template helpers
// on top of github.com/bowerbird-si/goblade.
//
// Directives and components always HTML-escape their rendered output. The
// shared money() and currency() helpers return plain Go strings that Blade
// escapes when used in standard {{ ... }} echoes; do not emit them through raw
// {!! ... !!} echoes when custom currency metadata may be untrusted.
//
// Community package, not affiliated with Laravel.
package blademoney
