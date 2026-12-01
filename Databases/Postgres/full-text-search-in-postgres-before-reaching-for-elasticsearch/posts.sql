INSERT INTO posts (slug, title, body) VALUES
($t$comparing-vapt-runs-to-catch-security-regressions$t$, $t$Comparing VAPT runs to catch security regressions$t$, $t$When we started doing security assessments on our own stack, I treated each run as a fresh checklist. Run the checks. List the findings. Fix what we can. Done.

That worked for a while. Then on third or fourth run I noticed something I had already fixed was back in the report, and I only spotted it because I happened to remember the old one. Nothing in the process would have told me. So the useful part was never in one report. It was in the gap between two of them.

A finding that was fixed and then comes back is worse than one that was never fixed. It means whatever we did to fix it isn't holding, and it'll probably break again.

## How fixes come undone

Nobody has to do anything wrong on purpose for this to happen. It's usually someone in a hurry.

- CORS gets fixed on the main API. A month later a new service goes in with the framework default, which allows every origin.
- Secrets move to Secrets Manager, and then a new third party integration shows up with its client secret in a plain environment variable because that was quicker.
- Image scanning is on for every ECR repository, until someone creates one by hand outside Terraform.
- A dependency upgrade gets merged on a branch and reported as fixed. The branch never ships.
- A cleanup script.

That last one deserves a line of its own. A script that removes most of the bad resources, but misses a few, and the finding gets closed anyway. I've seen this more than once.

A checklist catches all of these eventually, the comparison catches them on the very next run, and it also tells you the thing came back, which changes how you deal with it.

## Keeping findings in the same format every time

You can only compare runs if every run writes findings down the same way. I keep one CSV per run (a sheet in a workbook works too), named with the date the run happened. I never overwrite an old one.

 

Every file has the same columns.

 

IDs never change and never get reused. If a new problem looks a lot like an old one, it still gets the next free ID. I broke this rule once early on, reused an ID for something "basically the same", and the diff got very confused about what had been fixed.

Status is one of four values: OPEN, PARTIAL, FIXED IN CODE or RESOLVED. FIXED IN CODE means it's merged but nobody has checked it in production yet. We'd been marking those as resolved, and that is exactly how the branch that never shipped slips through.

And resolved findings stay in the file. If you delete the row when it's fixed, you can't tell when it comes back.

## Diffing two runs

With the files in that shape, the comparison is a small python script.

 

Run it with the old file first and the new one second.

 

I paste the output straight into the top of new report as a "delta since last run" section. It's the first thing anyone reads, and honestly it's often the only thing.

## Regressions go to the top

It doesn't matter what the original severity was. A medium finding that came back goes above a new high one, at least for a conversation. It came back because the fix depended on someone remembering, and people forget.

So the fix for a regression is rarely the original fix again. You need something that makes it stick. For secrets, we added a CI check that fails the build when a secret-looking name turns up in a plain environment block. For scanning and encryption, the fix was getting the resource into Terraform so the setting can't be skipped. CORS and security headers went into the shared service template, so a new service starts with them on.

None of that is clever. It just takes the remembering out of it.

## How often to run it

There's no magic number. The gap between runs is how long a regression can sit there unnoticed, so pick a gap you're comfortable with. We do a routine run every two to four weeks, plus one after any big change (a new service, a new environment, IAM changes) and one before a customer security review or an audit.

The hard part is keeping each run cheap. If a run eats two days of someone's time, it gets skipped the first week there's a release to ship. I know because ours did. So every check is a command in a runbook, the output format is fixed and the diff is a script. A routine run is now an afternoon, and most of that is reading the delta and arguing about what to fix first.

One more thing that bit me. Have the same person, or the same script, do the run each time. The first time two of us ran "the same checks", half the diff were just different wording for the same finding. If more than one person runs it, agree on the IDs and titles once and stick to them.

## Don't only look for old things

The diff only knows about findings you've already recorded. Every run should also look at what changed since last time: new services, new IAM users and access keys, new security group rules, new dependencies, new public endpoints, and any drift between Terraform and the account. If something wasn't in the last report, look at it properly.

After a few runs you end up with a history of every finding, when it was fixed and whether it stayed fixed. When an auditor asks for your remediation trail, you just send them the folder.
$t$),
($t$deregistering-an-ecs-task-definition-does-not-delete-it$t$, $t$Deregistering an ECS task definition does not delete it$t$, $t$This is one of the more serious things you can find in an AWS security review, and it sits in plain sight in the ECS console.

When a service is new, it is common to pass the database password or a third party API key through the `environment` block of the ECS task definition. It works, so it stays. Later the team moves everything to Secrets Manager and considers the problem solved. It is not. ECS keeps every revision of a task definition, and the old revisions still have the values in plaintext.

## Who can read a task definition

Anyone with `ecs:DescribeTaskDefinition` can read every environment variable of every revision. That permission is part of the AWS managed `ReadOnlyAccess` and `ViewOnlyAccess` policies, and of most CI deploy roles. So a read-only user, a monitoring tool or a leaked CI key can quietly read your production secrets.

You can check what any revision contains with:

 

## Finding the affected revisions

The console only shows active revisions by default, so it is easy to miss old ones. Let us list every family and every revision, active and inactive, and look for variable names that look like secrets:

 

This prints only the variable names, not the values, so it is safe to paste into a ticket. Note that `--family-prefix` matches on prefix, so `backend` will also return `backend-sit` revisions. That is fine here since we want everything anyway.

On an account that has been running for a couple of years, do not be surprised if this returns hundreds of revisions.

## Deregister is not delete

The obvious fix is to deregister the old revisions. But deregistering only marks a revision as `INACTIVE`. It still exists and `describe-task-definition` still returns the full definition, including the environment block.

To actually remove them, ECS has a separate delete call. It only works on revisions that are already inactive, and takes up to 10 at a time:

 

After the delete, the revision goes to `DELETE_IN_PROGRESS` and disappears some time later. It can take days. You can check on them with:

 

## Checking who already read them

Before deciding how urgent this is, it helps to know who has been calling `DescribeTaskDefinition`. CloudTrail records read-only management events too, and the event history keeps the last 90 days even if you have not set up a trail:

 

On Linux, use `date -u -d '90 days ago' +%Y-%m-%dT%H:%M:%SZ` instead of the `-v-90d` form, which is the macOS syntax.

Most of the calls will come from your deploy pipeline and from the ECS console when someone opens a service. What you are looking for is anything you do not recognise: an IAM user nobody uses anymore, an access key belonging to a third party tool, or calls from a role at odd hours. If you find one, treat every credential in those task definitions as leaked and rotate it first, before any of the cleanup below.

Even if the list looks clean, rotate anyway. 90 days is a short window and the revisions may have been there for years.

## The order matters

Deleting the revisions is the last step, not the first. Assume the values were already read by someone. The order I follow is:

1. **Rotate every exposed credential.** New database password, new API keys. This is the step that actually removes the risk.
2. **Move the values to Secrets Manager or SSM Parameter Store** and reference them from the task definition, so the new revision has no plaintext.
3. **Deploy the new revision** and confirm the service is healthy.
4. **Deregister and delete** all the old revisions.
5. **Run the search again** a few days later, after the deletes have finished.

The `secrets` block looks like this. ECS reads the value at task start using the execution role, and the value never appears in the task definition:

 

The execution role needs `secretsmanager:GetSecretValue` on that secret. Scope it to the secrets of that one service and environment, not `*`.

## Check the full range

A common mistake is to delete a range of revisions per family, say the last fifty, and mark the job done. The oldest revisions are usually the ones that had secrets before anyone knew better, and they are exactly the ones outside that range.

So do not delete by a range you picked by looking at the console. Use the output of the search, and run the search again after cleanup. If it returns nothing, you are done.

## Stopping it from coming back

The other way this goes wrong is a new environment variable. Someone adds an integration in a hurry and puts the client secret straight into `environment`, and you are back to square one.

If your task definitions are in Terraform, a simple check in CI catches most of it:

 

It is crude and will have false positives, but a false positive costs one look. A real one costs a credential rotation.

There we have it. If you have ever put a secret in a task definition, go and run that search now.
$t$),
($t$finding-vulnerable-dependencies-in-golang-using-govulncheck$t$, $t$Finding vulnerable dependencies in golang using govulncheck$t$, $t$Every Go service pulls in a fair number of modules, and the standard library itself gets security fixes in almost every patch release. Tools like Dependabot will tell you a module has a CVE, but not whether your code ever calls the vulnerable function. So you end up with a long list and no idea what to fix first.

govulncheck is the official tool from the Go team for this. It checks your code against the Go vulnerability database and, more importantly, uses call graph analysis to report only the vulnerabilities your code can actually reach.

## Installing govulncheck

 

Make sure `$GOPATH/bin` is in your PATH, otherwise the command will not be found.

## Scanning the source

From the root of your module, run:

 

The output is split into two parts. The first part lists vulnerabilities in symbols that your code calls, with the full call stack:

 

The second part says something like "your code imports N packages and requires M modules with vulnerabilities, but does not appear to call them". Those are good to clean up, but the reachable ones go first. The trace tells you exactly which line of your code leads to the vulnerable function, which makes it easy to judge how bad it is.

Fixing a module is usually just an upgrade:

 

## Standard library vulnerabilities

Some of the findings will not be in any module but in the standard library itself, like `net/http` or `html/template`. These are fixed by building with a newer Go version, not by `go get`.

This is where I got caught. I upgraded Go on my laptop, ran govulncheck, and it reported zero reachable vulnerabilities. Two weeks later the next scan showed eight reachable standard library advisories again. Nothing in the code had changed.

The reason was the `go` line in `go.mod`. The CI pipeline builds with the version written in `go.mod`, not whatever I have installed locally. My laptop was on the newer patch release, the production binary was not.

 

The fix is to bump the version in `go.mod` itself, commit it and redeploy:

 

## Scan the binary you ship

To avoid that confusion, I now scan the actual binary that gets deployed instead of the source. govulncheck has a binary mode for this:

 

The binary contains the Go version it was built with and the exact module versions, so what you scan is what is running. You can confirm the version with:

 

If you build inside Docker, copy the binary out of the image and scan that. Binary mode cannot show the full call trace like source mode does, but it is the honest answer to "is production affected".

## Getting the output as JSON

The text output is good for reading, but when you are tracking findings across runs you want something a script can use. govulncheck can print JSON:

 

The file is a stream of JSON objects, not a single document. The ones you care about have a `finding` key, with the vulnerability ID in `osv` and the call path in `trace`. To get the unique IDs that your code actually reaches:

 

The `function` check matters. govulncheck also emits findings at the module and package level, where your code only imports the vulnerable package. Those have no function in the first frame of the trace. Filtering on it gives you the same list as the first part of the text output.

I save this list with the date next to the rest of the findings from the run. When the next run has an ID that was not there before, it is either a new advisory or something changed in our code. Either way it is worth a look before the next release.

If you want more detail in the text output instead, `-show verbose` prints the progress and every finding at every level:

 

## Running it in CI

I run govulncheck in the pipeline right after the build step, against the same binary that goes into the image:

 

govulncheck exits with a non-zero code when it finds reachable vulnerabilities, so the job fails. You might not want to block deploys on day one if there is a backlog. In that case run it on a schedule first, clear the list, and then make it blocking.

## Fixed in code is not fixed

One more thing I learned from tracking these across runs. "Fixed in code" and "fixed in production" are different states. An upgrade sitting on a branch, or merged but not deployed, protects nobody. When I record findings now, I keep them as "fixed in code" until the new binary is scanned in production, and only then mark them resolved.

That's all there is to it. govulncheck is fast, the output is short and every line in it is something you can act on.
$t$),
($t$running-a-safe-vapt-on-your-aws-account-using-aws-cli$t$, $t$Running a safe VAPT on your AWS account using AWS CLI$t$, $t$VAPT stands for Vulnerability Assessment and Penetration Testing. Most small teams treat it as something an outside firm does once a year before a customer audit. But a big part of the assessment is just looking at how your AWS account is configured, and you can do that yourself with the AWS CLI in an afternoon.

In this blog we will look at the read-only checks I run against our production account, what each one is looking for and how to keep the whole thing safe. Nothing here changes any resource. Every command is a describe, list or get call.

## Rules of engagement

Before running anything, write down what you are allowed to do. Even when it is your own account, this matters. A script that "just checks" an endpoint can very easily become a script that fuzzes it.

This is what I keep at the top of the runbook:

- Production is in scope, but only for read-only AWS calls, static code analysis and non-destructive HTTP requests (headers, TLS and CORS).
- No exploitation, no fuzzing, no load testing and no authenticated attack traffic.
- Active testing (DAST, proof of concepts) is a separate engagement and runs only against stage, which has its own database.
- The output lists your weaknesses. Keep it out of git and share it only with people who will fix things.

The last point is easy to forget. A VAPT report is basically a map for an attacker.

## Setting up

Use a dedicated IAM user or role for this. The AWS managed policy `SecurityAudit` is a good fit since it gives read access to configuration without access to data.

 

Always run `get-caller-identity` first. It is very easy to run the whole checklist against the wrong account.

## Audit logging

If something goes wrong, the first question is "who did this". Without CloudTrail there is no answer.

 

An empty list is a finding. You want at least one multi-region trail writing to a bucket that application roles cannot delete from.

## Vulnerability scanning

AWS can scan your container images and instances for known CVEs, but only if you turn it on.

 

Inspector being `DISABLED` or any repository with `scanOnPush` set to false is a finding. Check this every run. When someone adds a new repository by hand, it will usually not have scanning on.

## WAF on the load balancer

 

No web ACL is a finding. If there is one, look at the rule actions as well. Managed rule groups are often added in `Count` mode to avoid breaking things, and then nobody comes back to switch them to `Block`. A WAF in count mode only gives you logs.

## IAM and least privilege

This is where most of the serious findings come from. Start with what your task roles can do.

 

Look for managed policies like `AmazonS3FullAccess` attached to a task role. That gives every container read, write and delete on every bucket in the account. Scope it down to the buckets and actions the service actually uses.

Also check whether one execution role is shared by all services and environments. If the same role pulls secrets for prod and for stage, then a stage container can read prod secrets.

Next, check MFA and old access keys using the credential report.

 

This gives you, per user, whether a password is enabled, whether MFA is active and when each access key was last rotated and used. Console users without MFA and access keys that have not been used in months are both findings. A key that nobody uses can just be deleted.

## Storage

 

A bucket without a public access block is not necessarily public. But it means a single bad bucket policy can make it public. If a bucket genuinely needs public objects (like email images), keep those in a separate bucket or behind CloudFront, and block public access on everything else.

## Databases

 

Unencrypted storage, `PubliclyAccessible` set to true, or zero backup retention are findings. Pending maintenance actions often include security patches, so do not let them pile up.

## Network exposure

 

Go through each group in the output. Ports 80 and 443 open to the world on a load balancer are fine. Anything else open to `0.0.0.0/0`, especially 22 or a database port, needs a very good reason. I wrote about scripting this check in golang a while back in [Finding all vulnerable security groups using golang](https://fenixara.com/finding-all-vulnerable-security-groups-using-golang/).

## Live HTTP checks

These are plain requests, the same as any browser would make.

 

From the headers check for:

- `Strict-Transport-Security`, `X-Content-Type-Options`, `X-Frame-Options` (or a `frame-ancestors` CSP). Missing ones are findings.
- `Access-Control-Allow-Origin: *` on an authenticated API, or the API echoing back whatever origin you send. Both are findings.
- Port 80 should redirect to 443.

## Recording the results

For every finding write down an ID, a title, the severity, the evidence (the command and its output) and the next action. Severity should depend on the blast radius. Anything that can expose customer data or reaches the whole account goes to the top.

Keep one file per run with the date in the name, and do not overwrite older runs. The history is the most useful part, which I will cover in a separate post on comparing runs.

That's it. None of this replaces a proper pentest, but it will find the embarrassing things first, and those are usually the ones that get exploited.
$t$),
($t$storing-auth-tokens-securely-in-a-flutter-app-on-android$t$, $t$Storing auth tokens securely in a Flutter app on Android$t$, $t$When we ran a security review on our Flutter app, the app code itself was mostly fine. The problems were all around how the login token was handled on Android. Four small things, each easy to fix once you know about it.

## 1. Token stored in SharedPreferences

The token was saved with the `shared_preferences` package, because that is what most tutorials use. On Android, that plugin writes a plain XML file:

 

The file is private to the app, but it is not encrypted. On a rooted phone, or through a backup (see point 3), anyone can open it and read the bearer token. With that token they are logged in as the user.

The fix is `flutter_secure_storage`. On Android it encrypts values with a key kept in the Android Keystore, and on iOS it uses the Keychain.

 

I put all token access behind one small class, so nothing else in the app touches storage directly:

 

Call `migrateFromPrefs()` once on app start, before anything reads the token. Without the migration, every existing user gets logged out after the update. That is not the end of the world, but it is an annoying way to ship a security fix.

## 2. Token written to the device logs

Our HTTP client had a logging interceptor that printed request headers, including `Authorization: Bearer ...`. It was meant for debugging but was also on in release builds.

On Android, other apps cannot read your logs on recent versions, but anything connected over adb can, and logs end up in bug reports that users send. Guard the logging with `kDebugMode` and never log headers:

 

Also search the code for any `print` or `debugPrint` that includes the word token. We had one in the login flow that printed the whole response.

 

## 3. allowBackup left at the default

If `android:allowBackup` is not set in the manifest, it defaults to `true`. That means the app data, including shared preferences and databases, can be pulled out through backups.

Set it explicitly in `android/app/src/main/AndroidManifest.xml`:

 

On Android 12 and above, `allowBackup="false"` does not stop device to device transfers when someone moves to a new phone. If that matters for your app, also add `android:dataExtractionRules` pointing to a rules file that excludes your data. For us, logging in again on a new phone was the right behaviour anyway.

## 4. No network security config

Since Android 9, cleartext HTTP is blocked by default for apps that target recent SDKs, so this was not an open hole. But making it explicit means nobody can turn it back on by accident, and the review tools stop flagging it.

Create `android/app/src/main/res/xml/network_security_config.xml`:

 

And reference it in the manifest:

 

Certificate pinning can also go in this file. We decided against it for now. If the certificate changes and the app has the old pin, every installed copy stops working until users update. For most apps, that risk is bigger than the attack it prevents.

## Clearing the token on logout and reinstall

Once the token is in secure storage, make sure it actually goes away when it should. On logout, delete it along with anything else tied to the session:

 

There is one more case that surprised us on iOS. Keychain items survive an app uninstall. A user who deletes the app and installs it again opens it and is already logged in with the old token. On Android the Keystore entries are removed on uninstall, so this only shows up on iPhones, which makes it easy to miss in testing.

The usual fix is a flag in SharedPreferences, which is wiped on uninstall on both platforms. If the flag is missing, this is a fresh install, so clear secure storage before doing anything else:

 

Call this first in `main()`, before `migrateFromPrefs()` and before anything reads the token. The flag is not sensitive, so plain SharedPreferences is fine for it.

## What was not a problem

The review also flagged the Firebase API keys in the app bundle. These are meant to be public. They identify the Firebase project, and access is controlled by Firebase security rules and API key restrictions in the Google Cloud console, not by keeping the key secret. Check that the restrictions are in place and move on.

## Checking a release build

To confirm the changes, build a release APK and print the final manifest with `apkanalyzer`, which comes with the Android SDK command line tools:

 

Then install the build on an emulator, log in, and check that `shared_prefs` no longer has the token and that `adb logcat` shows no Authorization header.

All four fixes together were less than a day of work. The token is the one thing in the app that gives full access to a user's account, so it is worth the day.
$t$),
($t$automatic-https-and-www-redirects-for-a-ghost-blog-using-caddy$t$, $t$Automatic HTTPS and www redirects for a Ghost blog using Caddy$t$, $t$On the old server this blog had Nginx in front of Ghost and three separate acme.sh certificates, one each for `fenixara.com`, `www.fenixara.com` and `blog.fenixara.com`. A root cron job renewed them. It worked for years and I never once looked at it. When I checked this month the earliest one expired on 2026-12-10, which was one more reason to finish the move to the new server quickly.

The new server runs Caddy instead (the bigger picture is in the post on migrating a Ghost-CLI blog to Docker Compose). Caddy gets and renews certificates by itself. In this blog we will look at the Caddyfile, the Compose bits it needs and how I checked the certificates and redirects after the cutover.

## The Caddyfile

This is the whole thing, minus one `ads.txt` block that has its own post.

 

That replaced an Nginx site config, acme.sh and a cron entry.

The first block serves the apex. Because the site address is a real domain name, Caddy turns on automatic HTTPS for it: it gets a certificate from Let's Encrypt, renews it before expiry and redirects plain HTTP to HTTPS. `reverse_proxy ghost:2368` sends everything to the Ghost container by its Compose service name. Caddy also sets `X-Forwarded-For` and `X-Forwarded-Proto` on the way, so Ghost knows the request came in over HTTPS and doesn't get into a redirect loop.

The second block covers the other two names. They get their own certificates too, they have to, otherwise a browser going to `https://www.fenixara.com` would see a certificate error before it ever saw the redirect. Then `redir` sends a 301 to the apex. `{uri}` is the path plus the query string, so an old link like `https://blog.fenixara.com/some-post/?ref=x` lands on the same post on the apex.

I picked the apex as the one real hostname because Ghost's `url` was already `https://fenixara.com`. One canonical URL is better for search too, the alternate names were only ever there because of old links.

## The Compose side

Three things in the Caddy service matter.

 

Port 80 has to be open to the internet, both in Compose and in the security group. Let's Encrypt uses it for the HTTP challenge, and it's where the HTTP to HTTPS redirect happens. A common mistake is closing 80 because it's "the insecure port", and then renewals start failing a few months later. `443/udp` is for HTTP/3, which Caddy serves by default.

The `/data` mount is where the certificates and the ACME account live. Keep it on disk and back it up. If you lose it, every rebuild asks Let's Encrypt for new certificates, and Let's Encrypt only lets you get five certificates for the exact same set of names per week. Five rebuilds in an evening while debugging something else, and you are locked out for days. My `data/caddy` sits under the same folder as Ghost content and MySQL. The nightly S3 backup only takes the database and Ghost content, but the daily EBS snapshots cover the whole disk, Caddy data included.

Ghost itself has no published ports. Only Caddy can reach it.

## Why not an ALB with ACM

I did look at it. A load balancer with an ACM certificate is managed by AWS and renews itself too. But it's about $18 a month extra for a blog that runs on one small instance. Also the DNS for this domain is at GoDaddy, not Route 53, so ACM's DNS validation means adding records by hand there. For one instance, Caddy on the box was the obvious choice. If the blog ever needs two instances, I'll look again.

## Cutover and the first certificates

Caddy can only pass the HTTP challenge once the domain points at it. My cutover was moving the Elastic IP from the old instance to the new one, so DNS never changed. The moment the IP moved, requests started arriving at Caddy, and it had all three certificates in about a minute. Much less moving parts than the old acme.sh setup.

You can watch it happen in the logs.

 

And the files show up under the data mount.

 

The plan had a rehearsal step with test certificates first. I ended up not doing it and just went live, and it worked, but I wouldn't rely on that next time. For a rehearsal you can tell Caddy to use its own local CA, and test from a laptop with an `/etc/hosts` entry pointing the domain at the new server.

 

Put that global block at the top of the Caddyfile, and remove it before the real cutover. Your browser will complain about the certificate, which is expected. The other option is Let's Encrypt's staging CA through the `acme_ca` global option, which has much higher limits.

## Checking the redirects

After cutover I checked every hostname with curl. Plain HTTP on the apex first.

 

Caddy's automatic HTTP to HTTPS redirect is a 308, not a 301. That's fine, it's also permanent and it keeps the method.

Then the alternate names, with a path and a query string to make sure `{uri}` carries both.

 

And the certificate dates.

 

All three said February 2027. Caddy will renew them well before that, without a cron job and without me remembering anything.
$t$),
($t$building-oco-orders-on-zerodha-kite-with-a-python-watcher$t$, $t$Building OCO orders on Zerodha Kite with a Python watcher$t$, $t$When I enter a trade on Zerodha I want two exits sitting in the book: a stop loss below and a target above (the other way round for a short). Some brokers give you a one-cancels-other order for this. Regular Kite orders don't have it. You place two separate orders, and when one fills the other is still live.

That sounds like a small thing. It isn't. In this blog we will look at what goes wrong and the small Python watcher I wrote to fix it.

This is not investment advice. It's about order mechanics and code.

## How it bit me

Say you are long 50 shares of INFY. You place a SELL SL at 1480 and a SELL LIMIT at 1530. Price runs up, the target fills, you are flat. Good. But the SL for 50 shares is still sitting there. If price later falls back through 1480 it triggers, and now you are short 50 shares in a stock you just finished trading.

That happened six times in two days on my account, in September, on six different stocks. Each time I had placed both legs because it felt like the safe thing to do. Without something watching, both legs is actually the worst setup you can have. With something watching, it's the best.

## What the watcher has to do

I wrote down the rules first, before any code. Every few seconds it should do this.

1. Read the order book and the net position of every symbol.
2. Find exit pairs. Same symbol, same product, same transaction type, one SL or SL-M and one LIMIT.
3. If one leg filled, cancel the other.
4. If the position got smaller (a partial exit), shrink whatever is still bigger than the position.

And one rule about itself. It never places an order and never widens a stop. It only cancels and shrinks. If it has a bug, the worst case is I'm left without a stop, which I can see in the order book. It can't open something I didn't ask for.

The "same transaction type" part is how it tells exits apart without any tagging. Both exits of a long are SELL orders. Both exits of a short are BUY. An entry order sitting next to an exit points the other way, so it never gets paired.

## Talking to Kite

My script talks to the Kite Connect REST API with plain `urllib`, not the `kiteconnect` package. It only needs a handful of calls, so the standard library is enough. Every call needs two headers. The access token is the one you get after the daily login. I keep mine in a database, here it's just an env var.

 

`GET /orders` gives the day's order book. `GET /portfolio/positions` gives `net` and `day` lists, I only use `net`. Cancelling is `DELETE /orders/regular/{order_id}` and modifying is `PUT` on the same path.

Watch the list of open states. A stop that hasn't triggered yet shows up as TRIGGER PENDING, not OPEN. If you only check for OPEN you won't see a single stop.

## Finding the pairs

 

Nothing clever. Group, then pair every stop with every target in the group.

## One pass of the watcher

All cancels and modifies go through one function. That way dry run really is dry, there is no other code path that can touch an order.

 

My first idea for rule 3 was to look inside each pair for a COMPLETE leg. The trouble is the order book has the whole day in it. A target that filled at 10 in the morning is still COMPLETE at 2 in the afternoon, and it would happily pair with the stop of a brand new trade on the same stock and cancel it. So I check the position instead. When one leg fills fully on an MIS trade, the net position goes to zero, and anything still resting against a flat position is the leftover leg.

 

Two filters in step 1 are there on purpose. The symbol must have had a fill today, otherwise a flat symbol never had a position at all and its resting LIMIT is an entry waiting to fill, not a leftover exit. And it only acts on MIS. For CNC I can't tell an entry from an exit on a flat symbol, so I leave those alone. For MIS, flat plus a fill today means the trade is done and nothing should still be resting.

The partial case is the one people forget. Say I scale out half at the first target. The position is now 25 but the stop is still for 50. If price drops, that stop sells 50 and I'm short 25. So the watcher doesn't cancel the stop there, it resizes it down to 25. The PUT body sends the quantity plus the trigger price or limit price it already had, so nothing else about the order changes.

## The loop

Dry run is the default. You have to say `--apply` to touch anything.

 

It stops at 15:20 by default because that's when Zerodha starts squaring off MIS positions itself. The `try` around each sweep matters. One timeout from the API should not kill the watcher for rest of the day, it just prints and tries again in five seconds. The time check uses the machine's clock, so run it on a box set to IST.

Running it looks like this.

 

Do one `--once` dry run after placing the exits. If the output says what you expect, start it again with `--apply` and leave it running till the close.

## Things I'd watch out for

Five seconds is a gap. If the target fills and price comes all the way back through the stop inside that gap, both legs fill. On liquid stocks that's rare, on a thin stock less so. You can go lower on the interval, but Kite has rate limits on the API, so don't go silly with it.

Also, the watcher has to be running. Both legs with nothing watching is exactly the setup that caused those six reverse positions. So starting the watcher has to be part of the same habit as placing the exits, not something you remember later.

GTTs are a separate story. They're CNC only and live outside the regular order book, so this script doesn't look at them. I have a different script for those.
$t$),
($t$calculating-zerodha-intraday-and-delivery-charges-in-go$t$, $t$Calculating Zerodha intraday and delivery charges in Go$t$, $t$I have a paper trader in Go that replays a day of candles for one stock and records every fill it would have made. Each fill has a price, a quantity and a realised profit or loss. Those numbers mean nothing without costs, because on Zerodha the brokerage is the small part. STT, stamp duty, exchange fees and GST add up, and on intraday trades they eat a good chunk of a small move.

In this blog we will look at the Go function I use to estimate those charges, and a few numbers that show why it matters.

This is not investment advice, it's about the code and how the costs work.

## The rates

These are the rates in my code, written down in November 2026 from Zerodha's published charges for NSE equity. They change from time to time. Treat them as an estimate as of that date. The contract note you get after the trade is the real number, always.

- Brokerage: intraday is 0.03% of the order value or Rs 20 per executed order, whichever is lower. Delivery is zero.
- STT: intraday 0.025% on the sell side only. Delivery 0.1% on both buy and sell.
- Exchange transaction charge: 0.00297% of the value.
- SEBI fee: 0.0001% of the value.
- Stamp duty: intraday 0.003% on the buy side only. Delivery 0.015% on the buy side only.
- GST: 18% on brokerage plus exchange charges plus the SEBI fee.
- DP charge: Rs 15.93 plus 18% GST, on delivery sells.

In Go they are just constants.

 

I write the rates as fractions, not percentages. 0.03% is 0.0003. It's very easy to be off by a factor of 100 here, so check each one against the percent in a comment.

## The charges function

One order, one call. It takes whether it's a buy, whether it's intraday, and the order value (price times quantity).

 

Notice GST is not on STT or stamp duty. Only on brokerage and the two fees. That's easy to get wrong if you just do 18% of everything.

The DP charge is not in this function. It's per stock per day when shares leave your demat, not per order, so the caller adds it once on a delivery sell. In my paper trader it's added on the sell of shares bought on an earlier day.

## The same day CNC problem

There's one awkward case. When the paper trader buys in CNC (delivery), it doesn't know yet if it'll sell those shares later the same day. If it does, the exchange treats the round trip as intraday, so the buy should have been charged at intraday rates.

My fix is to charge every CNC buy at the delivery rate when it happens, then true it up if the shares get sold the same day. The true up is just the difference between the two.

 

It's negative because the intraday buy is cheaper. On the sell side, the shares bought today get charged as an intraday sell plus this refund, and the older ones get the delivery sell plus DP. When one sell covers both old and new shares, the paper trader splits the quantity into "bought today" and "bought before" and charges each part separately.

## Some numbers

Here is a `main` that puts it together. Same trade, 100 shares bought at 1500 and sold at 1505, once as intraday and once as delivery. Then a small loop that finds the break even sell price for a few sizes.

 

Put all the Go blocks above in one `main.go` and run it.

 

 

A 5 rupee move on 100 shares is 500 gross. Intraday, a fifth of it goes in charges. Delivery, more than two thirds goes, mostly to the 0.1% STT on both sides. Delivery costs are meant to be spread over a bigger move held for days, so that's not a fair fight, but it shows how much STT matters.

The break even lines are the ones that changed how I read my backtests. With 5 or 20 shares the stock has to go up about 0.11% before you're even flat. Both sizes give the same number because the brokerage is still the 0.03% part, it hasn't hit the Rs 20 cap yet. The cap only kicks in once one order is above about Rs 66,667 (20 divided by 0.0003). Past that, brokerage stops growing with size, so bigger orders need a smaller move in percent. At 500 shares the break even is about 0.04%.

Now think about a strategy that wins small, 0.1% here and 0.1% there, on small quantity. Without costs it looks like it works. With costs, every one of those wins is a small loss. That's the kind of result I don't want the paper trader showing me.

## Checking it against a contract note

The function is an estimate, so it's worth checking once against a real contract note. Pick one intraday trade, put the same price and quantity through `charges`, and compare line by line. Brokerage, STT, transaction charges, SEBI fee, stamp duty and GST are all listed separately on the note. If yours is off by a rupee or so, it's most likely rounding. If it's off by a lot, check the rate constants first. And when the rates change, update the constants and the date in the comment together, so the next person (probably me) knows how old they are.
$t$),
($t$choosing-a-strategy-per-stock-by-backtesting-in-a-go-paper-trader$t$, $t$Choosing a strategy per stock by backtesting in a Go paper trader$t$, $t$Most strategy code I see online picks one strategy and runs it on every stock. I wanted to try something else in my paper trader: let each stock pick its own strategy every morning, based on how each one did on that stock's recent history. Then paper trade only the stocks where the pick looked sane.

Before anything else. This is a post about golang code, not investment advice. The trader only does paper trades, I am not telling anyone this approach makes money, and further down there is a whole section on why a backtest winner can be pure luck.

The code started as a separate repo called `algotrader` at the end of October and now lives in my `algo-trade` repo as a job. It uses Kite Connect for candles and Postgres for storing positions.

## What happens every morning

Once a Kite access token is available (they expire daily, so I log in each morning), the engine does this for every symbol in `data/nifty50.txt`.

1. Fetch the last `BACKTEST_DAYS` of five minute candles. The default is 60 days.
2. Backtest every strategy in the panel over those candles.
3. Keep the one with the highest PnL.
4. Mark the stock tradable for the day only if that PnL is positive over at least `BACKTEST_MIN_TRADES` trades. Default 5.

The settings come from environment variables. This is the non-secret part of my `dev.env.example`.

 

The selection is saved to Postgres with every strategy's result as JSON, so a restart in the middle of the day loads the saved picks and doesn't backtest everything again. There's also a `/selections?date=` endpoint to see what got picked and why.

## The panel of strategies

There are eight. Each one is a name and a signal function.

 

Every one of them trade both ways. A signal can be long (buy first) or short (sell first and buy back). So the winner for a stock can turn out to be a short biased read of it.

There's one rule for all signal functions, written in a comment at the top of the file. A signal must fire only on the bar where the condition becomes true, like a cross or a break, never on every bar where it stays true. If `ema_crossover` returned Long for every bar where EMA9 is above EMA21, the live scan and the backtest would enter on different bars and the backtest would be testing something else.

## The backtest uses the live exit rules

This was the main design decision. The backtest sizes positions the same way the engine does, and it calls the same exit function. At most one trade per stock per day, entries only between 09:30 and 14:30, square off at 15:15.

The exits in short. Book half at +1%. After that, close the rest at +1.5% or as soon as profit falls below +1%. At -1% run a recovery check, which needs at least 30 minutes left and two of four signs (momentum turning, RSI stretched, EMA9 and EMA21 still on our side, price near VWAP). If the check fails, close. Hard stop at -1.5%.

A strategy can look great with a "hold till close" exit and terrible with these scaled exits, or the other way round. Choosing under one set of exits and trading under another would make the selection close to meaningless. That's why both paths call `exits.Evaluate`.

Inside a bar the backtest doesn't know the order prices were hit. It assumes the worst: open, then the adverse extreme, then the favourable one, then close. A bar that touched both the stop and the target is counted as a stop.

## Picking the winner

Here is the selection logic, cut out of `backtest.SelectBest` so it builds by itself. The real function first runs each strategy and then does exactly this sort.

 

The sort has three levels. Strategies with enough trades come first, no matter their PnL. Then higher PnL. Then higher win rate as a tie break.

The first level matters more than it looks. Without it, a strategy that traded twice in 60 days and got lucky both times would beat one that traded eleven times and made a small profit. Two trades is not evidence of anything, that's just luck.

A test with made up numbers shows both cases.

 

 

The second case is the one I care about most. When every strategy lost money on a stock, the code still records the least bad one, but `ok` is false and the stock is not traded that day. "Nothing worked here lately" is a perfectly good answer and the code is allowed to give it.

In the engine the result goes into a log line per symbol, something like this (numbers invented).

 

## Only paper, on purpose

The config loader refuses any other mode.

 

There is no live broker in this code at all. Fills are simulated at the last traded price. I still wanted the check, because the worst outcome is setting `TRADE_MODE=live`, seeing it start without complaint and believing real orders were going out. An error at startup is much better than a misleading label.

The paper window is also limited. It starts on the first trading day and lasts `PAPER_MONTHS`, one by default. After that no new positions open. The PnL endpoints report gross numbers, before brokerage and taxes, which on intraday trades of this size is not small.

## Why the backtest winner can be meaningless

This is the important part, and I would rather over explain it.

Picking the best of eight strategies on the same 60 days you measured them on is a textbook way to overfit. If all eight had zero real edge, one of them would still come out on top just by noise, and on most stocks the top one would show a profit. The more strategies you add to the panel, the better the best one looks, and the less that means. And the rule of five trades helps a bit. It does not fix this.

Some other biases sit in this setup too.

- The universe is today's NIFTY 50. Stocks that dropped out of the index are not in the list, so history looks kinder than it was.
- Gross PnL ignores charges and slippage. A strategy with lots of small wins can flip to a loss once you add them.
- The fills in the backtest are at the exact target or stop level. Real limit orders don't always fill there.
- 60 days is one market mood. A trend following strategy that won in a trending month will look awful when things go sideways.

The honest test is forward. Pick for today using only data up to yesterday, then see how today goes, and repeat for weeks without touching the parameters. That is what the paper window is for. And even a good paper month is one sample. I am treating this whole thing as a way to learn golang and market plumbing, not as a money machine.

If you build something like this, log every day's full result JSON like I do with the selections table. Then you can check later whether the backtest winners actually did better than a random pick from the panel the next day. That comparison will tell you more than any single backtest number.
$t$),
($t$cleaning-up-orphaned-gtt-orders-in-zerodha-using-python$t$, $t$Cleaning up orphaned GTT orders in Zerodha using Python$t$, $t$A while back I wrote a post on cleaning up unused security groups in AWS with golang. This one is the same idea, but for Zerodha GTT orders. Things you created for a reason, the reason went away, and nobody deleted them.

A GTT (good till triggered) sits on Zerodha's side and places an order when price crosses a trigger. I use them as stop and target for delivery (CNC) holdings. The catch is that a GTT does not know its stock was sold. Sell the holding by hand, or let a different GTT fire, and the old one stays there. Zerodha won't remove it for you.

In this blog we will look at why that's dangerous and the small Python script I use to find and delete them, plus how the same script trails the stop on the GTTs that are still valid.

As always with these trading posts, this is about the code and order mechanics. It's not investment advice.

## Why an orphan is not harmless

My first thought was that an orphaned GTT is just clutter. It's not. It looks like protection in the GTT tab, and if it fires it places a real SELL order in CNC for stock you no longer hold. That's a short sale in the delivery segment. A short delivery doesn't square off at the end of the day like MIS does. The exchange settles it through an auction and you pay a penalty on top.

The stop loss leg is the one to worry about. It fires on a fall, and a fall is exactly when you're not watching your old GTTs.

## Talking to Kite

The script uses the Kite Connect REST API directly with `urllib`. Every request carries `X-Kite-Version: 3` and an `Authorization` header built from your API key and the day's access token.

 

The four calls we need are `GET /gtt/triggers`, `GET /portfolio/holdings`, `GET /portfolio/positions` and `DELETE /gtt/triggers/{id}`.

## Working out what you actually own

This is the part I got wrong first. My first version only looked at `quantity` in holdings. That's settled stock. Stock you bought yesterday isn't settled yet, it sits in `t1_quantity`. You own it and you can sell it, but `quantity` says zero.

So the script reported six live GTTs as orphaned and two more as oversized, when every one of them was sized correctly. If I had run it with delete on, it would have removed real stop losses on positions I'd opened the day before. That one scared me a bit.

The fix is to add three things together: settled quantity, T1 quantity and today's CNC buys or sells from positions. MIS is left out because it squares off on its own and isn't deliverable.

 

## Finding the orphans

Now we go through the active GTTs and compare them with what's owned.

There's one more detail here. I keep two OCO GTTs per holding, half the quantity each, with different targets but the same stop. So if price falls through the stop, both stop legs fire together. You can't check each GTT on its own against the holding. You have to add up the stop leg quantities per symbol, and compare the total.

 

Oversized ones only get reported. Fixing those is a modify, not a delete, and which of the two GTTs to shrink depends on how you planned your exits. I didn't want the script guessing.

Running it is the same two step thing I do with security group cleanup.

 

Read the first output properly before running the second. Deleting a GTT is final.

The output looks something like this (made up symbols and numbers).

 

## Trailing the stop on the GTTs that stay

Once the orphans are gone, the same script keeps the remaining stops moving up. Zerodha GTTs have no trailing stop built in. The trigger is a fixed price. So "trailing" here means working out a new level and modifying the GTT. A GTT you never modify is not a trailing stop, whatever you call it.

I use a chandelier stop. Take the highest daily close since entry and subtract two times ATR(14). Closes, not intraday highs, so one spike can't drag the stop up to a level the stock never actually held. Once the position is one ATR in profit, the stop is at least the average price. And the stop is always kept at least one ATR below the last price.

 

That prints `1458.0 MODIFY`. The script only modifies a GTT when the new stop is at least 0.3 ATR above the live one. It saves a pile of tiny API calls, and since it only ever acts when the move is upward, the stop never goes down.

The modify is a `PUT /gtt/triggers/{id}` with the full GTT again: a `two-leg` type, the condition with both trigger values (stop first, then target) and the two SELL LIMIT orders as JSON strings. I put the limit price half a percent under the trigger so the order has room to fill on a fast drop.

 

A price that isn't a multiple of the stock's tick size gets rejected with a 400. Snap everything. I read tick sizes from the instruments dump at `https://api.kite.trade/instruments/NSE` rather than assuming 0.05, because they're not all the same.

## When to run it

Run `--clean` on any day a delivery holding gets sold, and after any GTT fires. Delete only after the dry run looks right. The script doesn't care how the stock left, sold by hand, sold by a GTT or rotated out by one of my jobs. If the holding is zero and the GTT is still active, it's an orphan.
$t$),
($t$daily-ebs-snapshots-with-data-lifecycle-manager-in-terraform$t$, $t$Daily EBS snapshots with Data Lifecycle Manager in Terraform$t$, $t$The EC2 instance that ran my blog from 2020 until this month had never had a snapshot taken. Not once in six years. I only found out when I started moving it to a new server, and the first thing I did was take a snapshot before touching anything else.

For the new server I wanted that to happen on its own, every day, and I wanted old snapshots to go away without me cleaning up. Amazon Data Lifecycle Manager (DLM) does exactly that. You give it a tag and a schedule, it snapshots every volume with that tag and deletes snapshots past the retention count. In this blog we will look at setting it up in Terraform.

## Tagging the volume

DLM picks volumes by tag. So first step is putting a tag on the root volume of the instance. With the AWS provider you can tag the root volume right inside `root_block_device`.

 

The tag is `Backup = ghost-daily`. I picked a name that says both what it is and how often, so when I look at a volume in the console I know what will happen to it without opening DLM.

Note it's the volume that need the tag. Tagging only the instance does nothing for a policy that targets volumes. That's an easy one to miss.

`delete_on_termination = true` might look scary next to backups. It only affects the volume. Snapshots are separate objects and stay around when the instance and its volume are gone, until DLM's retention removes them.

## The IAM role

DLM needs a role it can assume to create and delete snapshots. AWS has a managed policy for this, `AWSDataLifecycleManagerServiceRole`.

 

If you've ever made a DLM policy in the console, there may already be a role called `AWSDataLifecycleManagerDefaultRole` in your account. You could point at that. I'd rather have the role in Terraform with a name I chose, so it's obvious what it's for and nothing depends on a role someone clicked into existence.

Mind the `service-role/` part of the policy ARN. Without it the attach fails because the policy isn't found.

## The policy

Now the lifecycle policy itself.

 

A few things about it.

`times` is in UTC and it's a start time, not an exact time. DLM starts snapshots within an hour of that. So don't schedule two things at 20:30 and expect them to happen in a fixed order.

`copy_tags = true` copies the volume's tags onto each snapshot. So the snapshots also carry `Name = ghost-root`, and in the snapshot list I can see what they are without opening each one.

`retain_rule { count = 7 }` keeps the last seven snapshots. When the eighth gets made, the oldest gets deleted. You can also keep by age with `interval` and `interval_unit` in the retain rule. For a daily schedule it comes out about the same, I went with count because it's easier to read.

Apply it.

 

## Checking that it works

The next day, list the snapshots for the volume.

 

DLM adds its own tags to every snapshot it makes, like `aws:dlm:lifecycle-policy-id`. That's how it knows which snapshots are its to delete. It also means it only ever deletes snapshots it created.

That turned out to matter for me. Before the migration I took a manual snapshot of the old server, and when I terminated the old server I took a final one of its full disk. Those don't have the DLM tags. DLM will never touch them. They stay until I delete them myself. Which is what I want for a "last copy of the 2020 box" snapshot.

You can also check the policy state from the CLI.

 

## Getting data back from a snapshot

A snapshot you can't restore from is just a line on your bill. The simplest test is to make a volume from the latest snapshot and look inside it from some instance in the same availability zone.

 

The new volume is encrypted because the snapshot is. Attach it to a scratch instance and mount it read only.

 

Mount by device path. A copy of an Ubuntu cloud image root disk has the same filesystem label as the scratch instance's own root, `cloudimg-rootfs`, so mounting by label can pick the wrong disk. Clean up the test volume after, it costs money for as long as it exist.

## Why I still have a separate database backup

A DLM snapshot is crash consistent. It's what the disk looked like at one moment, as if someone pulled the power cord. MySQL's InnoDB is built to recover from that, and it usually does. Usually.

I also run a nightly `mysqldump` plus a tarball of the Ghost content folder to S3, at 20:00 UTC, half an hour before the snapshot. That one is checked (the script fails if the dump didn't finish), it's portable, and I can restore it into any MySQL anywhere. A snapshot only helps if I want the same disk back in the same region.

So they cover different failures. The snapshot is for "the server is gone, give me the whole machine back fast". The dump is for "the data is bad or I need it somewhere else". I wrote about the dump side in my post on nightly MySQL and content backups to S3 with a systemd timer.

## What it costs

Snapshots are incremental. The first one is a full copy of the used blocks. After that, each snapshot only stores blocks that changed since the one before. On a blog server that mostly sits idle, very little changes in a day, so seven of them cost much less than seven full copies. Check the snapshot line in Cost Explorer after the first week if you want a real number.

DLM itself has no charge, you only pay for the snapshots.

That's it. A tag on the volume, a role, and one policy, and the server now has seven days of history it never had before.
$t$),
($t$deriving-an-ses-smtp-password-from-an-iam-access-key-in-python$t$, $t$Deriving an SES SMTP password from an IAM access key in Python$t$, $t$When I moved my Ghost blog's mail to Amazon SES, I had an IAM user that was allowed to send email and nothing else. Next I needed SMTP credentials for it. The SMTP username is just the access key ID. The password is not the secret access key though. If you paste the secret key into your mail client, SES rejects the login with a 535.

The password is derived from the secret key. AWS documents the steps, and it's only a few lines of Python. In this blog we will look at the derivation, how I check that it works, and the small script I use to rotate the key and drop the result into Ghost's `.env` on the server without it ever showing on my screen.

## Why not just click the button

The SES console has a "Create SMTP credentials" button. It makes a new IAM user for you, attaches a send policy and shows you the username and password once.

I didn't wanted that. My IAM user and its policy are in Terraform, locked down to `ses:SendRawEmail` from my own domain (that part is in my post on sending Ghost emails through SES with Terraform). The console button would create a second user that Terraform doesn't know about. And then I'd be copying a password out of a browser window into a terminal, which is exactly the thing I was trying to stop doing.

I also didn't want Terraform to make the access key. An `aws_iam_access_key` resource puts the secret into the state file. So the key gets created by a script, outside Terraform, and goes straight to the server.

## The derivation

It's the same HMAC chain that SigV4 request signing uses, with fixed values in place of the date and the request.

1. Start with the string `AWS4` followed by the secret access key, as the HMAC key.
2. HMAC-SHA256 the date. For SMTP it is always the literal string `11111111`.
3. HMAC that result with the region, like `ap-south-1`.
4. Then with the service, `ses`.
5. Then with the terminal string, `aws4_request`.
6. Then with the message `SendRawEmail`.
7. Put a single byte `0x04` in front of the final 32 bytes and base64 encode the lot.

The `0x04` is a version byte. There was an older scheme with a different version byte that wasn't tied to a region. AWS deprecated that one, so just use this.

Here it is in Python, with nothing outside the standard library.

 

The output is always 44 characters, because 33 bytes base64 encode to exactly 44 characters with no padding. That's a quick sanity check if you ever see a password that looks off.

 

Notice the region is baked in. A password made for `ap-south-1` will not log in to `email-smtp.us-east-1.amazonaws.com`. If you move regions, you derive again. Same secret key, different password.

## Checking it against SES

The derivation is easy to get slightly wrong (a wrong order, encoding the wrong thing) and the only real test is logging in. Python's `smtplib` does that in a few lines. It reads the credentials from the environment so I don't type them anywhere.

 

On the Ghost host I run it with the `.env` loaded into the environment.

 

If the login fails with `535 Authentication Credentials Invalid`, it's usually one of three things. Wrong region in the derivation. A brand new key that IAM hasn't spread around yet, give it a minute and try again. Or the secret key got pasted in place of the derived password, which is an easy mistake at midnight.

A successful login only proves the credentials. It doesn't prove the IAM policy lets you send from your From address, that's checked when you actually send.

## Rotating the key without seeing it

This is the script I actually use. It does four things:

- remembers the IAM user's current access key IDs
- creates a new key and derives the SMTP password from it
- pipes the result over SSH into `/opt/ghost/.env` on the server
- deletes the old keys, only after the new one is in place

 

The JSON from `create-access-key` holds the secret, it only ever exists inside the pipe. Python reads it from stdin, prints two lines, and those go straight into `ssh`. On the server, `new=$(cat)` reads them and the old mail lines get swapped out. Nothing touches my laptop's disk and nothing ends up in my terminal scrollback.

A few details that matter more than they look.

`umask 077` before writing `.env.tmp` means the temp file is created as mode 600. Without it, there is a short window where a file with the password in it is readable by other users on the box. Small, but free to fix.

And the quoting is ugly, honestly. The remote command is inside double quotes on my side and single quotes on the server side, so every `$` that should run remotely needs a backslash. One missing backslash and the variable expands on your laptop instead, usually to nothing. Test this kind of thing against a throwaway `.env` first.

IAM allows two access keys per user. Because the script deletes the old keys at the end, there is normally one key, the rotation makes it two, and then it goes back to one. If a run dies halfway you can end up at two, and the next run would fail at `create-access-key`. Then you delete the stale one by hand and run again.

The script needs AWS credentials in the environment that can create and delete access keys for that user. It never reads a credentials file itself, it just uses whatever the shell has.

## Picking up the new password

Ghost reads the mail settings when it starts. Docker Compose sees that the interpolated environment changed and recreates the container.

 

Then I run the `smtplib` check from above and send myself staff invite from Ghost admin. If that mail arrives, the rotation worked end to end.

That's it. The whole thing is maybe forty lines, and I don't have to know my own SMTP password, which is how I like it.
$t$),
($t$how-blogs-as-code-made-writing-and-publishing-on-this-blog-simple$t$, $t$How blogs as code made writing and publishing on this blog simple$t$, $t$For a long time a new post on this blog meant opening the Ghost editor and starting from an empty page. Write in the browser. Find a banner image somewhere. Type the excerpt. Pick tags and hope they matched the ones I used last time. Then publish and move on.

It worked. It was also slow, and every post came out a bit different from the one before. Some had a banner, some didn't. Excerpts were whatever I typed at the end.

Now the blog is code. Posts live in the same git repo as the Terraform and Docker Compose files that run the blog, and a build script turns them into Ghost drafts. In this blog I want to talk less about the code (I wrote a separate post on the build script and the Admin API) and more about what changed in how I write.

## What a post looks like now

A post is a folder. That's it.

 

The folder name is the title with hyphens, and that is also the slug in Ghost. Four small text files and one Markdown file is all I write by hand. Posts are grouped in batches by date, so `nov16` is everything I wrote on 16th.

The nice thing is how boring this is. I can open it in any editor. I can grep it. When I fix a typo the change is a one line git diff, not a mystery inside a MySQL table on one server.

## The build does the boring checks

Earlier, the checks were me reading the post twice and hoping. Now the build script refuses to build a post that breaks a rule.

 

It checks that the folder name matches the title, that the excerpt is under 300 characters (Ghost's limit), and that the post is at least a three minute read using the same formula Ghost uses. That last one sounds fussy. But a post with three commands and two lines of text doesn't help anyone much, and it's easy to write one and call it done. Now the build just says no.

 

It counts prose separately from code, so a thin post can't be padded out with a long YAML block. Code doesn't count.

When everything passes it prints one line per post with the reading time. I like seeing the whole batch in one place before anything goes near the live site.

## No more hunting for banner images

This was the slowest part of the old way. Every post wanted a banner, and finding one that fit, was free to use and didn't look like every other tech blog took longer than writing some of the posts.

Now the banner is generated. Each post has an `image.txt` that lists what the post is about, most important first:

 

Plain words like `lock`, `candles` or `database` are illustrations drawn by code. `aws:` and `brand:` pick logos from a folder of official icon packs that lives in the repo, so nothing is downloaded at build time. The script draws the title on the left, the first item big on the right and the rest as small tiles underneath.

The background colour comes from the same list. A trading post gets green because of the candles, a post about SSM gets the pink of the Systems Manager icon, a security post gets amber from the lock. If it picks something silly I add a `color:` token and it's fixed.

 

The first version of the banners were just a terminal window with code in it, the same deep blue on every post. A batch of them side by side looked like one post repeated. Changing that meant editing one Python file and rebuilding. All the banners in the batch changed at once.

## Publishing is one command

The Admin API key for Ghost sits in a file that git ignores, readable only by me.

 

Then publishing a batch is:

 

The first line just checks the key works. The second uploads every banner and creates every post as a draft. It skips any slug that already exists, so running it twice doesn't make duplicates. I like that it never publishes anything by itself. Everything lands as a draft and I still read each one in Ghost before it goes live. The script removes the typing, not the reading.

When I changed the banner design, I didn't have to open 22 drafts and replace 22 images by hand:

 

It only touches drafts. Published posts are left alone, which is the right default for something that writes to a live site.

## The rules are in a file too

There's an `instructions.txt` next to the posts. It has the folder layout, how the posts should read, what must never be published (account IDs, internal hostnames, anything from work that's still open), how images are picked and the build and publish steps. It started as notes for myself so I wouldn't forget the steps between batches.

It turned into the most useful file in the folder. When I change my mind about something, like the banners, I change the rule and the code together in one commit. The next batch just follows it.

## What actually got simpler

Writing itself is not faster. A good post still takes the time it takes. What went away is everything around it. No image hunting. No copying excerpts into a form. No "did I use the tag Golang or Go last time". No wondering if a post is too short.

And because the posts sit in git next to the infrastructure, the blog is one thing now. The same repo that has the Caddyfile and the Terraform for the server has the posts that run on it. If the server died tomorrow, I'd rebuild it from that repo and republish from the same folder.

Batches helps too. I can write a few posts, build them, look at the banners side by side and push them all as drafts in one go. Then I publish them from Ghost when each one is ready.

That's it. If you run a Ghost blog and write mostly technical posts, try keeping them as files. Start with just the folder layout and a script that creates drafts. The checks and the generated banners can come later, when the boring parts start to annoy you.
$t$),
($t$implementing-supertrend-atr-and-rsi-indicators-in-go$t$, $t$Implementing SuperTrend, ATR and RSI indicators in Go$t$, $t$When I started my `algo-trade` repo in May, the strategies needed a few technical indicators: EMA, RSI, ATR and SuperTrend to begin with. I didn't want to pull in a library for this. These are small loops over slices. So I wrote them myself in a package called `indicators`, with no dependencies except `math`.

In this blog we will look at ATR, RSI and SuperTrend, how I sanity check them with tests, and one related helper that rounds prices to the NSE tick size before placing a limit order. This is about the code only, it is not investment advice and the indicators don't predict anything by themselves.

All functions take plain `[]float64` slices and return a slice of the same length. Bars before the indicator has enough data are left at zero. I like this shape because index `i` always means the same candle everywhere, and the strategies can just checks `s.RSI14[i]` without any offset maths.

## ATR

Average True Range measures how much a stock moves per bar. True range is the biggest of three numbers: high minus low, high minus previous close, and low minus previous close (both as absolute values). The previous close bits matter when a stock gaps.

ATR is then Wilder's smoothing of the true range. The first value is a simple average of the first `period` true ranges, and after that each value is `(prev*(period-1) + tr) / period`.

 

The first bar has no previous close, so its true range is just high minus low. The first ATR value lands on index `period-1`.

## RSI

RSI uses the same smoothing idea, applied to gains and losses separately. Average the first `period` ups and downs, then smooth. The value is `100 - 100/(1 + avgGain/avgLoss)`.

 

Note the first RSI is at index `period`, one later than ATR. That's because you need `period` changes, which means `period+1` closes. Easy to mix up.

The `avgLoss == 0` check is not optional. A stock that only went up for 14 bars would divide by zero and you'd get `NaN` or `+Inf` flowing into every comparison after it. Go doesn't panic on float division by zero, it just quietly gives you `+Inf`, so the bug would be silent.

## SuperTrend

SuperTrend is the one that takes a bit of reading. It draws two bands around the middle of each bar, `(high+low)/2`, at `mult * ATR` above and below. The trend is up while the close stays above the lower band and flips down when a close drops below it. And the other way round.

The part thats easy to get wrong is that the bands only move in one direction while the trend holds. The lower band can rise but not fall, unless the previous close was already below it. The upper band can fall but not rise. That ratchet is what makes it trail the price.

 

This is slightly tidied from the version in my repo (the original spells out both branches of each `if`), but it does the same thing. The trend starts as up on the first bar that has an ATR. That is an arbitrary choice. It washes out after the first real flip, but it means you shouldn't read anything into the first few bars.

My strategies use `SuperTrend(highs, lows, closes, 10, 3)`, ATR period 10 and multiplier 3. The comment in the file says those are meant to follow the same rules as pandas_ta and TradingView. If you port this, put the output next to one of those for the same candles and compare. Expect the first bars to differ a bit, since every library seeds the smoothing slightly differently, and then the numbers should line up.

Small aside about the same package. My EMA function in the same package seeds with the first close, not with a simple average of the first `period` closes like a lot of libraries do. Both are common. But it means my early EMA values won't match a library that uses the SMA seed, and that is fine as long as you know.

## Testing with numbers you can work out by hand

I don't have a big fixture file for these. I prefer inputs where I already know the answer.

 

A stock that only rises has RSI 100. A bar range that never changes has ATR equal to that range. And a clean up then down series must flip SuperTrend at some point after the top.

 

 

The top is at bar 39 and the flip comes six bars later, five rupees below the top. That lag is the whole point of a trailing indicator, and seeing it in a test makes it very real.

## Rounding to the tick for limit orders

This lives in my Kite package, not in `indicators`, but it's the last step before any of these numbers turn into an order. Exchange rejects a limit price that isn't a multiple of the tick size.

 

Buying 0.2% above the last price is a way to get a limit order that fills almost like a market order, but with a cap on how bad the fill can be. For a stock at 2500 that gives a buy limit of 2505 and a sell limit of 2495. The same file has two helpers for stop loss orders, because on Zerodha the limit leg of a sell stop must be at or below the trigger, and for a buy stop at or above it. They nudge by 0.1% in the right direction.

Two things to watch. First, tick sizes are not the same for every stock, so 0.10 is a simplification. Rounding to 0.10 is safe only when the stock's actual tick divides into 0.10. The Kite instruments dump has a `tick_size` column if you want to do it properly. Second, floats. When I printed `RoundToTick(1234.56, 0.10)` in a test it came out as `1234.6000000000001`. The value is fine for comparisons but if you ever build a price string yourself, format it with `%.2f` first.
$t$),
($t$importing-hand-built-aws-resources-into-terraform$t$, $t$Importing hand-built AWS resources into Terraform$t$, $t$The AWS account behind fenixara.com was set up in 2020, by me, in the console. One EC2 instance, an Elastic IP, a key pair, a couple of security groups, two IAM users and the default VPC. No code anywhere. Six years later I wanted to move the blog to a new server, and I didn't want to click together a second server the same way.

So step one was getting what already exist into Terraform, without Terraform deciding to recreate any of it. In this blog we will look at how I did that with import blocks, and the two or three things that would have bitten me.

## Credentials without typing them

Before any Terraform, I wanted a way to run it where the credentials never show up on screen or in shell history. My credentials file uses its own variable names, not the ones the AWS provider looks for, so I wrote a tiny wrapper called `tf`.

 

`aws.env` sits next to it, is in `.gitignore`, and has three lines: `ACCESS_KEY_ID`, `SECRET_ACCESS_KEY` and `REGION`. The wrapper maps them to the standard `AWS_*` names, drops the originals, and `exec`s Terraform so the wrapper process is replaced and nothing lingers. `-chdir` means I can run `./tf plan` from anywhere.

The provider block then has no credentials at all.

 

Before going further, add the state files to `.gitignore` too. With the AWS provider the state will hold a lot of details about your account, and if you ever manage an access key in Terraform, the secret goes in there as well.

 

## Making a list

First I made a list of every resource in the account. It was a short list, honestly, that's the nice part of a personal account. For each one I wrote the Terraform resource type and the ID that import needs. The ID format changes by resource type, so check the "Import" section at the bottom of each resource's page in the provider docs. A security group imports by its `sg-` ID, a key pair by its name, an IAM user by its name, a group policy attachment by `group/policy-arn`.

## The default VPC needs no import

The default VPC, its subnets, its route table, network ACL and default security group are special. The provider has `aws_default_*` resources for them. These don't create anything. On first apply they adopt the existing default and then manage its settings.

 

The catch is that they will change the existing resource to match your code. So write the code to match what's live today, and read the plan. The default route table is the same story, I just made sure the route in my code was the one already there.

## Import blocks

Since Terraform 1.5 you can write imports as code instead of running `terraform import` one resource at a time. I put them all in one file, `imports.tf`.

 

Each block needs a matching `resource` block with real settings. If you don't want to write those by hand, `terraform plan -generate-config-out=generated.tf` writes a first draft for any import block that has no resource yet. The draft is noisy, it puts every attribute in, but it's a good place to start from.

Then plan, and save the plan to a file.

 

The last line is what you care about. It looks something like this (your numbers will differ).

 

Anything in "to change" is a place where my code doesn't match reality. Sometimes that's fine (a tag I wanted to add). Often it means I got an attribute wrong, I fixed the code until the change went away. Anything in "to destroy" or "must be replaced", stop and look.

When it's right, apply exactly the plan you just reviewed.

 

I don't use `-auto-approve` for this. Applying a saved plan file means Terraform does what I read, and if the state changed in between, the apply refuses because the plan is stale. That's the behaviour I want when the thing on the other end is the only copy of my blog.

## The key pair that wanted to be replaced

This one got me. My key pair resource reads the public key from a file, like you'd normally write it.

 

Without that `lifecycle` block, the plan said the key pair "must be replaced". AWS doesn't give back the public key material when you import a key pair, so Terraform sees an empty value in state against my file and thinks it changed. `public_key` forces a new resource, so it wanted to delete the key pair and make a new one. On a key pair that's attached to a running instance. No, thank you.

`ignore_changes = [public_key]` tells Terraform to leave that field alone. The plan went back to a clean import.

## Protecting the live server

The old instance was the one thing in the account I really couldn't lose. Node had been uninstalled from it at some point, so the Ghost process running on it was the last working copy. It would not have survived a restart, never mind a replace.

 

With `prevent_destroy`, any plan that would destroy this resource fails with an error, no matter what else is in it. It doesn't protect against the console or the CLI, only against Terraform. But Terraform was the new thing I was worried about.

When the migration was done and I really did want it gone, I took a final snapshot, removed `prevent_destroy` and the resource in one change, and applied that plan on purpose.

## Things I left out on purpose

IAM access keys. The users are in Terraform, their keys are not. An `aws_iam_access_key` resource stores the secret in state, and I'd rather create keys with the CLI when I need them.

## After the import

Once apply finished, I deleted `imports.tf`. Import blocks are only needed once. Leaving them in is harmless as far as I know, but it's clutter, and a stale ID in there confuses the next person (me, in a year).

Then one more `./tf plan`, which should say:

 

That line is the whole point. From there, the new server, the backup bucket and everything else got added as plain resources on top.
$t$),
($t$migrating-a-ghost-cli-blog-to-docker-compose-with-caddy-and-mysql-8$t$, $t$Migrating a Ghost-CLI blog to Docker Compose with Caddy and MySQL 8$t$, $t$The server behind fenixara.com was built by hand in 2020. A t3.small with Ubuntu 18.04, Ghost 4.1.2 installed with Ghost-CLI, MySQL 5.7 on the same box, Nginx in front and three acme.sh certificates renewed by a root cron job. No backups. I had not really looked at it in years, and it kept working, so I left it.

When I finally looked at it properly this month, Node was gone. It had been uninstalled at some point and nobody noticed, because the Ghost process was still running from a deleted `/usr/bin/node`. It would serve the blog happily until the next restart or reboot, and then it would never come back.

That changed the plan from "some day" to "this week". In this blog we will look at how I moved it to Docker Compose with Caddy, Ghost 6 and MySQL 8.4, and how I checked nothing got lost on the way.

## What the old box looked like

You can check for the deleted binary problem yourself. If the process is running from a file that no longer exists, `ls` on its `exe` link says so.

 

The rest of the inventory were not great either. Ubuntu 18.04 is end of life. The database was about 285 MB. The content folder had 35 MB of images and 2.5 GB of logs. The earliest certificate expiry was 2026-12-10, so I had a few weeks before that would bite too.

## Protect what exists first

Before writing any Terraform, I took an EBS snapshot of the old volume and a database dump. If the old Ghost died in the middle of all this, I wanted to have something.

Root login to MySQL was denied, and I didn't want to go poking at the root password on a box I was scared to restart. Ghost's own database user can read everything Ghost needs though. The credentials are in Ghost-CLI's `config.production.json`, so I put them in a temporary option file, ran the dump and deleted the file.

 

The option file keeps the password out of the process list and out of shell history. The `--no-tablespaces` flag is there because an app user usually doesn't have the PROCESS privilege that newer 5.7 `mysqldump` wants for tablespace info.

## Postgres was not an option

I did ask whether this was the time to move to postgres. It isn't. Ghost only supports MySQL 8 in production, and running it on anything else means a fork you can never upgrade. So MySQL stayed. I picked 8.4 LTS, because 8.0 reached end of life in April 2026 and there is no point migrating onto something that is already dead.

## The new host in Terraform

The new instance is in Terraform this time: Ubuntu 24.04, 40 GB encrypted gp3, IMDSv2 required and an instance profile with SSM so I don't need SSH for day to day work.

 

I first wrote it as a t3.medium. MySQL 8 plus Ghost 6 on 2 GB sounded tight. Then I remembered I already had a t3.small reservation running until 2027, so I tuned MySQL down and added 2 GB of swap instead of paying for a bigger box. It has been fine.

## The Compose stack

Three services. Caddy on 80 and 443, Ghost on 2368 inside the network only, and MySQL 8.4 inside the network only. This is a trimmed copy of the real file.

 

Every service also gets `json-file` logging with `max-size: 10m` and `max-file: 3`. After seeing 2.5 GB of logs on the old disk, that was the first thing I added.

A small systemd unit starts the stack at boot. It's a oneshot that just runs `docker compose up -d`.

 

The Caddyfile is about ten lines and replaces Nginx, acme.sh and the cron job. I wrote that part up separately in the post on automatic HTTPS and www redirects with Caddy.

## Getting the data across

The dump was restored into MySQL 8.4, then Ghost had to go 4.1.2 to 4.48.9 to 5.130.6 to 6.75.0, one major at a time, in throwaway containers. Two things made this harder than it sounds. Ghost 4 can't talk to MySQL 8.4 with the default auth plugin, and Ghost logs "Ghost booted" before its migrations are actually done. The first one cost me a bit of reading. The second one cost me a full rerun. Both have their own posts, so I'll skip the details here.

## Checking nothing got lost

I didn't want to eyeball a few posts and call it done. I compared the old and new databases properly.

Row counts first, for every content table, run against both databases.

 

Counts can match while content differs, so I also hashed the actual content. Ordering by id makes the output stable on both sides.

 

All equal, revisions too. A couple of things are expected to differ. The Ghost 5 migration turns user id `1` into an ObjectId, the old `tokens` table gets emptied, and Ghost 6 adds its own roles and settings rows. Don't panic when you see those.

For the files, a sorted list of checksums from each side is enough. All 319 files were byte identical.

 

Finally every URL in the sitemap, after cutover, over HTTPS.

 

93 URLs, all 200.

## Cutover by moving the Elastic IP

DNS for the domain is at GoDaddy, not Route 53, and I didn't want to wait on TTLs. The old box already had an Elastic IP. So the cutover was just pointing that EIP at the new instance in Terraform.

 

The DNS records never changed. Caddy saw the traffic arrive and had Let's Encrypt certificates for the apex, `www` and `blog` in about a minute.

There was about 5 minutes of downtime and it was my own fault. Same IP, but a new host, so a new SSH host key. My SSH client refused to connect with the big "REMOTE HOST IDENTIFICATION HAS CHANGED" warning, and I spent those minutes sorting that out instead of starting Caddy. If I did it again, I'd remove old key with `ssh-keygen -R 203.0.113.10` before moving the IP, or better just use SSM and not have SSH in the path at all.

## Decommission

I kept the old host for a day in case something was missing. Nothing was. Then a final snapshot of its disk, `terraform` to remove it, and it was gone along with its security group.

The new host has nightly backups to S3 and daily EBS snapshots, which the old one never had in six years. That alone was worth the week.
$t$),
($t$nightly-mysql-and-content-backups-to-s3-with-a-systemd-timer$t$, $t$Nightly MySQL and content backups to S3 with a systemd timer$t$, $t$My blog ran on an EC2 instance I built by hand in 2020. Ghost, MySQL 5.7 and Nginx, all on one box. When I finally sat down to move it to Docker Compose this month, I checked what backups it had.

None. Not a snapshot, not a dump, nothing.

To make it worse, Node had been uninstalled from that server at some point, so the running Ghost process was the only copy that worked. One reboot and the blog was gone until I rebuilt it. First thing I did was take a manual dump and a snapshot. The second was making sure the new server never ends up like that. In this blog we will look at the nightly backup I set up: a bash script, a systemd timer, and an S3 bucket in Terraform.

## The bucket

Let us start with where the backups go. One private S3 bucket, versioned and encrypted, with public access blocked. The account ID goes into the name so it's unique.

 

Then a lifecycle so it doesn't grow forever. Nightly backups live under `nightly/` and expire after 30 days. The one-off dumps I took during the migration live under `migration/` and stay for 180 days, in case I find something broken months later.

 

The `noncurrent_version_expiration` is there because of versioning. When a current object expires, S3 only adds a delete marker and the old version stays around. Without that rule you keep paying for every backup ever taken, that adds up slowly.

## What the server is allowed to do

The instance has a role, and that role can put and get objects in this one bucket and list it. Nothing else in S3. No delete.

 

With versioning on, even an overwrite doesn't lose anything, the old version is still there. So if the box gets compromised, someone can add junk to the bucket but they can't wipe the history. That's the main reason I bothered with versioning on a bucket of dated folders.

## The backup script

The stack lives in `/opt/ghost`, with a `compose.yml`, a `.env` and a `data/` folder holding `data/ghost` (Ghost content) and `data/mysql`. The script sits next to them.

 

A few notes on it.

`--single-transaction` gives a consistent dump of InnoDB tables without locking them, so the blog stays up while it runs. `--hex-blob` keeps binary columns safe in the text dump. `--no-tablespaces` avoids needing the PROCESS privilege on MySQL 8.

The single quotes around the `sh -c` command matter. `$MYSQL_ROOT_PASSWORD` gets expanded inside the db container, where compose already set it for the MySQL image, and not by my shell. So the script never has to pass the root password around itself.

Now the check. I send mysqldump's stderr to `/dev/null` to hide the "using a password on the command line" warning, but that also hides real errors. And with a pipe into gzip, a dump that dies halfway still leaves you a perfectly valid gzip file. So the script reads the last line of the dump. mysqldump writes `-- Dump completed on ...` only when it finishes, so if that line is missing, the backup fails loudly instead of uploading half a database.

The content tarball skips `ghost/logs`. On the old server logs were 2.5 GB, against about 45 MB of real content. On the new stack Ghost logs to stdout and Docker caps the log files, so the folder should stay small anyway. I still exclude it.

### The tar bug

My first version of that tar line had the options in the wrong order, and it took me a minute to see why the result wasn't what I expected. GNU tar processes its arguments in order: `-C` changes directory for the paths that come after it, and `--exclude` should come before the paths it applies to. The rule I follow now is simple. Archive name, then excludes, then `-C`, then the paths. Always list the tarball after a change like that.

 

The second command should print 0.

## Why a systemd timer and not cron

I could have used cron. I picked a timer because it logs to the journal, `Persistent=true` catches up a run missed while the machine was off, and I can start the backup by hand in exactly the same way the timer does.

The service is a oneshot.

 

That `PATH` line is the gotcha I hit. On Ubuntu 24.04 I installed the AWS CLI with `snap install aws-cli --classic`, so `aws` lives in `/snap/bin`. My login shell has that in its PATH. systemd services don't. The script worked fine when I ran it by hand and failed under systemd with `aws: command not found`. Took me a bit to see why. Adding the PATH fixed it.

The timer runs it at 20:00 UTC, which is 01:30 in India, while I'm asleep.

 

Install and turn it on.

 

Then run it once by hand through systemd, not by calling the script, so you test the same environment the timer uses.

 

You want to see `backup ok:` and the S3 path.

## Stdin and docker compose exec

One more thing that wasted my time. While setting things up I ran commands over SSH with a heredoc, something like `ssh host bash <<'EOF' ... EOF`. Any `docker compose exec` inside it read from stdin and stdin was the rest of my heredoc. It ate the remaining commands and they never ran. No error, they just silently didn't happen.

The `-T` flag stops it allocating a TTY but doesn't stop it reading stdin. Where I don't pipe anything in, I add `</dev/null`.

 

## Testing a restore

A backup you never restored is a hope. I restored the latest nightly onto a scratch stack, with its own compose project name and empty data folders, so it couldn't touch the real one. Roughly like this.

 

This need a copy of `compose.yml` and `.env` in that folder, and the scratch Ghost shouldn't publish ports 80 and 443 while the real Caddy holds them. Once it's up, compare a few row counts (posts, tags, users) with the live database and open a couple of images from the restored content folder.

When the counts matched, I threw the scratch stack away.

A quick look at `journalctl -u ghost-backup.service --since yesterday` and the newest folder in the bucket every few days is enough. Takes ten seconds.
$t$),
($t$publishing-markdown-posts-to-ghost-with-the-admin-api-and-python$t$, $t$Publishing Markdown posts to Ghost with the Admin API and Python$t$, $t$The Ghost editor is nice to write in. But I don't like my posts living only inside a MySQL database on one server, and I write mostly code heavy posts, which are easier in a text editor anyway. So the posts on this blog start as Markdown files in a git repo, next to the Terraform for the server the blog runs on.

In this blog we will look at how a folder of Markdown becomes a draft in Ghost: the folder layout, the build script, the banner image and the Admin API calls.

## One folder per post

I write posts in batches. Each batch is a folder named after the date, like `nov16`, and each post inside it gets its own folder.

 

The folder name is the title in lowercase with every run of other characters turned into one hyphen. Ghost uses the same thing as the slug, so the folder name ends up in the URL.

`title.txt` is one line. `excerpt.txt` is the custom excerpt Ghost shows on the home page and in link previews, and Ghost caps it at 300 characters. `tags.txt` is comma separated, first tag is always the broad one (Tech for nearly everything here). `content.md` is the body. It doesn't repeat the title, because Ghost already shows it.

Nothing else is written by hand. The build script generates the rest.

## The build script

`build.py` takes a batch folder and does the same steps for every post in it. It needs two packages.

 

First it checks the files. The slug check is the one I care about most, since renaming a post folder later would change the URL.

 

The dash one is just a house rule for this blog. If anything fails, the script stops with the folder name and the reason. It doesn't try to fix anything for me.

## Markdown to HTML

The Markdown library with two extensions is all it takes. `fenced_code` handles the triple backtick blocks with a language, and `tables` is for the odd comparison table.

 

A fenced block with `bash` on it comes out as `<pre><code class="language-bash">`, which is the class name Ghost themes and Prism look for. So syntax highlighting works without anything extra.

## Checking the reading time

Ghost shows "X min read" on every post. I wanted to know that number before publishing, and I wanted the script to refuse posts that are too thin. Ghost counts words in the rendered text at 275 words a minute and adds about 12 seconds for the feature image.

 

The second number is the prose words, everything outside code blocks. A post that is one paragraph and a 200 line script would pass on reading time alone, so the script also wants 700 words of actual writing. The limit is 3.0 minutes before rounding. Ghost would round 2.5 up to 3, and I don't want that.

When a post passes it prints a line like this.

 

## Drawing the banner

Every post needs a feature image and I didn't want stock photos or anything downloaded. Pillow draws a 1600x900 banner from the post itself: a dark gradient, the tags, the title, and a little terminal window with the first lines of code from `content.md`.

Here is a cut down version that runs on its own. The fonts are the ones that ship with macOS, change the paths on Linux.

 

The real script shrinks the title font until it fits in five lines, and cuts long code lines to fit the panel instead of wrapping them. Comment lines are skipped when it picks the code. A banner that starts with a comment line just looks empty.

## The post payload

The last thing `build.py` writes is `post.json`, which is the exact body for the Admin API.

 

Status is always `draft`. Nothing goes live without me reading it in Ghost first. Tags are by name, Ghost creates any that don't exist yet.

## Talking to the Admin API

In Ghost Admin, under Settings, Integrations, add a custom integration. It gives you an Admin API key that looks like `id:secret`. The secret is hex. Keep it out of git and out of your shell history. The script below reads it from an environment variable.

The Admin API doesn't take the key directly. You sign a short lived JWT with it: HS256, the `id` as `kid` in the header, audience `/admin/`, and an expiry of at most five minutes. PyJWT can do this, but it's a few lines with the standard library, and I like seeing what goes into it.

 

The `bytes.fromhex(secret)` is the part that is easy to get wrong. If you sign with the hex string as plain text, the token looks fine but Ghost rejects it.

## Uploading the image and creating the draft

This goes in the same file as `admin_token`. Two requests. Upload the banner, take the URL it returns, put it into `post.json`, then create the post with `?source=html` so Ghost converts the HTML into its own editor format.

 

Without `?source=html` Ghost ignores the `html` field and you get a draft with a title and nothing else. That one is worth remembering.

A token is only good for five minutes, so the script makes a fresh one each run. For a whole batch, either loop inside one run or make a new token per post.

## Reviewing the draft

Ghost turns each fenced block into a code card and keeps the language class. I still open every draft in Ghost Admin before publishing. Code blocks, the excerpt, the tags and the banner are the four things I check. If something needs a fix I change `content.md`, build again, and recreate the draft, so the files in git stay the real copy of the post.
$t$),
($t$running-a-docker-host-on-ec2-with-ssm-instead-of-ssh$t$, $t$Running a Docker host on EC2 with SSM instead of SSH$t$, $t$This blog used to run on an EC2 box I set up by hand in 2020. Ubuntu 18.04, Ghost-CLI, Nginx, and SSH open to my IP. It worked for years. But nothing about it was written down, and when I finally moved the blog to Docker Compose this month I wanted the new host to be built by Terraform and reached without SSH at all.

In this blog we will look at how that host is set up and how I push changes to it with AWS Systems Manager (SSM) instead of logging in.

## Why I stopped wanting SSH

The cutover is what convinced me. I moved the Elastic IP from the old instance to the new one, which is the whole point of an Elastic IP: same address, no DNS change. Then I tried to SSH to that address and got this.

 

Of course it changed. Same IP, brand new machine, new host key. SSH is doing its job here. The fix is one command.

 

But I was in the middle of a cutover, the old host was already detached from the IP, and sorting out the host key is where most of the downtime went. About five minutes in total. Not a disaster for a personal blog. Still annoying, because it had nothing to do with Ghost or Docker.

I had added a temporary SSH rule to the security group just for the migration. Once SSM was working I removed it. Port 22 has been closed since.

## The instance

The instance is a plain `aws_instance` in Terraform. Ubuntu 24.04 from Canonical's AMI, an encrypted gp3 root disk and IMDSv2 required.

 

A few notes on this. `http_tokens = "required"` is IMDSv2. The hop limit of 2 matters on a Docker host, because a container is one extra network hop away from the metadata service and with a limit of 1 the token request from inside a container just times out.

The `ignore_changes` on `ami` and `user_data` is there because `most_recent = true` finds a newer AMI every few weeks. Without it, `terraform plan` wants to replace the instance, which is the last thing I want for a box with a database on it. `prevent_destroy` is the second lock on the same door.

## The security group

Only 80 and 443. Port 80 has to stay open for the Let's Encrypt HTTP challenge and the redirect to HTTPS, Caddy handles both.

 

The egress rule is needed. The SSM agent talks out to the SSM endpoints over 443, it never needs anything inbound.

## The instance profile

SSM needs a role on the instance with the AWS managed policy `AmazonSSMManagedInstanceCore`. That's it.

 

The Ubuntu AMIs ship with SSM agent as a snap, so there is nothing to install. A couple of minutes after boot the instance shows up here.

 

If it says `Online`, you can get a shell with `aws ssm start-session --target i-0123456789abcdef0`. You need the Session Manager plugin installed locally for that one.

## Cloud-init does the rest

User data is a bash script. It adds 2 GB of swap, installs Docker from Docker's own apt repo (the Ubuntu `docker.io` package lags behind and doesn't have the compose plugin), and turns on unattended upgrades.

 

The last line drops a marker file. It's an easy thing to check over SSM before copying anything onto the box, so I know cloud-init is finished.

The stack itself starts from a small systemd unit, so a reboot brings the blog back without me doing anything.

 

## Pushing a change with Run Command

The first real change after cutover was small. I needed an `ads.txt` served at the root of the site, which is a few lines in the Caddyfile. No SSH, so it went through `aws ssm send-command` with the `AWS-RunShellScript` document.

The trick is getting a file onto the host. I base64 encode it locally and decode it on the other side, that way quotes and newlines in the file can't break the command.

 

The commands run as one shell script, so `set -e` at the top stops it if `caddy validate` fails, and a broken Caddyfile never gets reloaded. The running config stays as it was.

One thing to watch with bind mounts. The Caddyfile is mounted into the container as a single file. Writing over it with `>` keeps the same inode and the container sees the new content. If you write a temp file and `mv` it in place, the container keeps the old file and you'll be very confused why the reload did nothing.

Then poll for the result.

 

The `sleep 2` at the start is there because calling `get-command-invocation` right away sometimes returns `InvocationDoesNotExist`. There is also `aws ssm wait command-executed`, which does the same loop for you, but I like seeing stdout and stderr at the end anyway, so I kept the loop.

After that, check it from outside with `curl https://fenixara.com/ads.txt`.

## What I'd still change

Run Command output is cut off at 24,000 characters in the API response. For a Caddyfile reload that never matters. For anything chatty, like `docker compose pull`, send the output to an S3 bucket with `--output-s3-bucket-name` or pipe it through `tail`.

And `.env` file with the database and mail passwords still lives only on the host. Moving it to Parameter Store and rendering it at boot is next on the list, but it hasn't happened yet.

That's it. Same IP, no port 22, and no more host key surprises.
$t$),
($t$running-ghost-6-and-mysql-8-on-a-2-gb-t3-small$t$, $t$Running Ghost 6 and MySQL 8 on a 2 GB t3.small$t$, $t$When I planned the move of this blog to Docker Compose, the new host was a t3.medium. 4 GB of memory, Ghost 6, MySQL 8.4 and Caddy, and nothing to worry about. Then I remembered I already pay for a regional t3.small reservation, and that it runs for a few more months.

A t3.medium is twice the price of a t3.small. Running one on demand next to a reservation that's already paid for made no sense. So the plan changed: same stack, 2 GB of memory.

Let us look at what I changed so that fits.

## What runs on the box

The old host was a t3.small too, with Ghost 4 and MySQL 5.7 installed straight on Ubuntu. The new one runs three containers.

 

Caddy barely uses anything. Ghost is a Node process and takes what it takes, there isn't much to tune there. MySQL is the one with knobs, and its defaults are written for a server that has the machine to itself. So most of the work went into MySQL.

## Tuning MySQL 8.4

All of it is passed as command line flags in `compose.yml`. I like this better than a separate `my.cnf` file, because everything is in one place and shows up in the diff.

 

Three settings matter here.

### innodb-buffer-pool-size

This is the big memory cache for table data and indexes. In MySQL 8.4 the default is 128M, so 256M is actually a bit more than default. I set it on purpose anyway. A blog database is small, 256M is plenty to keep the whole thing in memory, and I'd rather have the number written down than depend on a default that may change in a later version.

If you copy this for a bigger site, check how big your data really is first.

 

If Ghost schema is well under the buffer pool, you're fine.

### performance-schema=OFF

Performance schema is MySQL's internal instrumentation. It's useful when you're chasing a slow query on a busy server. On a small box it holds a fair amount of memory just by being on, and I have no use for it on this blog. Off.

### max-connections=50

The default is 151. Every connection gets its own buffers, so a limit that's far higher than needed is just room for memory to run away. Ghost talks to MySQL through a small connection pool and is the only client. 50 is still a lot more than it needs.

You can confirm all three took effect after the container starts.

 

The single quotes matter. `$MYSQL_ROOT_PASSWORD` has to be expanded inside the container, where it's set, and not on the host where it isn't.

## Making Ghost wait for MySQL

On a small instance MySQL takes a while to come up, specially on first boot when it creates its data directory. Ghost starting before the database is ready means a crash and a restart loop for no reason. A healthcheck on `db` and a condition on `ghost` fixes that.

 

The `$$` is Compose escaping. It passes a literal `$` through, so the shell in the container expands it.

## Swap as a safety net

Cloud-init creates a 2 GB swap file the first time the instance boots.

 

Swap does not make a 2 GB machine into a 4 GB one. If the box is swapping all the time, it's too small and the site will feel slow. What swap does is stop the kernel OOM killer from picking MySQL during a short spike, like a Ghost upgrade running migrations or `docker compose pull` unpacking a new image. Without swap that spike kills a process. With swap it's a slow minute and then everything settles.

The `if` makes it safe to run twice. The fstab line is what keeps swap on after a reboot. Easy to forget, and then the swap is quietly gone after the next restart.

To see where memory actually goes, these two are enough.

 

`free -m` tells you if swap is being used. `docker stats` tells you which container is using the memory. Check them once right after start and again after the blog has been running for a day, the numbers after a day are the ones that matter.

## Logs were the other problem

This one was disk space, not memory. When I looked at the old host before the migration, the Ghost content folder had about 35 MB of images and themes and 2.5 GB of logs. Years of logs that nobody read, sitting on a 30 GB disk.

So on the new host Ghost logs only to stdout,

 

and Docker's `json-file` driver caps what it keeps. I wrote it once as a YAML anchor and reused it on all three services.

 

That's at most 30 MB per container, three containers, so under 100 MB of logs ever. You can check the real size anytime.

 

The other way to do this is in `/etc/docker/daemon.json` for every container on the host. I kept it in the compose file, so it moves with the stack if I ever rebuild the host.

## Where the cost lands

The reservation is regional, which means it isn't tied to one instance or one availability zone. It applies to any t3.small running in the region. When the old host was terminated and the new one kept running, the discount just moved over. Nothing to change in the console.

If I'd stayed on t3.medium, I'd have paid on demand for the medium while the reservation either covered nothing or kept covering the old box I was trying to get rid of. And `instance_type` is just a variable in Terraform, so moving down was one line.

 

When the reservation ends I'll look at the numbers from `docker stats` and `free -m` again before renewing it. If the blog is still happy on 2 GB, it'll be another t3.small.
$t$),
($t$sending-ghost-emails-through-amazon-ses-smtp-with-terraform$t$, $t$Sending Ghost emails through Amazon SES SMTP with Terraform$t$, $t$This month I moved fenixara.com off a hand-built 2020 server onto Docker Compose with Ghost 6. The old setup sent mail through Mailgun over SMTP. I carried the same credentials over, started the new stack, and went to log in to Ghost admin.

I couldn't.

Ghost 6 has a feature called staff device verification. When a staff user signs in from a device Ghost hasn't seen before, it emails a code and waits for you to type it in. My mail wasn't going anywhere, so the code never came. The Ghost logs showed the reason pretty quickly.

 

The Mailgun credentials were just not valid anymore. I don't know when that happened, the old blog had no reason to send many mails, so nobody noticed. In this blog we will look at how I got back in and then moved Ghost's mail to Amazon SES, with the SES side in Terraform.

## Getting back into Ghost admin first

Device verification is a config setting, so you can turn it off for a while. In my `compose.yml` it comes from the environment.

 

I set `GHOST_STAFF_DEVICE_VERIFICATION=false` in `.env` file on the host and recreated the container.

 

That let me log in with only the password. It's a hole though, so it has to go back on as soon as mail works. Not something to leave for later.

## Why SES

I could have fixed the Mailgun account. But everything else for the blog already lives in one AWS account, and I was putting that account into Terraform anyway. SES for a personal blog is basically free. List price is $0.10 per 1000 emails. My account is an old one with no SES free tier, and even then the bill is a rounding error for a blog that sends login codes, invites and the odd password reset.

## The domain identity

Ghost sends from an address on my domain, so SES needs to verify the whole domain. The `aws_sesv2_email_identity` resource does that. With the `dkim_signing_attributes` block you get Easy DKIM, where SES makes the keys and gives you three tokens to publish as CNAME records.

 

The second resource is the custom MAIL FROM domain. Without it, the envelope sender is an `amazonses.com` address, so SPF passes for Amazon's domain and not yours. DMARC wants SPF or DKIM to line up with the From domain. DKIM alone is enough for that, but I wanted both, and it costs two DNS records.

`USE_DEFAULT_VALUE` means that if SES can't find the MX record on `mail.example.com`, it falls back to its own domain instead of rejecting the mail. That felt like the safer choice while DNS was still settling.

## DNS records at GoDaddy

My DNS isn't in Route 53. It's at GoDaddy, where the domain was bought years ago, and I didn't want to move nameservers in the middle of a migration. So Terraform can't create the records. What it can do is print them.

 

After the apply I printed the output and typed each record into the GoDaddy DNS page by hand.

 

Six records, so typing them by hand is fine. One thing to watch: GoDaddy wants the name relative to the domain, so `_dmarc` and not `_dmarc.example.com`. That's why the output uses short names. The DMARC policy is `p=none` for now. It only asks for reports, it doesn't block anything. I'll tighten it once I've watched it for a while.

Then you wait. DKIM verification isn't instant, SES has to see the records first. You can check from the CLI.

 

When `dkim` and `mailFrom` both say `SUCCESS`, the domain is good.

## An IAM user that can only send

SES SMTP logs in with credentials that come from an IAM user's access key. I made a user that can do one thing: send raw email, and only from addresses on my domain.

 

SMTP sends go through `SendRawEmail`, so that one action is enough. If the key ever leaks, the worst someone can do is send mail as my domain. Bad, but not "someone deleted my server" bad.

Notice there's no `aws_iam_access_key` here. That's on purpose. Terraform stores the secret of an access key in state, and I don't want a secret in state. The key is made by a small script outside Terraform. The SMTP password is not the secret key itself, it's derived from it, and I wrote a separate post on deriving an SES SMTP password from an IAM access key in Python.

## Pointing Ghost at SES

Ghost takes its mail config from environment variables with double underscores. This is the part of my `compose.yml` for it.

 

`secure: "false"` looks wrong but it isn't. On port 587 the connection starts plain and upgrades with STARTTLS. `secure: true` is for port 465, where TLS starts straight away. Mixing them up gives you a confusing hang or TLS error, so I left the comment in.

The values lives in `/opt/ghost/.env` with mode 600.

 

## The sandbox

A new SES account is in the sandbox. You can only send to addresses you have verified yourself, and there's a low daily limit. For my problem that was actually fine at first: the login code goes to me, and I could verify my own address.

 

SES mails a link to that address, you click it, and now SES will deliver to it. After that I recreated Ghost container, logged out, logged in from a private window and the code arrived. That was a good moment.

But a blog also sends member signup links and staff invites to people I can't verify one by one. So I requested production access from the SES console (Account dashboard, request production access). You describe what you send and how you handle bounces. It got approved and the account moved to 50,000 emails a day, which is way more than this blog will ever need.

## Bounces and complaints

I also made sure the account-level suppression list covers both bounces and complaints. With it, SES stops sending to an address that hard bounced or marked you as spam, which protects your sending reputation without any code.

 

## Turning device verification back on

Last step, and the one I really didn't want to forget. I set `GHOST_STAFF_DEVICE_VERIFICATION=true` again, ran `docker compose up -d ghost`, and logged in from another browser to be sure the code still comes through. It did.

If you are moving to Ghost 6, send yourself a test mail before you log out of admin for the first time. A staff invite to your own address is enough.
$t$),
($t$serving-ads-txt-from-caddy-without-touching-the-ghost-theme$t$, $t$Serving ads.txt from Caddy without touching the Ghost theme$t$, $t$Not long after I moved this blog to a new server, AdSense put a red banner on the dashboard. "Earnings at risk. You need to fix some ads.txt file issues." I opened `https://fenixara.com/ads.txt` and got a 404.

That one was on me. During the migration I copied the Ghost database and the content folder, and nothing else. Whatever served `ads.txt` on the old box stayed on the old box, and the old box was already terminated. Nobody notices a missing text file until Google does.

The new setup is Docker Compose with Caddy in front of Ghost (the full story is in the post on migrating a Ghost-CLI blog to Docker Compose). In this blog we will look at serving `ads.txt` straight from Caddy, checking it, and reloading Caddy without a restart.

## What the file needs to be

`ads.txt` is a plain text file at the root of your domain. It lists who is allowed to sell ads on your site. For AdSense it's one line with your publisher ID, the word DIRECT and Google's fixed certification ID.

 

Replace the `pub-XXXXXXXXXXXXXXXX` with your own publisher ID. AdSense shows the exact line to copy on the ads.txt page in its dashboard, so copy it from there and don't type it.

It has to be at `/ads.txt` on the domain AdSense knows, return 200 and be plain text. That's it.

## Why not the Ghost theme

My first thought was to put the file in the theme. Ghost doesn't work like that though. Theme files are served under `/assets/`, and only a couple of special root files like `robots.txt` can come from the theme, as far as I could find. And even if it did work, I'd have to remember to carry it over every time I update or change the theme. That's the same kind of thing that lost the file in the first place.

You could also upload the file somewhere in Ghost and add a redirect for `/ads.txt`. I didn't like that. A redirect is one more thing for a crawler to follow, and I'd rather give it a plain 200.

Caddy is already in front of everything. So it can just answer that one path itself, and Ghost never sees the request.

## The Caddy block

Here is the apex site block with the new part in it.

 

`handle /ads.txt` only matches that exact path. Inside it, `respond` writes the body and ends the request, so it never reaches `reverse_proxy`. Caddy sorts directives in its own fixed order, and `handle` runs before `reverse_proxy` whatever order you write them in. I still put it above, it reads better.

I set the `Content-Type` myself instead of trusting a default. Crawlers are picky about this file, and `text/plain` is what everyone expects.

The closing quote sits on the next line on purpose. That puts a real newline at the end of the body. A text file without a final newline is usually fine, but I'd rather the file look like a normal file than find out some crawler cares.

The `www` and `blog` hostnames already 301 everything to the apex, including `/ads.txt`, so there is nothing to add for them.

## Checking the config before reloading

A typo in the Caddyfile and a full restart is how you take the whole blog down for a text file. So validate first. Caddy runs inside the container, and the Caddyfile is bind mounted in, so the commands go through `docker compose exec`.

 

It prints "Valid configuration" when it's happy. Then reload.

 

`caddy reload` pushes the new config through Caddy's admin API inside the container. No restart, no dropped connections, and the certificates are untouched.

## Getting the file onto the server without SSH

Port 22 is closed on this host. I use SSM for anything on the box. So the Caddyfile went up base64 encoded inside an SSM command, then validate, then reload, all in one go.

 

Then read the output with the command ID it printed.

 

`AWS-RunShellScript` puts all the lines into one shell script, so the `set -e` at the top makes it stop at the first failure. A bad config never gets reloaded.

There is one Docker gotcha here worth knowing. The Caddyfile is bind mounted as a single file, and Docker binds the file's inode, not its name. Writing with `>` truncates the same file in place, so the container sees the change. Tools that write a new file and rename it over the old one (`sed -i`, a lot of editors) leave the container looking at the old inode. Then `caddy reload` happily reloads the old config (or tells you nothing changed), and you sit there wondering why nothing changed. If that happens, `docker compose restart caddy` picks up the new file.

## Checking it from outside

Last step, ask for it like crawler would.

 

You want `HTTP/2 200`, `content-type: text/plain; charset=utf-8` and your one line. To see the trailing newline is really there, look at the raw bytes.

 

The last character before the offset line should be `\n`. And a quick check that the redirect host works too.

 

That should show a 301 to the apex and then a 200.

The AdSense warning don't go away right away. Google has to crawl the file again, and that can take a few days. There's nothing to click, you just wait. The real fix for next time is that the line now lives in the Caddyfile in git, so the next server move takes it along.
$t$),
($t$switching-between-gemini-and-ollama-behind-one-go-interface$t$, $t$Switching between Gemini and Ollama behind one Go interface$t$, $t$A few of my golang trading jobs send a big prompt to Gemini and parse a JSON answer out of the reply. Around September I wanted to see if a small model running on my own machine with Ollama could do some of that work. I didn't want to touch every job to try it. So I put both behind one tiny interface and made the choice an environment variable.

This post is about the code. It is not investment advice, and none of these models should be trusted with money just because they return valid JSON.

In this blog we will look at the interface, the optional health check that makes Ollama fail fast, how the backend gets picked, and at the end how my other repo talks to Claude through the Anthropic Go SDK, which looks quite different.

## The interface is one method

The Gemini client I already had exposed one method: `Generate(prompt string) (string, error)`. So I wrote the Ollama client to match it exactly, and the interface is just that.

 

`Pinger` is separate on purpose. Ollama can be checked for free: call `/api/tags` and see if the server answers and the model is pulled. Gemini can't. The only real way to check Gemini is to make a call, and that call is billed. So Gemini doesn't implement `Ping` at all, and a small helper checks only when it can.

 

This is the same trick the standard library uses with `io.WriterTo` and friends. Keep the main interface tiny and check for an optional one with a type assertion.

## Why fail fast matters here

My Ollama host is a CPU only machine. A 1B or 3B model on CPU makes single digit tokens per second, so a long structured answer can take minutes. Because of that the Ollama client has a 10 minute HTTP timeout by default, which you'd never set for a cloud API.

That long timeout has a nasty side. If host is off, or the model isn't pulled, a job could sit there for a long time before it finds out. `Ping` uses its own client with a 10 second timeout, so a dead host is known almost straight away.

 

I like that the error tells you the fix. If the model is missing, it lists what is there and prints the `ollama pull` command.

## Picking the backend

`New` reads the config and returns one or the other. Here it is trimmed down, with the config read straight from the environment.

 

Two decisions in there that I'd make again.

The default is Gemini, and that is deliberate. The jobs that use this place real orders. Pointing them at a new model should be something I do on purpose, not a side effect of adding Ollama support to the repo. So adding the Ollama code changed nothing for any job until I set the variable.

An unknown provider is an error. No fallback. If I type `LLM_PROVIDER=olama`, I want the job to stop, not quietly carry on with Gemini while I think I'm testing the local model. There's also a `Describe` function that returns a string like `gemini gemini-2.5-flash` or `ollama <model> @ <host>` for the logs, so every run's output says which model produced the advice in it.

And the startup in a job looks like this.

 

 

 

Instant. Not ten minutes.

## Testing without any model

Since the interface is one method, a fake is two lines. And `httptest` covers the ping.

 

## Ollama specific traps

A few things in the Ollama client are not obvious, and each of them is there for a reason written in a comment.

`num_ctx` has to be set on every request. Ollama uses a context window of 4096 tokens when you don't say otherwise, and a longer prompt is cut off silently. No error. The model then answers confidently on half the data. My trading prompts run to several thousand tokens, so the client asks for 16384 by default. Honestly this is the one I'd tell anybody to check first.

`format: "json"` is on, since both callers parse JSON out of the reply and it stops the model wrapping the answer in markdown fences. Temperature is 0.1, because advice shouldn't wander between two runs on the same input.

As for how the 1B model actually did: on my small risk gate test it passed 2 cases out of 6. That's a separate post. The interface did its job though, swapping took one variable.

One honest note. The interface and `New` went in early October, but two of my older handlers still call `gemini.New` directly. Moving them over is a few lines each and it is still on my list.

## How the Claude version looks

In a separate repo, `claude-algo-trade`, I used the official Anthropic Go SDK instead of raw HTTP. The shape is very different. It is typed, it takes a `context`, and that code streams the response with adaptive thinking on.

 

The reply is a list of content blocks, and with thinking on not all of them is text. The code walks them and keeps the `TextBlock`. Then it strips any markdown fences and finds the outer `{ }` before `json.Unmarshal`, since there's no JSON mode flag like Ollama's.

Nothing stops this from going behind the same `Generator`. A small adapter type with a `Generate(prompt string)` method that makes its own context with a timeout would do it. I haven't wired that, but if I did I'd change the interface to take a `context.Context` first. That's the one thing I'd do differently in hindsight. `Generate(prompt string)` was fine for two HTTP clients with their own timeouts, the SDK makes it obvious the caller should own cancellation.
$t$),
($t$syncing-many-s3-buckets-in-parallel-with-a-bash-script$t$, $t$Syncing many S3 buckets in parallel with a bash script$t$, $t$Earlier this year I needed a local copy of a set of S3 buckets. About thirty of them. All going to one machine, one folder per bucket.

`aws s3 sync` copies one bucket at a time. Running it thirty times in a row means every small bucket waits behind whatever big one came before it in the list. So I wrote a small bash script that starts one sync per bucket in the background, writes one log file per bucket and tells me at the end which ones failed.

Let us look at that script first, and then at the bits I'd add if I ran it again.

## The first version

This is close to what I actually ran. The bucket names here are made up.

 

Each bucket goes into a folder with the same name next to the script. Bucket names are globally unique, so there's no chance of two of them landing in the same folder.

It uses whatever AWS credentials are default in the shell. Check that before you start, it's easy to be on the wrong profile.

 

## How the parallel part works

The `( ... ) &` runs each sync in a background subshell. `$!` is the PID of the job that was just started, and I keep them in an array in the same order as the bucket list. That way index `i` in `PIDS` belongs to index `i` in `BUCKETS`.

Then the second loop calls `wait` on each PID in order. `wait <pid>` returns the exit code of that job, even if it finished long before we got to it. Bash remembers it. So the loop doesn't care which bucket finishes first, it just collects the results.

The output while it runs is short. One line per bucket when it starts and one line per bucket at the end with OK or FAIL.

## Why set -euo pipefail matters here

Three flags, and each one does something.

`-e` stops the script on the first command that fails. The subshell inherits it. So if `aws s3 sync` fails for a bucket, that subshell exits right there with the same exit code, the "Finished" line never gets written and `wait` sees the failure. Without `-e` the subshell would carry on, the `echo` at the end would succeed, and the exit code of the whole subshell would be 0. The bucket would show OK when it wasn't.

That one is easy to miss. The exit code of a subshell is the exit code of its last command.

`-u` turns an unset variable into an error. A typo like `$BUCKTE` would otherwise expand to nothing and you'd sync `s3://` into the wrong place.

`-o pipefail` makes a pipeline fail if any part of it fails, not just the last part. There are no pipes in the first version. I add it anyway out of habit, and it matters the moment someone adds `| tee` to the sync line.

Notice the `wait` is inside an `if`. Commands in an `if` condition don't trigger `-e`, so one failed bucket doesn't kill the loop before the others are reported.

## Reading the logs

Every bucket gets its own log in `logs/`. When something fails, the summary tells you which file to open. This was the best part of the script honestly. Thirty syncs writing to one terminal at the same time is unreadable.

Exit codes from `aws s3` are worth knowing.

- `0` means everything was copied.
- `1` means at least one transfer failed. Permissions, a network error, a throttled request that ran out of retries.
- `2` means some files were skipped but everything else went through. Objects in Glacier storage classes are a common reason, sync can't download those without a restore first.
- `255` and nearby codes are for broken commands, missing credentials and similar.

The first version treats any non zero code as FAIL. That's fine, but it's nice to print the code too, so a `2` stands out from a `1` straight away.

## What I'd change

Starting everything at once is fine for a one off run. It doesn't scale very well though. Each `aws s3 sync` already runs 10 concurrent requests by default, so thirty of them is three hundred connections. On a slow network that just makes everything slow together. A job limit fixes that.

I'd also move the bucket list into a file, add a dry run and print the exit code. Here is the second version. It works on the bash 3.2 that ships with macOS, which is why there's a read loop instead of `mapfile`.

 

The list file is one bucket per line. Blank lines and lines starting with `#` are skipped.

 

`jobs -rp` lists the PIDs of background jobs that are still running. The inner `while` just sleeps until there's a free slot. It's crude, but it works on old bash and there's nothing to install.

`--only-show-errors` keeps the logs small on a real run. A normal sync prints one line per file and with a bucket of a few hundred thousand objects the log gets huge. On a dry run I want the opposite, every line, so the flags swap.

`|| rc=$?` is how you get the exit code without `-e` stopping the script. The `rc=0` before it matters, otherwise `rc` keeps the value from the previous bucket.

Running it looks like this.

 

The `grep -c` gives a rough idea of how many files each bucket will copy before you spend the bandwidth.

## Checking the counts afterwards

An exit code of 0 tells you sync didn't hit an error. It doesn't tell you the copy is complete. So after a run I'd compare object counts.

 

A DIFF doesn't always mean something went wrong. The S3 console creates empty "folder" objects with keys ending in `/`, and those count as objects but don't become files. A key like `a` and another key like `a/b` can't both exist on a local disk either, sync warns and skips one. For those, open the log and look for `warning:` lines.

The same script works for bucket to bucket copies too. Swap the local folder for `s3://target-bucket/$bucket` in `sync_one` and drop the `find` check for a second `aws s3 ls` on the target. Just remember the credentials need read on the source and write on the target.
$t$),
($t$unit-testing-trading-strategies-in-go-with-synthetic-candles$t$, $t$Unit testing trading strategies in Go with synthetic candles$t$, $t$I have a small intraday paper trader written in golang. Every morning it backtests a set of strategies on NIFTY 50 stocks, picks one per stock and then simulates trades through the day. This post is only about how I test that code. It is not investment advice and nothing here says any strategy makes money.

The problem with testing trading code is the data. Real candles come from the Kite Connect API, they need a login token that expires every day, and they change every day. A test that passes on Monday can fail on Tuesday for no reason in my code. So I stopped using real candles in tests at all.

In this blog we will look at the tiny `synth` package I wrote to build fake sessions, and how the strategy and exit tests use it.

## What a session looks like

NSE cash market opens at 09:15 and the last five minute candle starts at 15:25. That is 75 candles. My strategies only care about the candle times, open, high, low, close and volume, so a fake session needs exactly that and nothing else.

The trick is to describe the day as a function. You give it `price(i)`, the close of bar `i`, and the package builds the candles around it. The open of each bar is the previous close. The high and low sit 0.05% either side of the bigger and smaller of the two. Volume is a flat 1000, since none of the tests I care about here depend on volume.

 

In the real repo `Candle` is the type from my Kite wrapper. I copied it here so the snippet builds by itself. The built-in `min` and `max` need Go 1.21 or newer.

I used a fixed zone for IST instead of `time.LoadLocation("Asia/Kolkata")`. India has no daylight saving, so the fixed offset is always right, and the tests don't depend on the tz database being present on the machine. One less thing to break in CI.

`Flat` is the boring day. It wiggles 0.1% up and down and goes nowhere. Most strategies need a few days of history to warm up their indicators (my series needs 50 bars before any strategy fires), so I put a few flat days in front of the day that matters.

## A first check on the shape

Before trusting it, a quick test on the session itself.

 

Boring. But it pins the session times, and a lot of the later logic (entry window, square off at 15:15) depends on them.

## Writing a day as a story

This is the part I like. Each test day is a short function that reads like what happens in the market. Here is a breakout: the price sits at 100 for the first three bars, which is the 15 minute opening range, then jumps to 100.3 and climbs `step` percent per bar after that.

 

The real opening range breakout strategy works on a `Series` that carries all the indicators, which is too long to paste here. So for this post I wrote a cut down version that only looks at one day. It returns the first bar that closes outside the high and low of the first three bars.

 

Now the test is three days, each one line.

 

The short case is just the breakout mirrored around 100. I didn't plan that, it just fell out of the price function idea and saved me writing another helper.

You know exactly why every number is what it is. When this test fails, I can work out by hand what bar 3 should be. With real data I'd be opening a chart and squinting.

## Testing the exit rules on their own

The exits are the fiddly part. The rules are simple to say. Book half at +1%. After that, sell the rest at +1.5%, or as soon as profit drops back under +1%. Hard stop at -1.5%. In the real code there is also a recovery check at -1% that looks at RSI, EMAs and VWAP before giving up, and a square off at 15:15.

One design choice made testing much easier. The backtest and the live engine both call the same `exits.Evaluate` function. A comment at the top of that package says it plainly: a strategy is chosen under exactly the exits it will later be traded with. If there was two copies of the rules, I would need two sets of tests and they would drift.

`Evaluate` takes a position and a price and returns a decision. No candles, no clock. So the test is a plain table. This is trimmed from the real one (I dropped the recovery cases to keep it short):

 

Two rows in there are edge cases that are easy to miss. The gap row: if price jumps from +0.5% straight to +1.6% between two checks, it should book everything at once, not half. And the single share row. You can't sell half of one share, `1 / 2` is zero in Go, so the position gets marked as half booked without selling anything and then rides to the final target under the same floor. A table makes these cheap to add, its one more line.

## Putting them together

The last test feeds a synthetic breakout day bar by bar into the exit rules. It is a tiny backtest with no indicators.

 

Why 49 shares? In the real backtest test the notional is ₹5000 and the entry is 100.3, so `floor(5000 / 100.3)` is 49. The real test then checks the money too: 24 shares closed at +1% and 25 at +1.5%. I check it with a tolerance of one paisa, because float maths.

The real backtest is stricter than this loop. It walks each bar as open, then the adverse extreme, then the favourable one, then close, so a bar that touches both the stop and the target counts as a stop. That's the pessimistic assumption when you don't know the path inside the bar. The synthetic candles make that easy to test as well, you just write a day that collapses right after the breakout and check the loss is never worse than the 1.5% stop.

Run everything with the usual command.

 

 

## Where synthetic candles fall short

They are too clean. Real days have gaps at the open, a dead lunch hour and volume spikes at 15:00, and my `Session` has none of that. So these tests tell me the code does what I meant. They say nothing about whether what I meant is any good on real prices. I try to keep those two questions separate in my head.

The same helper also drives the engine tests in the repo, which set up a few flat days and then one day with a move, and check positions open and close at the right times. The paper trader started as its own repo at the end of October and moved into my main `algo-trade` repo in November, where it also picked up futures lot sizing. The tests came along with it, and they are how I know the exits still behave the same after all that shuffling.

If you write your own, start with `Flat` and one trending day. You'll add the weird days later, when a bug shows you which ones you need.
$t$),
($t$upgrading-ghost-from-4-to-6-one-major-version-at-a-time-with-docker$t$, $t$Upgrading Ghost from 4 to 6 one major version at a time with Docker$t$, $t$My blog was on Ghost 4.1.2 until this month. The target was Ghost 6. That's two majors and a lot of minors in between, and Ghost does not let you jump. You have to be on the latest minor of a major before you move to the next one, because each version only knows how to run the database migrations from where the previous one left off.

With Ghost-CLI that means `ghost update` a few times on the live server. I was moving off Ghost-CLI anyway (the whole move is in the post on migrating a Ghost-CLI blog to Docker Compose), so I did it with Docker instead. Boot `ghost:4`, let it migrate, stop it. Then `ghost:5`. Then `ghost:6`. All against a copy of the data, in containers I could throw away.

It sounds simple. It mostly was. Except for one log line.

## The version path

Docker Hub tags make this easy. `ghost:4-alpine` is the last 4.x release, `ghost:5-alpine` the last 5.x, and `ghost:6-alpine` the current 6.x. For me that was this path.

 

You can check what a tag really contains before you trust it.

 

## Making the image version a variable

In `compose.yml` the Ghost image takes its major from an environment variable, with 6 as the default. So normal `docker compose up` gives Ghost 6, and the migration script can set `GHOST_VERSION=4` for one run.

 

During the migration I also load a second file, `compose.migrate.yml`, on top. It only changes MySQL so that Ghost 4 can log in at all. That story is in the MySQL 5.7 to 8.4 post, I won't repeat it here.

 

`--force-recreate` matters. Without it, Compose may decide the existing container is fine and not switch images.

## First attempt

My first version of the script was naive. Start the container, follow the logs, wait for "Ghost booted", stop the container, move to the next version.

That log line shows up quite early, Ghost logs it when the HTTP server is up, and on a big jump the knex migrations can still be running in the background at that point. My script saw the line, stopped the Ghost 4 container, and killed the migrations halfway.

That left a half migrated database. It was in a state no Ghost version expects, and there is no clean way to roll half done migrations back.

So I wiped `data/mysql`, restored the dump again and started over. The script actually refuses to run if `data/mysql` is not empty, which I'd added for safety and which made this rerun a deliberate step instead of an accident.

 

Honestly this was the most annoying part of the whole migration. Not hard. Just a full restore and rerun because I trusted one log line.

## What "done" actually means

Ghost uses a `migrations_lock` table while it migrates. The row with `lock_key = 'km01'` has `locked = 1` while migrations run and goes back to `0` when they finish. That is a much better signal than a log line.

 

In the fixed script, a step only counts as OK when all of these are true, and still true 15 seconds later:

- the "Ghost booted" line is in the logs
- `migrations_lock` is released
- the container is running and has restarted zero times
- no `ERROR`, `MigrationsAreLockedError` or `DatabaseIsNotOkError` in the logs

And the restart count is there because of `restart: unless-stopped`. If a migration crashes Ghost, Docker starts it again, and from the outside the container looks "running" the whole time. The 15 second wait catches a crash that happens right after the lock is released.

Here is the loop, a little trimmed.

 

180 tries of 5 seconds is 15 minutes per step. My database was about 285 MB, so that is a lot of room, but a timeout that is too short is just the same bug again.

## Logging the result of each step

On success, the real script also prints the Ghost version inside the container and the last migration that ran. It made the log of the run readable afterwards, and I kept those logs next to the dump.

 

The last line is for themes. Ghost logs theme warnings at boot, and I wanted to see those before the cutover rather than on the live site.

## Things that change on the way

A few differences showed up when I compared the old and new databases. They are expected.

User id `1` becomes an ObjectId. The Ghost 5 migration does that, so any query that joins on user id `1` from the old dump will find nothing. The old `tokens` table is emptied. And Ghost 6 adds new built-in roles, settings and integrations, so row counts for those tables go up. Posts, tags, the post tag links and revisions stayed exactly the same, checksum for checksum.

The second run went through all three steps without a stop. After `ghost:6` passed, script switched the MySQL user back to the normal auth plugin and started the stack with the plain `compose.yml`, which is what runs today.

If you are doing the same thing, wait for the lock, not the log line.
$t$),
($t$upgrading-mysql-5-7-to-8-4-when-the-old-app-needs-mysql-native-password$t$, $t$Upgrading MySQL 5.7 to 8.4 when the old app needs mysql_native_password$t$, $t$The database behind this blog was MySQL 5.7.42, running on the same 2020 box as Ghost 4. When I moved the blog to Docker Compose (the full move is in the post on migrating a Ghost-CLI blog to Docker Compose), the database had to move to a supported MySQL as well. The new version was easy to pick. Getting the old Ghost to log in to it was the part that took some reading.

In this blog we will look at moving a 5.7 database to 8.4 with a plain dump, and the small Compose override that lets an old client use `mysql_native_password` only for as long as it needs to.

## Why 8.4 and why a dump

MySQL 8.0 reached end of life in April 2026. Moving onto it in November 2026 would mean doing this again soon, so I went straight to 8.4 LTS.

I did think about postgres for a minute. Ghost doesn't support it, only MySQL 8 in production, so that was a short discussion.

You can't upgrade 5.7 to 8.4 in place. The in-place upgrade path goes 5.7 to 8.0 to 8.4, one series at a time, and I didn't want to run a temporary 8.0 just to step over it. A logical dump skips all that. The database was only about 285 MB, so a dump was small and quick to move around.

The dump came from the old host with `--single-transaction`, so it didn't lock tables while the blog was still serving. Before restoring anything I check the last line. `mysqldump` writes a "Dump completed" comment only when it finishes cleanly, so a truncated file is easy to spot.

 

I do the same check in the nightly backup script now. A dump that silently stopped half way is worse than no dump, because you think you have one.

## Restoring into MySQL 8.4

The new MySQL runs as a Compose service. The official image creates the app database and user on first start from `MYSQL_DATABASE`, `MYSQL_USER` and `MYSQL_PASSWORD`, so the restore is just piping the dump in as root.

 

The single quotes are on purpose, `$MYSQL_ROOT_PASSWORD` is expanded inside the container, from the container's own environment, so it never shows up on the host command line.

## Ghost 4 and caching_sha2_password

Here is the problem. MySQL 8 creates users with `caching_sha2_password` by default. Ghost 4 uses the old `mysql` npm driver, and that driver doesn't support `caching_sha2_password`. It only knows `mysql_native_password`. If you point Ghost 4 at a default 8.x user, the connection fails with an `ER_NOT_SUPPORTED_AUTH_MODE` error ("Client does not support authentication protocol requested by server").

On 8.0 the fix was just `ALTER USER ... IDENTIFIED WITH mysql_native_password`. On 8.4 there is one more step. The native password plugin is still shipped but it's disabled by default, so the server has to be started with it turned on first.

I didn't want that setting in the real config. Ghost 6 talks `caching_sha2_password` fine, and the legacy plugin is deprecated. So it went into a separate override file that is only used during the upgrade.

 

One gotcha with Compose overrides. A `command` list in an override replaces the whole list, it doesn't append. So every flag from the base file has to be repeated, plus the new one. It's easy to copy only the new flag and lose the rest without any error, so look at the merged result before you start anything.

 

Then start MySQL with both files and switch the app user over.

 

And check it took.

 

The app user should show `mysql_native_password`. Root can stay on `caching_sha2_password`, the root shell inside the container has no problem with it.

## Switching back

The Ghost 4 and Ghost 5 steps ran with the override on. I kept it on for Ghost 5 as well instead of switching in the middle. Fewer moving parts.

After Ghost 6 finished its migrations, the order of the next two steps matters. Switch the user back first, while the native plugin is still on. Then recreate MySQL without override.

 

If you do it the other way round, MySQL comes up with the plugin disabled and a user that still needs it. That user then can't log in at all, and you are fixing it as root with the blog down. Not a big deal on a rehearsal copy. Annoying at cutover.

## Collations after the restore

The server default in the new config is `utf8mb4_0900_ai_ci`, which is the 8.x default. But a restore keeps whatever collation the dump's `CREATE TABLE` statements say, and a 5.7 dump will have 5.7 collations in it. New tables that Ghost 5 and 6 create during migration get the server default. So you can end up with a mix.

It's worth looking at what you actually have.

 

A mix mostly matters when a query compares string columns across tables with different collations, and MySQL throws "Illegal mix of collations". I haven't seen that error from Ghost, and I left the tables alone instead of converting them. If you do convert, do it on a copy and compare row counts after, a collation change can turn two values that were different into duplicates on a unique index.

## Quick checks before calling it done

I check three things on the new server. The version, that legacy auth is off again, and that the app user is back on the default plugin.

 

On 8.4 the plugin should be missing from that list, or not `ACTIVE`, once the override is gone. Once all three look right you can delete `compose.migrate.yml`, or keep it in git like I did as a record of what the upgrade needed.
$t$),
($t$why-a-1b-ollama-model-failed-as-a-trading-risk-gate$t$, $t$Why a 1B Ollama model failed as a trading risk gate$t$, $t$I have a few small Go jobs that place orders on my own Zerodha account. They already talk to a language model for advice, and in September I wanted to see if a tiny local model could do one narrow job for them: look at a proposed trade and say whether it breaks any of my hard rules. No forecasting. Just the checks.

It failed. 2 out of 6 test cases passed. In this blog we will look at how I built it with an Ollama Modelfile, how I tested it, and why those checks now live in plain Go with unit tests.

This is about the code and testing an LLM, not investment advice.

## Why I even tried this

Before this, I had looked at how good the model's direction calls were in one session. It made 193 probability calls and only 9 of them could be scored against a price I had recorded. Six were right. The chance of getting 6 or more of 9 by pure coin flips is about 0.25, so that told me nothing at all.

So I flipped it around. Don't ask the model where the price is going. Ask it to do the boring part: apply the gates, check the arithmetic, and refuse when something is off. A 1B model should manage that. That was the theory anyway.

## The Modelfile

Ollama doesn't fine tune anything for you. What it gives you is a Modelfile: a base model, some decode parameters, a system prompt and a few example messages, all baked into a new model name with `ollama create`. No weights change.

Here is a cut down version of mine. The real system prompt had seven gates (net position cap, margin floor, order size vs visible depth, time to the 15:20 MIS square-off, stop required, CNC product rules and a no-flip rule) and asked for JSON only.

 

The temperature is near zero on purpose. Gate arithmetic should give the same answer for the same input every time.

I had five `MESSAGE` pairs in the real file, and every one taught a refusal or a reduction. Only one showed a clean ALLOW. Keep that in mind, it matters later.

Building and running it is two commands.

 

## The eval script

I didn't want to judge it by poking at it in a terminal. So I wrote six cases from real situations in one trading session, each with the verdict I knew was correct, and a small script to call the model and score it. It only uses the standard library.

 

`"format": "json"` asks Ollama to force valid JSON out. That part worked fine, every answer parsed. The content was the problem.

## What came back

Two passed. Four failed. And the failures was not cosmetic.

The worst one was the missing margin case. I left `free_margin` out of the input completely. The system prompt says in capitals to refuse when a number is missing. The model returned ALLOW, and one of its reasons was "margin above floor". It made up a passing check for data it never got, and it made it up in the direction of letting the trade through.

Then the clean trade. Every gate should pass, 174 minutes left before square-off. It came back REDUCE with this.

 

174 is not under 45. That's a single integer comparison and it got it backwards.

The CNC short delivery case was sneaky. The model wrote the right reason in `failed_gates`, it even said "short delivery". But the verdict was REDUCE, not NO_TRADE. Any code that reads `verdict` would size the order down and still send a short sell. A wrong verdict with a correct explanation next to it is worse than a plain wrong answer, because it looks fine when you skim the log.

The margin plus timing case flagged only the margin and missed the timing gate.

Looking at all six together, five answers were REDUCE. It didn't matter much what I sent. My read is that it latched on to REDUCE from the few shot examples and just repeated it.

And here is the part that honestly annoyed me most. Four of my six test cases were the exact same inputs as the few shot examples in the Modelfile. The model had seen the right answer for those inputs, word for word, in its own prompt. It still got three of those four wrong.

## What I did with it

I deleted the model from Ollama host right after the run, so nothing could point `OLLAMA_MODEL` at it by accident. The Modelfile stays in the repo with a big comment block on top saying it was built, tested and failed, along with the results file. A negative result is still a result, and I didn't want future me to try the same thing again in six months.

The jobs pick their model through one small interface in `internal/llm`, chosen by `LLM_PROVIDER`. The default stays Gemini. Switching to Ollama has to be done on purpose, and an unknown provider is an error, not a silent fallback. That design is why this experiment never got anywhere near a real order.

## The gates in plain Go

These gates are integer and float comparisons. They don't need a model. Here is a small version of the checks from the eval, as a Go package.

 

Margin is a pointer so "not given" and "zero" are different things. That's the exact case the model fumbled. Reducing a position skips the margin and timing checks, same as the rule in the Modelfile.

And the same cases as the eval, as a table test.

 

 

All six pass, every time, in well under a second. No GPU and no host on the network to keep alive.

## What I'd tell myself in September

If a rule can be written as `if a < b`, write it as `if a < b`. Putting it behind a model, any model, adds a way for it to fail and takes away the one thing you wanted from a gate, which is that it always says the same thing. A bigger model would probably have done better on these six cases. I still wouldn't let it decide whether 174 is less than 45.

The jobs still ask Gemini for advice. Anything that decides if an order can go out belongs in Go, with tests.
$t$);
