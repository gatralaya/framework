---
title: Licensing and commercial use
description: Understand Gatra Framework's AGPLv3 and commercial licensing options through practical scenarios.
section: Guides
order: 11
---

> **Pricing status: draft for the project owner's review.** The figures on this
> page are an initial proposal, not official prices or a binding license offer.
> Commercial rights and fees must be confirmed in a written agreement.

## License options

Gatra Framework is available under the GNU Affero General Public License v3
(AGPLv3) or a separate commercial license. Use AGPLv3 if you can meet its
terms. Contact the copyright holder to discuss a commercial license if you
need rights not granted by AGPLv3, such as closed-source distribution,
white-label, or OEM rights.

This summary explains common scenarios. For AGPLv3 use, follow the
[LICENSE](https://github.com/gatralaya/framework/blob/main/LICENSE).
[COMMERCIAL-LICENSE.md](https://github.com/gatralaya/framework/blob/main/COMMERCIAL-LICENSE.md)
describes the general commercial licensing framework; it is not a complete
agreement for an individual customer. Commercial rights apply only when
expressly granted in a written agreement between the parties.

A commercial license can cover only parts of Gatra whose rights the licensor
owns or may lawfully sublicense. Dependencies and third-party components or
assets remain subject to their respective licenses. Contributions for which
rights were not validly granted are not automatically covered. Gatra's dual
licensing does not change rights to those components or contributions.

[CLA.md](https://github.com/gatralaya/framework/blob/main/CLA.md) governs
rights granted for contributions covered by a contributor's agreement, not a
cloner's license to use Gatra or rights to third-party components. This is not
legal advice.

In this summary, *Corresponding Source* means the source code needed to
generate, install, run (for an executable work), and modify the object code,
including scripts to control those activities, subject to the limits and
exceptions in AGPLv3 section 1. It does not necessarily mean only the
application's main repository.

## Examples under AGPLv3

| Scenario | Summary |
| --- | --- |
| Running it locally for yourself | Running Gatra for personal use, without distributing copies or providing a modified version over a network, does not by itself require publishing the source. |
| Running an unmodified copy over a network | Network access to an unmodified copy does not by itself trigger section 13's additional obligations, which address modified versions that support network interaction. Other AGPLv3 obligations may still apply, for example when copies are distributed. |
| Modifying it and using it over a network | If a modified version supports network interaction and users interact with it remotely, section 13 requires the version to offer Corresponding Source to those users at no charge. The source does not automatically have to be announced to the entire public. |
| Selling a copy of a modified application | AGPLv3 permits selling copies. When distributing a modified version, you must meet AGPLv3 requirements, including licensing and change notices, and providing Corresponding Source by a method allowed by the license. Recipients receive AGPLv3 rights to use, modify, and redistribute the covered work. |

Example: A modifies Gatra and sells an application binary to B under AGPLv3.
A may charge for it, but must provide Corresponding Source for the version
delivered to B. A does not have to upload it to the internet for everyone to
access; however, B receives AGPLv3 rights to redistribute it.

A later commercial license may grant additional or alternative permission
only for rights controlled by the licensor. It does not retroactively remove
AGPLv3 rights already granted to recipients for copies lawfully obtained under
AGPLv3.

## When to discuss a commercial license

A commercial license may be appropriate if you want to distribute a
closed-source version, operate a closed-source SaaS, or sell the application
as a white-label/OEM product without following the AGPLv3 obligations related
to that use. The agreement must clearly grant the rights you need, such as
distribution, rebranding, and licensing to customers.

Example: A wants to sell a modified version to B without providing source to
B. The AGPLv3 route does not permit keeping Corresponding Source secret from a
recipient of that copy. A needs a written commercial license that permits
closed-source distribution and covers the planned sales.

For a hosted service, the commercial license should cover running Gatra as a
closed-source SaaS. Without such a license, if a modified version is offered
over a network under AGPLv3, section 13 requires Corresponding Source to be
offered to users interacting with the service.

## Operating a cloud service with modifications

You may charge a subscription for a cloud service that uses Gatra. AGPLv3
does not require the service or hosting to be free. If a modified version of
Gatra is used over a network, section 13 requires Corresponding Source to be
offered at no charge to users interacting with the service. It can be offered
to service users without being announced to the entire public; users still
receive AGPLv3 rights to redistribute it.

If you clone Gatra and integrate an additional module from a private repository
into the same binary, the separate repository does not automatically separate
its license. Gatra is a modular monolith: its modules are combined into one
process and one binary ([Gatra's architecture](introduction)). Combining code
into one binary or process may be a relevant fact, but it is not the sole test
for AGPLv3 scope. The analysis also depends on the relationship and use of the
code, how it is integrated or combined, interfaces, technical dependencies,
and other implementation facts. If the additional code is part of a work
covered by AGPLv3, the Corresponding Source offer may include that code. Do
not rely on repository or process separation alone as a guarantee that
additional code is outside AGPLv3's scope.

Conversely, an additional service that is genuinely independent, runs in a
separate process, does not use or combine Gatra code, and communicates through
an API is generally not automatically covered by Gatra's AGPLv3. A separate
process or API alone is not an automatic legal conclusion either; review the
actual technical relationship and implementation facts.

If you want Gatra modifications or additional code combined with Gatra to
remain closed, discuss a commercial license before launching the service.
Ensure the agreement covers closed-source SaaS and the modification rights you
need. Review the actual architecture and code; process separation may affect
the analysis but is not a legal guarantee.

## Community vs. Commercial Internal limits

**A business does not automatically owe IDR 18 million just because it uses
Gatra.** Community (AGPLv3) is free for individuals and businesses, including
paid services, as long as AGPLv3 obligations are met. The IDR 18 million is
only a proposal for an organization that chooses a commercial license so one
internal product can remain closed-source under the agreement.

### Why choose a paid license?

You **do not have to pay** if you are willing to use Gatra under AGPLv3.
Commercial Internal is an optional choice for an organization that wants
covered Gatra source to remain closed and does not want to offer modified
source to network users or grant AGPLv3 rights to recipients of copies. What
the fee buys is that license permission, not access to additional features.

The IDR 18 million/year is still a proposal. Under this proposal, it **does
not include support, an SLA, implementation, or additional features**. Those
would need to be offered and priced separately if available. If AGPLv3
obligations are acceptable, Community remains available with no license fee.

| | Community (AGPLv3) | Commercial Internal (proposed) |
| --- | --- | --- |
| Gatra license fee | IDR 0; hosting, support, or services may still be paid. | IDR 18 million/year only if the organization chooses and signs this commercial license; it is not an automatic fee for using Gatra. Price is not official. |
| Who may use it | Not limited to one organization or internal use; may be used for customer products/services if AGPLv3 requirements are met. | One legal entity, one product, for that organization's employees/members. Does not include external customer access or resale. |
| Source | For a modified version accessed over a network, offer Corresponding Source to users interacting with it; when distributing copies, meet AGPLv3 distribution requirements. Source need not be announced to the entire public, but recipients receive AGPLv3 rights. | Proposed right: covered Gatra source may remain closed under the commercial agreement. The agreement must state this right explicitly. |
| User limits | No seat or organization cap in this pricing proposal. | Internal users are not counted per seat; the limit is one organization and one product. |

So, an organization that is willing to comply with AGPLv3 can use Community
without paying a Gatra license fee. IDR 18 million is not a per-use or per-
employee charge; it is a proposed price for an organization that voluntarily
chooses the commercial route to keep covered source closed. No additional
features are promised in this proposal. External customer access is not
included in Commercial Internal.

## Proposed pricing structure

The prices below are an **initial proposal for review**, not an official price
list. This is a proposal for commercial Gatra rights; the license does not
automatically cover third-party components or code the licensor does not own.

| Package | For | Proposed scope limit | Who pays | Proposed price |
| --- | --- | --- | --- | ---: |
| Community (AGPLv3) | A cloner who accepts AGPLv3 obligations. | No organization or user cap in this pricing proposal. Rights and obligations remain those of AGPLv3. | No license fee is due to the Gatra copyright holder. | Free |
| Commercial Internal (optional) | One organization that wants one internal application to remain closed-source. | One legal entity and one product for its employees/members; no external customers or resale. | Payable only if the organization chooses and signs the commercial license; it is not an automatic fee for using Gatra. | IDR 18 million/year |
| Commercial Resale/OEM | A vendor delivering a closed-source application copy for customer installation. | One branded product and up to five customer legal entities; end users are not counted per seat. Distribution, white-label, and customer sublicensing rights must be written into the contract. | The vendor/licensee pays; the contract defines customer rights. | From IDR 36 million/year |
| Commercial SaaS | A vendor hosting a closed-source application and selling web access without delivering binaries to customers. | One hosted product and up to 25 customer organizations/tenants; end users are not counted per seat. Does not include on-premise installation or binary resale rights. | The service provider pays the annual license. | From IDR 60 million/year |
| Enterprise | An organization needing more than one product, more than 25 customer organizations, special on-premise distribution, or custom contract/support terms. | Scope, limits, distribution rights, and support are set individually in the contract. | The organization/vendor named as licensee in the contract. | From IDR 120 million/year; custom quote |

In this proposal, a **product** means one branded application/service built
from one Gatra codebase. Staging and production environments for the same
product do not count as separate products. A **customer organization** means
one customer legal entity; its employees or accounts do not count as separate
organizations.

In short: choose Community if you accept AGPLv3; Commercial Internal for a
closed-source application used only by your own organization; Resale/OEM to
deliver a closed-source application for customer installation; and Commercial
SaaS when customers access a closed-source application you host. Commercial
fees are paid by the organization/vendor named as licensee, not by each
application user.

### Terms to define in an offer and agreement

The table above does not establish complete rights for a licensee or its
customers. Before making an offer, a written agreement should specify at
least:

- **Commercial Internal:** whether remote employee access and branch-office
  deployments are included, and how affiliates, subsidiaries, contractors,
  and vendors are treated. Do not assume they are included unless stated.
- **Resale/OEM:** customer usage rights; whether source or only binaries are
  provided; modification and maintenance by another vendor; installation
  transfers; updates; and how the five-entity limit is counted when a customer
  changes or is acquired.
- **SaaS:** the definition and counting of a tenant; whether one legal entity
  may have multiple tenants or one tenant may be shared by multiple legal
  entities; and whether API access, white-label, resellers, affiliates, or
  subsidiaries are included.
- **Price and term:** offer effective date and validity, taxes, payment
  schedule, annual period, renewal, proration, deployment/customer limits,
  over-limit charges, support, updates, and rights after the agreement ends.

The figures on this page are not a basis for an invoice or payment obligation
unless an offer and agreement specify the price and its terms. Commercial
limits and rights are not granted by this table alone.

## Requesting a commercial license

To discuss a commercial license, support, or a custom integration, contact
[commercial@gatralaya.com](mailto:commercial@gatralaya.com). Describe whether you plan to
use Gatra internally, distribute an application to customers, or operate a
SaaS, and whether the source must remain closed.
