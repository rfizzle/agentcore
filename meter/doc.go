// Package meter is session spend accounting. Every request an app makes (the
// agent's own rounds, any classifier it runs, the session summary, each
// sub-agent's turns) is a call to a provider, so the provider is the one thing
// a feature cannot route around. The gate wraps a provider and attributes what
// passes through it to an origin; the ledger behind the gate adds it up.
//
// A request is priced by the tier its own prompt falls in: one that reaches a
// model's long-context threshold is billed whole at the long rates, so the
// ledger adds up what each request was billed and never re-prices a total.
// Entry and Totals count those requests in LongContext, out of Requests. A
// model the table has no price for is counted in tokens and never priced;
// what was recorded is not re-costed.
//
// The alternative, and what this replaces, is each feature remembering to
// report what it spent. That works until it doesn't: a feature added later
// counts nothing, and nothing fails — the session simply under-reports, which
// is the one kind of wrong a spend meter must never be.
package meter
