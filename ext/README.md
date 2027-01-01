# gruby extension SDK

The SDK follows [gperl's XS workflow](https://github.com/goccy/go-perl/tree/main/xs)
and the [gphp extension commands](https://github.com/syumai/go-php/tree/main/ext).
Build an extension once and reuse the directory with multiple applications.
Start with the [worked example](../examples/ext).

## Commands

```sh
gruby ext sdk ./sdk
gruby ext build -I ./include -o myext.grubyext myext.c libhelper.a
gruby build -ext myext.grubyext -o app main.rb
```

The first command exports the [header](sdk/include/ruby.h) and entry adapter
for inspection or editor integration. Compilation always uses the bundled
SDK. Use an identifier as the file stem. For `myext.c`, define
`void Init_myext(void)`, then use `require "myext"` in Ruby.
Additional header paths (`-I`) and static archives are optional. Compile
archives for the same target as the extension, using PIC for native builds.

Repeat `-ext` for additional packages. It works with `build`, `run`, `test`,
`test -c`, `rack build` and `rack run`. Put the extension options first
on run commands. Passing a C file directly recompiles it for that invocation.
Run and uncompiled test commands build a temporary executable.
Standalone builds omit extension package directories from the guest filesystem.

## Cross-compile native modules

For a C source, set `GOOS`, `GOARCH` and `CC` to match the target.
On Linux cross builds, specify `GRUBY_TARGET_LIBC` as `glibc` or `musl`.
Point `GRUBY_LD` and `GRUBY_OBJCOPY` at the corresponding tools if the
default linker and objcopy target the host. Each tool variable names
one executable. Use a wrapper script for additional compiler options.

```sh
export GOOS=linux GOARCH=arm64 GRUBY_TARGET_LIBC=glibc
export CC=aarch64-linux-gnu-gcc GRUBY_LD=aarch64-linux-gnu-ld
export GRUBY_OBJCOPY=aarch64-linux-gnu-objcopy
gruby ext build -o demo.grubyext demo.c
GRUBYNATIVE=load gruby build -ext demo.grubyext -o app main.rb
```

gruby inspects the compiler output, relocatable object and shared library
before publishing the package. The Go link mode also needs a working
target cgo toolchain. Gems that run extconf.rb should be packaged on
the target platform first. Pass the resulting SDK package to `-ext`
when building the application elsewhere. The
[offline cross-build test](../scripts/test-cross-load.sh) uses a local
Debian compiler image and runs a glibc arm64 executable under Docker.
Other libc and architecture combinations need separate runtime testing.

## Build CRuby gems from source

The guest stays on wasm32-wasi, including for Rack and standalone tests.
The build follows [gperl's SDK approach](https://github.com/goccy/go-perl/blob/98469560e8d967bddbb5c710f672078a6c3ad5ed/internal/gperl/xs.go).
RubyGems extracts a verified source archive and a build Ruby runs extconf.rb.
The generated Makefile compiles the gem's C sources against gruby headers.
The packager combines the objects with a small adapter. No host CRuby
executable or libruby is embedded or required by the app.

Install Ruby with RubyGems and mkmf, make, a C compiler, ld and
(on Linux) objcopy. Use `GRUBY_RUBY` to select the build Ruby. Only run
trusted build scripts. Only the packaging step needs a host Ruby.

```sh
gruby ext build -o password.grubyext bcrypt@3.1.22
gruby ext build -o mask.grubyext websocket-driver@0.9.2
gruby build -ext password.grubyext -ext mask.grubyext -o app main.rb
GRUBYNATIVE=load gruby build -ext password.grubyext -ext mask.grubyext -o shared main.rb
```

Or use the [tested lockfile](../compat/gemext/sdk/Gemfile.lock):

```sh
gruby ext build -lock Gemfile.lock -o gems.grubyext
gruby build -ext gems.grubyext -o app main.rb
./app
./app licenses -strict
```

To select only named gems, append their names after the options.
This also allows explicit opt-in to partial packages. Each requested gem
must resolve to one supported version in the lockfile. Platform variants
of the same version share the verified source gem. The build rejects
missing names, ambiguous versions and conflicting source checksums.

```sh
gruby ext build -lock Gemfile.lock -o selected.grubyext nokogiri openssl nio4r prism
```

The automatic native lockfile selection covers bcrypt, bcrypt_pbkdf, ed25519, erb, escape_utils,
fast-stemmer, fast_blank, jaro_winkler, levenshtein, murmurhash3,
puma 8.2.1, racc 1.8.1, rdiscount and websocket-driver. Puma builds the upstream HTTP
parser with SSL disabled. The SDK stores its request and body as guest
references and keeps the callback table on the host. This does not enable
Puma worker threads or replace the Go Rack server.

Racc runs the upstream C parser with SDK adaptations for integer identity,
error tokens and Ruby control flow. The parser calls back into the Wasm
interpreter for live parse tables, lexer tokens and reductions. Large
parses can exceed the per-call SDK descriptor and reference limits.
Other entries are not packaged. Check the selected
versions in gruby-extension.json. Use gems.txt for Ruby dependencies.
Supply checksums, pass `-pins extensions.lock` or request `-resolve`.
Explicit `name@version` inputs use RubyGems digests or [bundled pins](../internal/gruby/native/defaults.lock).
Local .gem files are trusted directly. Other mkmf gems can be tried
explicitly when their methods fit the SDK. Rebuild older host-CRuby
packages before passing them to this version of gruby.

### Original sources for the 13 explicit Rails profiles

The [Rails extension checklist](../docs/rails-c-extensions.md) records the
tested APIs and limitations of each profile. For these pinned gems, gruby runs
the original extconf.rb and compiles the complete mkmf object list. It checks
the original files under ext, src, include and wasm before and after the build.
The package records hashes in `licenses/<gem-version>/UPSTREAM.sha256` and
the object list for each feature in `gruby-extension.json`.

SDK headers adapt Ruby C API calls at compile time. The linker can discard
unregistered host-only code. Each profile exposes selected methods to Wasm
CRuby. Native code runs with host privileges in both modes. Only build and
run trusted gems. Run `sh scripts/test-rails-extensions.sh` to verify the
manifests against fresh extractions and exercise the profiles together.

### Nokogiri memory readers and SAX

Select the 1.20.0 source gem explicitly. This partial implementation is
excluded from automatic lockfile selection. The gem's own extconf and
mini_portile2 build libxml2 2.13.9 and libxslt/libexslt 1.1.43 from its
archives with the gem's patches. Both modes bind these libraries privately.
The isolated schema validator still uses a separate in-memory build of
libxml2 without network or filesystem resolution. The build needs a C
toolchain, tar with xz support, patch or git, pkg-config and zlib headers.
Use compatible zlib, iconv and, when detected, liblzma on the target.
The SDK reports the document parser's versions and patches. The executable's
`licenses` command includes the bundled XML library notices.

```sh
gruby ext build -o readers.grubyext nokogiri@1.20.0
GRUBYNATIVE=link gruby build -ext readers.grubyext -o linked main.rb
GRUBYNATIVE=load gruby build -ext readers.grubyext -o shared main.rb
```

The package loads the gem's original `nokogiri.rb` and connects its
extension loader to the SDK. The adapter calls Nokogiri's XML and HTML4 memory readers and HTML4 entity
lookup. It copies markup, text and the first diagnostic into the guest,
including XML comments and processing instructions outside the root.
If recovery turns a misplaced XML declaration into a processing instruction,
the snapshot preserves that node for XPath. Creating a new instruction with
the reserved target `xml` still raises an error. A malformed `xmlns:` prefix
passed to `create_element` remains accessible as an ordinary attribute on
the Ruby node. The SDK omits it from the serialized snapshot so it cannot
declare a namespace.
The XML reader lets libxml2 detect the encoding from the input bytes
unless the caller supplies one. HTML4 defaults to UTF-8. The guest
snapshot uses UTF-8. Native parsing always uses NONET.
With `DTDATTR`, the adapter copies simple unprefixed defaults from the
internal subset within the expansion budget. It preserves explicit values
and leaves external DTD loading disabled in the native parser.
The SDK keeps entity references in the DOM by default. With NOENT it
copies simple internal replacements already parsed by libxml2. Nested
references are unsupported. The replacement budget is twice the input
size, with a minimum of 64 KiB and a maximum of 1 MiB. Recovery mode
discards references from the partial tree if libxml2 reports an entity
loop or the SDK cannot safely perform a requested expansion. Check
`Document#errors` for diagnostics. Strict parsing raises an exception.
For results larger than the SDK string buffer, the parser writes markup
and text directly into a mutable guest buffer, up to 2 MiB for markup
and 1 MiB for text. If
necessary, the guest retries using the reported lengths. Other operations such as XPath still have their own
result limits.

The SDK retains the guest input for HTML4 and for XML with a DOCTYPE.
On first access to `internal_subset` it reparses the bytes in memory,
calls the upstream element, attribute and entity declaration getters, and
copies values into guest objects. No libxml pointers escape the call.
`DTD#validate` uses libxml2 with an explicit in-memory subset. Validation
of an unedited XML document preserves its original entity references.
Validation messages share a 32 KiB buffer. Creating an entity updates the
guest declaration table but does not rewrite the serialized subset.

With explicit `DTDLOAD` or `DTDVALID`, the DOM adapter reads a sibling
DTD through the guest filesystem and exposes its declarations through
`external_subset`. The document URL may specify a file or a directory
ending in a slash. A standalone SYSTEM declaration can supply general
entities. With `NOENT`, referenced external parsed entities can also
supply UTF-8 XML from sibling files. Files must be regular files under
64 KiB each. Expose only guest files that the application may include in
the result. The native parser receives memory input without a base URI,
external loading flags or a network loader. Nested loads, combinations
with internal overrides and applying external default attributes remain
unsupported. DOM validation uses the supplied in-memory DTD.

Explicit XInclude processing reads local XML or text through the guest
filesystem. No guest path is passed to libxml2 for loading. Each included
file must be valid UTF-8 and smaller than 64 KiB. When a local file is
missing, the adapter can insert the children of a matching fallback
element. Detached XML subtrees retain inherited namespace bindings for
XPath queries. Applications enabling
XInclude should only expose files they are willing to include in the
result. Recursive XInclude loading and XPointer are unsupported.

Clearing NONET explicitly allows XInclude and XSD import reads from a
guest `TCPServer` bound to `127.0.0.1` or `localhost`. The SDK resolves the
listener in the VM's own table, even when host TCP grants are configured.
It never follows redirects, resolves host DNS or passes remote URLs to a
native loader. The guest HTTP client accepts status 200 with no transfer coding and
a payload smaller than 64 KiB. The packaged XML parser does not support
FTP, so FTP URLs never open a guest connection.
The upstream network tests therefore measure guest connection attempts.
They do not monitor arbitrary host traffic from native code.

Nokogiri's CSS parser translates selectors to XPath. The SDK reparses the
snapshot with libxml2 for document and node queries, registers Nokogiri's
built-in XPath functions, and uses its result conversion. String variables
and namespace bindings are scoped to one query. XML searches default to
the root namespace declarations. Passing an explicit hash replaces those
bindings. XPath document results reuse the guest document and namespace
results copy the prefix and URI before libxml2 frees the result.
Large node sets cross the bridge in pages of at most 48 entries.
A one-use token identifies the next page in the same VM. Starting a new
query discards any unfinished result. Each page must fit the SDK frame.
The gem handles mixed CSS and XPath searches on fragments. The adapter
maps positions inside a private wrapper back to guest nodes.

`XML::XPathContext` retains the context node, namespace bindings and
variables in the guest. Registering a nil binding removes it. An XPath or
CSS handler is scoped to one evaluation. Callback arguments can be strings,
numbers, booleans and node sets. Node results refer to members of the input
sets by index. The native side checks the indices before returning nodes to
libxml2. Foreign nodes and namespace nodes cannot be returned. A handler
can run another query or raise a Ruby exception. The native stack unwinds
before the guest exception propagates.

Resumable calls normally pass containers as opaque Ruby objects. The
adapter uses `GrubyExtension::CallbackArray.snapshot` for arrays that
must be read by native code. Long callback queries and large input documents are
copied into separate single-use slots in the current VM (up to 1 MiB each). The adapter sends large
argument lists in batches. Each argument still has to fit in one SDK
frame. Calls accept up to 512 arguments and 512 returned node references.

Node objects keep their line numbers, attributes and namespace data in Ruby.
XML queries account for leading newlines omitted with the XML declaration.
The adapter enables libxml2's large line numbers and caps them at 65535
if the document was read with `nobig_lines`. Rebuilding a snapshot can
change line numbers after edits.
The SDK resolves both paths in one snapshot for the upstream `xml_node.c`
comparison. The same source provides `encode_special_chars` on attached
and detached nodes. `Nokogiri::Slop` uses the gem's Ruby decorator.
Document children include explicit DTDs in their parsed position relative
to preceding comments and processing instructions. The gem supplies the
Ruby Document, Node, NodeSet and fragment APIs. The SDK implements a subset
of editing operations on these snapshots and uses libxml2 for element and
attribute serialization. When moving siblings between documents, the
adapter materializes subsequent subtrees before their positions change.
When adding text to a trailing text node or inserting a sibling next to
a text node, the SDK calls the corresponding libxml2 insertion function
on a temporary tree. If libxml2 merges the nodes, both Ruby wrappers
refer to the surviving text. This follows the linked library's behavior
across versions. The SDK still manages the Ruby tree and its snapshots.
When transcoding HTML4, the SDK updates an existing HTTP Content-Type
meta declaration on a copy via `htmlSetMetaEncoding`.
XML moves reuse the nearest declaration with the same prefix and URI.
If the destination shadows that prefix, the moved element redeclares it.
After edits, XPath lookups index materialized XML elements by their positions
so they can return existing Ruby objects. Rebuilding snapshots can be
expensive on large trees. Paths, attribute identity, text node identity and
namespace inheritance across fragments still have limitations.

The XML memory reader takes version and encoding metadata from libxml2.
Attribute values retain text and entity references as separate child nodes.
Replacing an attribute detaches these children. The guest tracks inherited
`xml:lang`, explicit line numbers and document decorators. Converting XML
elements to HTML uses libxml2's HTML serialization rules for empty elements.
For native Nokogiri documents the SDK extends `ObjectSpace.memsize_of`
to include the estimated size of the tree when materialized. The adapter
reparses the current guest snapshot on demand, calls the upstream
`xml_document.c` size callback and frees the temporary tree. This estimates
the cost of a native tree, which is only live during native calls. It does
not measure resident memory or change the totals in `memsize_of_all`.
Snapshots over 8 MiB, failed reparses and documents with DTD declarations
use the snapshot byte count instead. The DTD fallback avoids following
shared entity declarations in the recursive size callback.

For XML snapshots without a DTD, `remove_namespaces!` calls the original
`xml_document.c` implementation. The SDK holds detached namespace declarations
until the walk finishes and releases them before returning the new snapshot.
Look up nodes again after removal. Existing wrappers still refer to the
previous snapshot. XML indentation uses libxml2 for unencoded documents
without a DTD or numeric references. Other output options remain partial.

HTML4 uses the gem's Document and EncodingReader classes for metadata and
encoding detection. The SDK buffers IO input in the guest before passing
the bytes to the native memory reader. HTML4 snapshots can be serialized
as XML or XHTML through libxml2. Large output uses a separate mutable
guest buffer with a 1 MiB limit.

XML canonicalization uses libxml2 C14N 1.0, exclusive 1.0 or 1.1 on
the in-memory XML snapshot. Exclusive mode accepts up to 256 inclusive
prefixes. A Ruby visibility block runs in the guest before canonicalization
and selects nodes by position. It must leave the document unchanged.
Large selections may exceed XPath or SDK limits. Callback order and
repeated visibility checks can differ from a live libxml2 document.
The adapter rejects snapshots containing a DTD.

The XSD and Relax NG adapters call Nokogiri's original C constructors
and validators with a private build of libxml2 2.13.9 from the pinned
source gem. Building this profile also requires `nm`.
The extra library is linked into the extension in both modes. Its license
and additional dict.c and list.c notices are in `LIBXML2-SCHEMA.LICENSE`.
The build checks that the two schema parsers resolve file reads to the
SDK memory reader and that their private libxml symbols remain isolated.
The loader never changes the host's process-wide libxml settings.

The guest retains UTF-8 snapshots for the grammar, imports and instance
document. Each is limited to 65,535 bytes. Up to 32 structured diagnostics
are returned per call. For XSD, the guest resolves relative `xs:include`
paths against the document URL. The SDK merges declarations with matching
target namespaces and form, block and final defaults. A merged snapshot
is limited to 60,000 bytes. Includes with DTDs remain unsupported.

For `xs:import`, the SDK preserves separate namespaces. Each local import must
name an ordinary file in the same guest directory using an ASCII basename
of at most 255 bytes. Imports may share a dependency. The guest parses
imports with NONET and passes normalized snapshots without DTDs to the
schema compiler. The dependency graph is limited to 16 files and eight
levels. Remote schema locations are hints. The SDK replaces a resolved
URL with a private snapshot key and removes unavailable location hints
from a disposable schema copy. Types from missing imports cannot resolve.
Cycles, symlinks, xml:base and external Relax NG references are unsupported.

The XML reader accepts up to 1 MiB of input. It snapshots
strings at creation and buffers IO in chunks on demand. A native call
replays the buffered bytes and returns up to 96 cursor positions. This
keeps libxml2 pointers local to the call. Reading long documents or
repeatedly requesting fragments can take quadratic time. Individual
fields, attribute sets and fragments must fit the SDK response limit.
The reader supports libxml2 encoding detection and explicit encoding.
Native cursors have external loading, validation and entity substitution
disabled. DTDLOAD and NOENT use the guest preparation described above
and require buffering IO before the first event. DTDATTR is accepted
without applying defaults. The reader reports unresolved entity warnings.

#### HTML5 documents and fragments

The explicit Nokogiri profile uses the source gem's `--gumbo-dev` option.
This includes the bundled Gumbo parser in the object list generated by
`extconf.rb`. Both modes call `gumbo_parse_with_options`, the tree builder
in `gumbo.c` and the HTML output routines in `xml_node.c`. No separate
Gumbo installation is required. The package includes the upstream
`LICENSE-DEPENDENCIES.md` with the Apache 2.0 license for Gumbo.

```ruby
require "nokogiri"
doc = Nokogiri.HTML5("<table><tr><td>tea</table><svg><circle /></svg>")
puts doc.at_css("tbody td").text
puts doc.at_css("circle").namespace.href
fragment = Nokogiri::HTML5.fragment("<p>one<p>two")
p fragment.css("p").map(&:text)
```

The guest stores a UTF-8 XML snapshot. In HTML5 snapshots the SDK escapes
attribute names such as `@click`, `:class` and literal `xmlns:svg` declarations
so the XML parser can preserve them. It escapes the reserved `gruby-html5-`
prefix too. XPath evaluation and HTML output use the original names.
XML output may expose the encoded spelling.

The SDK passes the fragment context and parser limits to Gumbo.
With `max_tree_depth: -1`, Gumbo can reconstruct formatting elements beyond
its usual clone limit. In this mode the SDK uses a 96 MiB allocation arena
for each parse and accepts up to 64 MiB of snapshot markup. Exceeding the
arena raises `ArgumentError`. Conversion still limits tree depth to 512
and attributes to 4,096 per element. Large snapshots use streaming XML
input for XPath queries. The normal libxml2 parsing limits still apply.

Diagnostic transfer is limited to 32 messages and 16 KiB of message
text per parse. The original line numbers for documents use up to 128
paths and 8 KiB of path storage. Other locations can reflect the normalized
snapshot. The SDK preserves simple doctype names, without public or system
identifiers. XML cannot represent every HTML5 name or comment. Some
namespace declarations, large node sets and serialization options still
differ from MRI. Do not rely on this partial profile to sanitize untrusted
markup.

#### In-memory XSLT

`Nokogiri.XSLT(source)` uses the gem's `xslt_stylesheet.c` parser,
transform and serializer with the gem’s bundled libxslt. The SDK retains the stylesheet
source in the guest and recompiles it for each operation. `transform`
returns a document. `apply_to` returns the serialized output. The adapter
preserves the original output bytes for an unchanged result. The input,
parameters and result snapshots must fit the SDK frame.

```ruby
style = Nokogiri.XSLT(<<~XSL)
  <xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
    <xsl:param name="label"/>
    <xsl:template match="/"><out><xsl:value-of select="$label"/></out></xsl:template>
  </xsl:stylesheet>
XSL
params = Nokogiri::XSLT.quote_params(label: "tea & coffee")
puts style.apply_to(Nokogiri.XML("<doc/>"), params)
```

Parameters are XPath expressions. Use `quote_params` for literal strings.
The SDK accepts up to 64 parameter pairs. Stylesheet imports and includes
are rejected before compilation. Per-transform security preferences deny
file and network reads and writes and directory creation. System EXSLT
functions, math and date modules are registered once per native module
in libxslt's process-wide registry. Ruby handlers registered with
`Nokogiri::XSLT.register` stay in the guest and are invoked through a
per-transform lookup. Native transforms do not have a Wasm instruction
budget or a hard cap on intermediate libxslt allocations. Use trusted
stylesheets and apply host resource limits.

#### SAX callbacks

The XML and HTML4 SAX adapters compile Nokogiri's original C callbacks.
The SDK drives libxml2 incrementally and queues events during each native
call. Ruby handlers run after the call returns. PushParser retains a native
context per open stream in the VM. Call `finish` to release it. Abandoned
streams count toward the 32-stream limit until VM shutdown. File input
comes from the guest filesystem.

External SAX entities are disabled by default. Only enable
`replace_entities` for trusted XML. It allows reads of regular files
in the guest, even when a declaration is unused. A separate libxml2
push parser identifies SYSTEM identifiers in the prolog. Ruby resolves
paths from the guest working directory and supplies UTF-8 data for
general entities and simple parameter entities. The SDK rejects URL
schemes and symlinks. It leaves the host resource loader unchanged.
Each request accepts up to 32 paths, with at most 1 MiB per file
and 4 MiB of replacement data per stream. The event limits below
also apply to expanded text.

XML attribute substitution supports
plain internal entity values without nested references. Streaming SAX input is bounded
at 16 MiB in total and 1 MiB per input page. The native file helper
still caps file reads at 1 MiB. Each native call can buffer 4 MiB of
event text and 131,071 entries including metadata. The guest reassembles large SAX
strings from slices of up to 32 KiB before invoking Ruby callbacks.
The remaining event metadata must fit the SDK response limits.

Encoding aliases and error observers are VM-local. The adapter delivers
libxml2 notifications after native calls return.

Run `sh scripts/test-nokogiri.sh` from the repository root after `make gruby`.
The script validates both modes and checks the license reports.

### OpenSSL primitives

Build the checksum-pinned source gem explicitly with OpenSSL 3 development
headers and pkg-config. Both modes require compatible libssl and libcrypto on the target.
Include any separately distributed system libraries in your license review.

```sh
gruby ext build -o crypto.grubyext openssl@4.1.0
GRUBYNATIVE=link gruby build -ext crypto.grubyext -o linked main.rb
GRUBYNATIVE=load gruby build -ext crypto.grubyext -o shared main.rb
```

The guest can read the host's current `OpenSSL.fips_mode` and reassign
that same value. Assigning a different mode raises `OpenSSL::OpenSSLError`
because the default properties are shared by the host process.
On X.509 certificate decode failure, `CertificateError#errors` carries the
diagnostics drained from the native error queue. A manually constructed
`OpenSSLError` returns `nil` from `#errors`.

The adapter registers upstream KDF, HMAC, cipher, random
and comparison functions. It supports PBKDF2, HKDF, scrypt, HMAC.digest, random
bytes, fixed-length comparison and one-shot AES in GCM, GCM-SIV, CCM, OCB, CBC, CTR, ECB,
CFB, OFB and padded key wrap modes, subject to the linked provider and
the SDK frame limit. For CCM and OCB the adapter calls the upstream
`ossl_cipher.c` setters. Configure `auth_tag_len` before processing data
and supply the exact `ccm_data_len` for CCM. GCM decryption requires a 16-byte tag. Call `update`
once and append the result of `final`. A failed GCM authentication returns
no plaintext and raises `AuthTagError` on `final`. The Ruby wrapper normalizes digest names and
finishes authentication before returning plaintext. Incremental HMAC
and Digest objects buffer input in the guest. The upstream C extension
replays it in a fresh native context on each digest. XOF reads regenerate
the prefix through the requested offset, up to 65,535 bytes total.
The input must fit one SDK call. For scrypt the SDK limits `N * r` to
262,144 and `N * r * p` to 1,048,576. The linked provider may enforce
lower limits. The generated bindings coerce the argument of
`OpenSSL::Random.random_bytes` with `to_int` and both arguments of
`OpenSSL.fixed_length_secure_compare` with `to_str` before the SDK
borrows guest memory. A conversion can call back into Ruby and replace
an earlier argument.

The BN adapter uses upstream `ossl_bn.c` for arithmetic, shifts, modular
operations, random values and primality checks. The guest stores signed
integers and handles coercion, formatting, comparison and marshaling.
The native call accepts up to three 16,384-bit arguments as signed hex.
Each call frees its BIGNUMs and BN_CTX before returning to Ruby. The
CONSTTIME flag is forwarded to libcrypto for operands that request it.
Guest conversions and the complete Ruby call have no constant-time
guarantee. Prime generation is capped at 1,024 bits. Congruence options
require an ordinary prime of at least 32 bits, a power-of-two step from
2 through 256 and an odd residue below that step.

The package reads PEM and DER keys. Supply a password as a string or
a block for encrypted keys. Password callbacks never prompt on the host.
The upstream PKCS#8 and traditional PEM exporters accept AES-128-CBC,
AES-192-CBC and AES-256-CBC. A cipher argument requires a password.
Calling `private_to_pem` or `private_to_der` without arguments returns
unencrypted key material. The upstream PKey methods support RSA generation (default
2,048 bits), generation progress blocks, provider parameters, signatures,
verification, public-key encryption, decryption and shared-secret derivation.
The adapter accepts only `rsa_padding_mode`, `rsa_pss_saltlen`, `rsa_mgf1_md`
and `rsa_oaep_md` as operation controls. It also supports named-curve EC key
generation and selected raw keys, subject to the linked OpenSSL provider.
The guest holds DER copies, including private bytes for private keys.
The upstream `ossl_pkey.c` methods implement `encapsulate` and
`decapsulate` with the linked provider. The OpenSSL 3.5.10 tests exercise
EC and X25519 DHKEM and ML-KEM-768. Additional round trips cover
ML-KEM-512 and ML-KEM-1024. The returned ciphertext and shared secret
are binary strings in guest memory.

For `PKey.generate_key("HMAC", key: bytes)` the guest retains a frozen
copy of the raw key. The SDK creates a provider key for each signing
call and invokes the upstream signing method. HMAC keys support
`raw_private_key` and signing with a digest. Public key export, private
DER export and PKey verification are unavailable for these keys.
`PKey#compare?` passes decoded public keys to the gem's comparison function.

`PKey.generate_parameters` uses the gem's generator and progress callback.
It accepts named EC curves, DSA sizes of 1024, 2048 or 3072 bits and DH
sizes from 512 to 4096 bits with generator 2 or 5. It also accepts DH
groups ffdhe2048, ffdhe3072 and ffdhe4096. Provider restrictions still
apply. Parameter-only DH and DSA objects store DER separately from public
and private keys. The adapter uses `ossl_pkey_dh.c` to read components,
export DH parameters and check them. TLS servers use automatic DH selection
unless the server sets `SSLContext#tmp_dh=` or provides a `tmp_dh_callback`.
Explicit parameters take precedence. The callback requires libssl's deprecated
DH callback API. When libssl requests parameters, the SDK resumes guest Ruby
with the socket and libssl's export and key length arguments. It retains the
returned DH parameters for that connection. `SSLSocket#tmp_key` uses
the gem's accessor.

The EC adapter calls the original `ossl_pkey_ec.c` for curve listing,
key checks, group properties, point conversion and point operations.
It reconstructs groups and points from guest data for each call. Key
generation requires a named curve. The four-argument group constructor
accepts prime fields. Custom parameters and nonnegative scalars are
limited to 80 bytes each. Binary-field construction and array arguments
to `Point#mul` are unavailable.

When the source gem detects the HPKE API, the adapter uses the original
`ossl_hpke.c` for base-mode suites, key generation, encapsulation,
authenticated messages and export. Each VM can have up to 128 live sender
and receiver contexts combined. Call `close` on each context when finished.
VM teardown releases any remaining contexts. The guest holds a handle
and the provider retains the message sequence state. A context cannot be
copied or transferred between VMs. Output must fit the SDK string arena
(64 KiB including scratch space).

`OpenSSL::PKCS12.create`, `.new`, `#to_der` and `#set_mac` use the
upstream `ossl_pkcs12.c`. Creation accepts up to 64 additional certificates
within the SDK frame limit. Import returns the private key, certificate and
CA chain to the guest when present. The password protects the serialized
bundle. The decoded key remains accessible to the guest. Import does not
establish trust in the enclosed certificates.

`OpenSSL::Netscape::SPKI` uses the gem's `ossl_ns_spki.c` to handle
signed public key and challenge requests. It accepts DER and Base64.
The guest stores the public key, challenge and signed DER. Changing the
challenge or public key on a signed request preserves the existing
signature until the next call to `sign`, so the change can be detected
by `verify`. As in the source gem, `to_pem` returns Base64 without headers.

The PKCS#7 adapter calls the source gem's `ossl_pkcs7.c` to parse DER,
BER and PEM, read and write S/MIME, sign and verify messages, encrypt and
decrypt envelopes, and export DER, PEM and text. The guest keeps a DER
snapshot of a completed message. Building a signed message one signer at
a time keeps private key bytes in the guest until the signer is released.
The SDK uses libcrypto to fill the signer and recipient metadata. Envelopes
accept AES-128-CBC, AES-192-CBC and AES-256-CBC. The adapter limits each list
of certificates, recipients or signers to 64 entries within the frame limit.
Streaming and partial signatures are unavailable. Verification shares the
guest store and callback handling described below. Use the boolean result
of `verify` before consuming `data`, since a failed check can also return
message bytes.

The OCSP adapter builds the original `ossl_ocsp.c` for certificate IDs,
nonces, status insertion, validity checks, DER output, signing and
verification. The guest stores encoded values. An unsigned basic response
keeps up to 128 changes with absolute timestamps and fixed nonce bytes.
The SDK replays these changes on temporary libcrypto objects, so a copy
can be modified independently. A verification call accepts up to 64
intermediates, 64 trust anchors and 64 CRLs within the SDK frame limit.
Only certificates supplied by the guest store are trusted. Store callbacks
run in Ruby between verification passes and receive the current certificate,
error code and depth. The callback view omits the full chain and CRL.
The adapter performs no responder discovery or network requests.

The SDK also handles ASN.1, X.509 names, attributes, selected extensions,
certificates and signing requests. X.509 extension setters update a
temporary native extension and return fresh DER to the guest. Verifying a signature with a supplied
public key does not validate a certificate chain or a hostname.

Config reads files and resolves includes in the guest. The native parser
receives bounded in-memory data. The bundled default config has an empty
custom OID section and loads no host configuration modules. Select the
adapter explicitly with `-ext`. It remains excluded from lockfile auto-selection.

The adapter loads the gem's unmodified `openssl/ssl.rb` and
`openssl/buffering.rb`. The upstream C getters report the negotiated
version, cipher, pending plaintext and, where supported by libssl,
signature algorithms and key exchange group. The upstream C method
`export_keying_material` accepts a label and optional context after the
handshake. The SDK limits the requested output to 16 KiB.
At load time the adapter reads the guest's `OPENSSL_CONF` and follows
`openssl_conf`, `ssl_conf` and `system_default`. It passes only `MinProtocol`,
`MaxProtocol` (TLSv1.2 or TLSv1.3) and `Options` (a comma-separated selection
of `-SessionTicket`, `-Compression`, `ServerPreference` and `-Renegotiation`)
to libssl's `SSL_CONF_cmd` on a temporary context. The resulting defaults
apply within that VM. The adapter ignores unrelated directives such as
certificate paths and provider settings.

The SDK drives libssl through memory BIOs
for handshakes, record IO and shutdown. Client `enable_fallback_scsv` sets
libssl's fallback signaling mode. On servers the SDK forwards libssl's
handshake start event to `renegotiation_cb`, including the initial handshake.
Callbacks cannot reenter the same SSL connection. The host library receives bytes
from the guest transport and never opens a network socket. Each VM has
128 session slots. Close sockets explicitly to release them. Closing only
the transport releases the slot at the next session allocation.

When libssl provides DTLS and the OpenSSL 3.2 event API,
`SSLContext.dtls` and `DTLSSocket` use native datagram memory BIOs.
Connect two guest UDP sockets to each other before the handshake.
The host library never receives a socket descriptor. The guest transport
is limited to virtual loopback and preserves datagram boundaries. The
upstream Ruby wrapper handles deadlines and retransmission with
`event_timeout` and `handle_events`. SRTP profile negotiation is
available when libssl was built with SRTP support. DTLS 1.3 requires
a supporting libssl build. Datagram connections use separate contexts
and do not share the stream session cache.

`SSLContext#add_certificate` registers a certificate, key and optional
chain for each key type. `SSLSocket#add_certificate` can override these
before the handshake. Replacing a certificate clears its previous chain.
The adapter uses the libssl default security level unless the context
sets a level from 0 to 5. The same level applies when registering a
certificate and when configuring the connection. `ecdh_curves=` is an
alias for `groups=`.

The raw SSLContext default is VERIFY_NONE. For peer authentication, call
`set_params`, supply the expected `hostname` and add trusted certificates
to an X.509 store or use a guest CA file. The default store reads
`SSL_CERT_FILE` from the guest when present. It has no host trust roots.
A context loads its guest CA file during setup. An explicitly shared store
receives those certificates too. `Store#add_path` scans hash-named PEM
files in the guest directory when called.

`X509::Store#verify` and `StoreContext#verify` pass trusted certificates
and untrusted intermediates separately to libcrypto. Each call builds a
fresh store, verifies the chain and copies DER results back into the VM.
The upstream `ossl_x509store.c` getters supply the error code, message and
depth. The standalone verifier accepts up to 256 anchors, 256 CRLs and
64 intermediates within the SDK frame limit. Purpose, trust, verification
time and flags apply to both standalone and TLS verification.

`X509::CRL` and `X509::Revoked` use the upstream `ossl_x509crl.c` and
`ossl_x509revoked.c` for DER output, extension insertion, signing,
verification and serial lookup. `Store#add_crl` copies the signed list into
the guest store. Enable `V_FLAG_CRL_CHECK` to check the leaf or combine
it with `V_FLAG_CRL_CHECK_ALL` to check the chain. The SDK does not
download distribution points.

Standalone verification supports `Store#verify_callback=` and a block
passed to `Store#verify`. Each callback runs in the guest after libcrypto
returns. The SDK verifies the same inputs at a fixed time and replays
earlier decisions, checking the preverification result, error and depth.
This costs one extra verification pass per callback, up to 128 callbacks.
A callback's context expires on return. A TLS client can use
`SSLContext#verify_callback` or the store's verification callback.
The SDK uses libssl's retry mechanism to pause verification, pass a
snapshot of the current certificate and chain into the guest and resume
with its decision. Server-side verification callbacks are unsupported.

For SNI and ALPN, libssl pauses at ClientHello while guest Ruby selects
the server context, credentials and protocol. The SDK limits each
extension to 16 KiB and checks that the selected protocol was offered.
Each SSL connection owns its callback state. The upstream C accessor
returns the negotiated protocol.

When a server requests a client certificate, libssl can suspend the
handshake. The guest `client_cert_cb` receives the socket, can inspect
`client_ca` and can supply a certificate and private key or decline with
`nil`. The SDK resumes the same connection after the callback. The upstream
C getters expose both Finished messages and session reuse status.

`SSLSocket#session` returns a snapshot. The SDK uses the upstream
`ossl_ssl_session.c` initializer for live sockets and for PEM or DER input.
It calls the same file's copy, comparison, ID, time, timeout and export
methods. Ruby holds a frozen DER string and converts timestamps to and
from seconds. Each call releases its temporary native session references.
Changing a snapshot does not change the socket. Session data and text
exports contain secrets. Keep them out of logs.

Set `SSLContext#session_cache_mode` to `SSLContext::SESSION_CACHE_CLIENT`
before creating sockets to share a client-side libssl cache across connections
using that context. Each connection keeps its own verification store and
callback state. The upstream `ossl_ssl.c` methods configure the cache, read
`session_cache_stats`, add or remove entries and set the client session. The SDK resolves a guest
snapshot to the matching cache entry before calling `session_remove`.
The VM supports 128 client or server caches in total with up to 128 entries each. It reclaims
unreferenced contexts on subsequent cache allocations or at VM shutdown.

The SDK queues up to 128 new or removed sessions per operation and calls
`session_new_cb` and `session_remove_cb` after libssl returns. For protocol
errors, `SSLError#errors` contains libssl error strings captured before
the callbacks run. Teardown does not invoke Ruby callbacks.

A server with a fixed certificate can reuse its libssl context across
connections. Client and server caches are separate. Each server context
gets a random session ID context by default. Set `session_id_context` before
setup to choose an explicit namespace. `flush_sessions` expires entries
using libssl. On an internal miss the SDK invokes `session_get_cb` with
the socket and binary ID, checks the returned ID and passes the session
to libssl for validation.

Assign a session to `SSLSocket#session=` before connecting. The SDK
only offers it when the client uses `VERIFY_NONE` without hostname or
callback verification. Clients that verify peers perform a fresh handshake,
as a DER snapshot lacks the guest's trust and hostname policy. Keep peer
verification enabled for authenticated connections. Servers requiring client
authentication, per-socket identities or SNI/ALPN callbacks also perform a
fresh handshake.

The tests cover explicit trust, an untrusted peer, hostname mismatch,
certificate expiry, missing and signed CRLs, revoked peers, callback
rejection and a client certificate
callback that runs only when the server requests credentials.

After `make gruby`, run `sh scripts/test-openssl.sh` for both modes.
The [Rails integration test](../docs/rails-c-extensions.md) also exercises
Active Support key generation, message signing and encrypted messages.

### nio4r byte buffers

`gruby ext build -o buffer.grubyext nio4r@2.8.1` compiles the upstream
in-memory ByteBuffer operations. The adapter uses inline storage in Wasm
linear memory and validates offsets on each call. Capacity is limited to
16384 bytes. The wrapper iterates through native indexed reads, keeping
block execution in Ruby. Selector and Monitor use the gem's Ruby sources.
The read_from and write_to methods retain the extension's buffer position
checks and use guest read_nonblock and write_nonblock for IO. The package
does not expose host descriptors or libev. TCP and UDP endpoints are
[local to one guest](../docs/runtime.md#database-and-gem-adapters). The
full upstream suite uses cooperative tasks for accept and selector wakeup.
For guest TLS streams, build both gems together with
`gruby ext build -o streams.grubyext nio4r@2.8.1 openssl@4.1.0`.
The upstream suite checks readiness with TLS 1.2 and 1.3.
Use `sh scripts/test-nio4r.sh` to check both modes.

### Prism parser

`gruby ext build -o prism.grubyext prism@2.3.0` compiles libprism from
the source gem. The adapter calls its serialization API and passes the
result to the gem's Ruby deserializer. The MRI bindings are omitted.
For Prism 2.3.0 the SDK wraps the native regexp validator. Before
serialization it clears an inferred US-ASCII flag when the pattern
contains non-ASCII comment bytes, matching CRuby's encoding inference.
This applies to both parsing and dumping. The gem sources stay unchanged.
The parser supports default options and freezing the result. File helpers
read bytes in the guest. Filepath metadata and custom parser options are
unavailable. Serialized output must fit the SDK frame.
The parse_success? and parse_failure? predicates use libprism directly
without allocating a serialized tree.

Run `sh scripts/test-prism.sh` for ASTs, tokens, comments, syntax errors
and serialization in both modes.

### RBS parser

Build RBS alongside Prism with
`gruby ext build -o types.grubyext rbs@4.4.1 prism@2.3.0`. The application
also needs the logger and tsort gems. The package compiles RBS's parser,
lexer and serialization sources together with its C wrapper for WebAssembly.
The wrapper runs natively and stores its result per VM. The gem's JRuby
deserializer and location implementation run in the guest. The MRI
extension and Java runtime are not loaded. Inputs must fit the SDK frame.
The guest drains results up to 8 MiB in chunks of at most 60000 bytes.
The package includes the gem's core and standard library type definitions.

Run `sh scripts/test-rbs.sh` to exercise signatures, types, method types,
tokens, locations, parser errors and bundled type definitions in both modes.

### Date calendar validation

`gruby ext build -o calendar.grubyext date@3.7.1` compiles upstream
calendar functions from date_core.c. Integer arguments with years from
-9999 through 9999 and the default reform date use native civil, ordinal,
ISO week and leap-year checks for ordinary field ranges. Other cases,
including explicit reform dates, retain the built-in Wasm date_core.
The native weekday, ordinal and ISO week accessors support Julian day
numbers 0 through 5373484 with the Italian or English reform date.
`sh scripts/test-date.sh` compares both modes with the Wasm implementation.

### MessagePack writer

`gruby ext build -o pack.grubyext msgpack@1.8.8` compiles the upstream
integer, float, container and header writers. The SDK adapter handles
type dispatch and bounded storage. `MessagePack.pack` and `dump` use this
path for simple values, UTF-8 and binary strings, arrays and hashes.
The guest can write packed bytes to IO and StringIO. Options, registered
types and unpacking retain the Wasm implementation. The adapter limits
recursive extension callbacks to 32 nested reads. For a complete string
passed to load or unpack it checks the top-level map32 count before the
Wasm decoder doubles it in a 32-bit word. This check does not cover
streaming input or nested maps.
Run `sh scripts/test-msgpack.sh` for byte comparisons and round trips.

### JSON generation and parsing

`gruby ext build -o generator.grubyext json@3.3.2` builds both upstream
features, json/ext/generator and json/ext/parser. The SDK supplies bounded storage and type dispatch.
The default `JSON.generate` path handles plain arrays, hashes with uniform
string or symbol keys, UTF-8 strings, symbols, small integers, finite
floats, booleans and nil. The upstream writers also accept short nonempty
ASCII strings for indent, space, space_before, object_nl and array_nl.
Default `JSON.parse` uses the upstream parser for valid UTF-8 input under
64000 bytes within SDK limits. Wasm handles parser diagnostics, other
options and unsupported input types. Run `sh scripts/test-json.sh` for both modes.

### BigDecimal arithmetic

`gruby ext build -o decimal.grubyext bigdecimal@4.1.4` uses BigDecimal_mult and VpComp. The SDK converts split components to bounded native
operands and returns the exact product as decimal text. Finite BigDecimal
pairs with up to 1143 significant digits per operand use native ordering,
equality and unlimited-precision multiplication across the wasm32 exponent
range. Wasm handles products near the exponent limits when adding the
component exponents or parsing the result could overflow or underflow.
Precision-limited multiplication also stays in Wasm.

The SDK bounds the discarded tail of `BigMath.erf` before computing
`exp(-x*x)`. When that bound determines the rounded result, BigDecimal
rounds a value in the same interval using the active rounding mode.
This avoids intermediate underflow without changing the exponent range
of stored values or suppressing exceptions in `BigMath.erfc`.
The [regression test](../scripts/test-bigdecimal.sh) checks both modes,
including signed zero, multi-batch carries, exponent limits and all seven
rounding modes.

### Console output and virtual terminals

`gruby ext build -o terminal.grubyext io-console@0.9.6` compiles the
upstream ANSI cursor, erase and scroll methods. Resumable calls send output
to the guest IO receiver. The SDK calls the gem's raw and cooked mode
functions on an in-memory termios value. No host terminal descriptor is shared.

The native profile also ships a guest implementation of `pty`. Use
`PTY.open` for a local terminal pair. The Ruby layer handles buffering,
echo, line endings, window size, input timeouts and block-scoped restoration.

```ruby
require "pty"
PTY.open do |master, slave|
  slave.raw do
    master.write("x")
    raise unless slave.getch == "x"
  end
  slave.puts "ready"
  raise unless master.gets == "ready\r\n"
end
```

With guest processes enabled (`GRUBY_GUEST_PROCESSES=1` in a built app),
`PTY.spawn` can run a guest Ruby child with a controlling terminal. Reads,
writes and mode changes use the existing parent-child message channel.
The normal guest command restrictions apply. There is no host shell or
support for arbitrary external programs. Outside a terminal child,
`IO.console` returns nil and `io/console/size` uses the gem's fallback.

The virtual streams implement a subset of IO. Their backing descriptors
do not support terminal ioctls, descriptor-level redirection or OS job
control. Timeouts and waiting use cooperative scheduling. Terminal input
is byte-oriented and does not implement a full line editor.

Run `sh scripts/test-io-console.sh` for both modes, including mode restoration
after an exception. The upstream suite also exercises interactive child VMs.

### Bootsnap load paths

`gruby ext build -o paths.grubyext bootsnap@1.27.1` enables the upstream
load path cache. The guest enumerates directories and passes names and
directory flags to the C scanner in batches. The SDK uses the upstream
classification logic without opening host paths. The cache store uses
MessagePack. The upstream path and FNV-1a helpers compute cache
locations, version keys and source digests. ISeq and YAML handlers write
32-byte headers and serialized data under the guest cache directory.
The native hash runs in 32 KiB chunks. Records are limited to 1 MiB of
source plus serialized data.

Only entries generated in the current VM are reused. The in-memory
cache tracks up to 64 entries and 1 MiB of source and serialized bytes,
excluding compiled objects. Direct ISeq hits compare the source bytes and
check the mirrored file against the in-memory record. CRuby loads only
the VM-owned copy of the compiled instruction sequence.
The generic handler follows Bootsnap’s file size and modification time
checks, with an optional content check when the timestamp changes.
Files on disk are never deserialized as bytecode. Cross-VM reuse and
POSIX ownership checks remain unsupported.

Run `sh scripts/test-bootsnap.sh` for cache reloads and repeated require.

### Fixed FFI signatures

`gruby ext build -o calls.grubyext ffi@1.17.4` requires libffi and
pkg-config. The adapter uses upstream Library.attach_function, selected
argument converters from Call.c and its libffi dispatcher. By default
the host libc allowlist includes strlen(string), strcmp(string, string),
strspn(string, string), strcspn(string, string), strncmp(string, string, size_t),
memcmp(buffer_in, buffer_in, size_t) and abs(int). Strings must be
NUL-free and at most 32000 bytes. The signed minimum integer is rejected.
The SDK reads scalar sizes and alignment from the gem's Platform.c.
Buffer and MemoryPointer keep storage and slices in the guest. Native
AbstractMemory.c accessors receive an eight-byte scratch area for a single
scalar. A pointer stored by a guest buffer can refer to another guest
object. Integer addresses cannot be dereferenced as host memory.

The SDK also exposes guest operations via the same libc lookup.
`getpid`, `gettimeofday` (null timezone), `read`, `fopen`, `fclose` and
`fwrite` use the VM's process, clock, descriptors and files. File writes
require a guest stream from `fopen`. The `malloc` (up to 16 MiB per
allocation), `realloc`, `strdup`, `free`, `memset` and `memcpy` adapters operate on
guest storage. Freeing an allocation also invalidates its slices. Wasm
memory remains GC managed. Only the VM's libc entries and explicitly
registered libraries are visible via the loader.

To add trusted functions, set `GRUBY_FFI_BINDINGS` to an absolute path to
a JSON manifest when running `gruby ext build`. For example, a C object
exporting `int32_t plus_one(int32_t)` can use the following manifest.

```json
{
  "library": "math_helpers",
  "objects": ["/absolute/path/helpers.o"],
  "license": "/absolute/path/LICENSE",
  "functions": {"plus_one": [["int"], "int"]}
}
```

Compile the objects for the build target with `-fPIC` and add `-flto`
on Darwin for the LLVM partial link. Both link and load include these
objects in the ffi extension. The library name is a lookup key used by
`ffi_lib`. No guest path is passed to a host dynamic loader. Supply a
license file covering the objects for inclusion in the native notices.
Object hashes are recorded alongside those notices.

Each entry gives up to five argument types and the result type. Supported
scalars are char, uchar, short, ushort, int, uint, long, ulong, long_long,
ulong_long, bool, float, double and longdouble. The longdouble bridge
uses decimal text so native padding stays private. Values wider than
64 bits require guest bigdecimal for decoding. Functions may also return void. A
single final buffer_out parameter is supported for a void function writing
to an int64_t pointer. Specify its fixed byte count (1–4096) as a third
field, for example `[["int", "buffer_out"], "void", 16]`. The native
call receives zeroed scratch storage and copies that many bytes back.

A `cstring` argument accepts up to 4095 bytes without embedded NUL.
The bridge appends a terminator. A `cstring` result must be NULL or a
stable, readable C string of at most 4095 bytes. For binary input, use
`bytes` with a final `length` argument, for example
`[["bytes", "cstring", "length"], "int"]`. The guest declares these
types as `:pointer`, `:string` and `:size_t`. The native bridge checks
the requested length against every input, including the terminator
only for C strings. A NULL string argument requires a signature without
`length`. All these arguments are read-only during the call.

Use `"accessors": {"get_i32": ["read", "int"]}` for a function of
the form `int32_t get_i32(void *, int byte_offset)`. A corresponding
`write` function takes a third argument of the chosen type and returns
void. Supported types are int, long_long and pointer. The SDK selects
the cell at the guest byte offset. A generated wrapper calls the
original accessor at offset zero on a local copy of just that cell.
Pointer accessors must only copy the opaque bits.

Use `"records": {"vec": ["double", 2]}` to describe the native layout
of a pointer-free record containing one to eight elements of uchar,
ushort, uint, ulong_long, float or double. For example,
`"swap": [["vec"], "vec"]` passes and returns a struct by value.
Guest type, signature, library, struct, field and layout metadata use
CRuby TypedData records. References are traced by the guest GC. The
record's memory size includes its own field slots, excluding the separate
objects they reference. This storage stays inside Wasm.

The guest uses ffi's StructLayoutBuilder for Struct and Union offsets.
For unions, choose the carrier type for the target ABI. Equal byte
sizes alone do not guarantee the same register convention.

For heterogeneous layouts use `"records": {"item": {"fields": ["char", "int"]}}`.
Each record holds up to eight integer or floating-point fields, excluding
bool and longdouble. The native build checks field offsets and size at
compile time. Returned records have their padding cleared before copying
to the guest. Select `int_as_char` for a function returning a native int
that the guest declares as a signed byte.

A `ref:vec` input points to a temporary copy. Changes are discarded.
Use `out:vec` on one argument to copy its updated fields back to a
writable guest buffer or string. The `interior` return type requires
a `ref:` first argument. It accepts only addresses within that native
copy and returns a slice of the original guest storage at the matching
offset.
A `ref:vec` result must point to readable, stable, pointer-free storage
of the specified size. The guest receives a copy. To expose a native
variable, declare two functions and add
`"variables": {"total": ["get_total", "set_total"]}`. The getter takes
no arguments and the void setter accepts the getter's result type.

An optional `identities` list names unsigned pointer-width integer
functions that return their argument unchanged. This permits a guest
struct reference to round-trip as an opaque token. The special signature
`[["ulong_long"], "echo"]` accepts a cast to a pointer only if the
returned bits match the input. Neither permits host dereferencing.

A synchronous native function may borrow up to two distinct callbacks
on its calling thread. For a C function declared as
`int apply(int value, int (*fn)(int))`, add these entries to the manifest.

```json
{
  "callbacks": {"unary": [["int"], "int"]},
  "functions": {"apply": [["int", "unary"], "int"]}
}
```

The guest can use `callback :unary, [:int], :int` and
`attach_function :apply, [:int, :unary], :int` with a block or callable.
Callbacks accept up to four arguments. They can pass scalars, pointer-free
records by value and previously declared callbacks, or return void. The
compiler generates a typed C function per declared signature. The SDK
suspends the native call while the VM invokes the Ruby callable. The
native function must finish using the callback before returning.

The [ffi integration fixture](../compat/ffi_fixture.py) also demonstrates
a narrow exception for callbacks used by an explicitly linked extension.
The trusted manifest names one companion initializer, registration function
and zero-argument Ruby module method. Compile that object with
[`ffi_extension.h`](sdk/include/gruby/ffi_extension.h) and ffi_c's SDK module
identifier. The guest verifies the packaged library digest and registers
the feature as already loaded. The extension retains a static function
pointer, while the VM holds the Ruby callable until registration is replaced.
The method supplies that callable to the SDK on the calling thread.
A `cstring` callback argument copies a non-null, NUL-terminated string
of at most 4,095 bytes. This path does not support arbitrary address
lookups, concurrent registration or detached worker callbacks.

Add a function name to `nullable_callbacks` only if the C function accepts
a null callback. The SDK rejects calls through incompatible declarations
even when the declaration is available for Ruby signature introspection.

For an opaque identity round trip, declare `token` on one argument or the
return value and the corresponding callback. C receives a null pointer
or a temporary marker. It must never dereference or retain the marker.
The guest keeps the reference. Returning an unrelated address raises an
error. For a pointer variable use `"pointer_variables": {"ref": ["get_ref",
"set_ref"]}`. The SDK verifies the accessor pair with a temporary marker,
restores the original native value and stores the reference in the guest.

A trusted factory returning a stable `int (*)(int)` can be declared as
`"stable_functions": {"get_transform": "unary"}`. The SDK checks that
the result is present and resolves it again on each invocation. The
factory must have no side effects and always return the same function.

Fiddle can use its own Ruby FFI backend after `require "ffi"` if
`fiddle.so` is unavailable. Integer addresses resolve only to guest
objects registered in this VM. A guest cannot load a host shared library
or invoke an arbitrary host address using Fiddle.

For an argument pointing to a table of function pointers, declare
`"callback_tables": {"ops": ["unary", 1]}` and use `ops` as the argument
type. This selects slot 1 (zero-based) in the guest table. The SDK
populates only that slot in an eight-slot temporary native table.
No function pointer bytes cross the VM boundary.

#### Notifications from native helper threads

With `GRUBY_GUEST_PROCESSES=1`, a native function can post integer
notifications from helper threads that it joins before returning.
Declare `"joined_notifications": {"post": null, "subscribe": "trigger"}`
to bind these signatures.

```c
void post(void (*notify)(int), int value);
void subscribe(void (*notify)(int));
void trigger(int value);
```

Only the static C collector runs on the foreign thread. Up to 64 values
are copied per call. After the producer returns, a guest dispatcher
runs each handler in its own cooperative Ruby thread. This supports
notifications that need no immediate reply. The native producer must
never wait for guest code or invoke the collector after the call.
Registration must be repeatable because the SDK reinstalls the collector
before each trigger. Guest handlers stay in their originating VM.
Producers are serialized within an extension because the callback
signature provides no context pointer.

#### Variadic calls and blocking handles

The SDK uses the gem's `VariadicInvoker` to resolve Ruby type/value pairs
and libffi's `ffi_prep_cif_var` for the native call. Only the following
explicit manifest shapes can have variadic tails.

* For callback arguments, include the full argument list in `functions`
  and specify the fixed argument count in `variadic_callbacks`. For
  example, `"variadic_callbacks": {"apply": 1}` changes the declaration
  in the preceding example to `int apply(int value, ...)`. Each tail
  argument must be a separately named callback.
* For functions writing one eight-byte cell per format character, use
  `"format_outputs": {"pack": [["buffer_out", "string"], "void", "id"]}`.
  This declares `void pack(int64_t *, const char *, ...)` and permits
  only `i` (int) and `d` (double). A second supported form takes an int
  between the output and the format and returns int. Each input must
  have at most 32 format characters. Supported codes are `csi` for
  signed integers promoted to int, `CSI` for unsigned 32-bit slots,
  `lL` for long and unsigned long, `j` for int64_t and `fd` for double.
  Both sides validate the length and codes before invoking native code.

* `"owned_string_records": ["copy_text"]` binds a function of type
  `struct result copy_text(int length, ...)` with one trailing C string.
  The returned record must contain a malloc-owned NUL-terminated
  `char *` followed by an int. The input length must match the byte
  count and both strings must fit in 4095 bytes plus the terminator.
  The bridge copies the text and frees the original before invoking Ruby.

For native resources with operations that may wait for each other, a
manifest can bind a constructor, destructor and methods as a group.

```json
{
  "blocking_handles": {
    "channel_open": {
      "close": "channel_close",
      "methods": {"exchange": "char", "exchange_many": "terminated_ints"}
    }
  }
}
```

The constructor takes no arguments and returns a native pointer. Only
a VM-local token reaches the guest. The destructor takes that pointer
and returns void. Methods return char and accept the pointer followed
by either one char or a fixed int and up to 32 variadic ints including
a trailing zero. Each VM holds up to eight resources with two concurrent
operations per resource. Workers use copied arguments. Closing a busy
handle fails, and VM teardown joins workers before releasing resources.
Use only thread-safe native functions with bounded wait times.

Bindings must match the real ABI, respect the declared bounds and never
retain scratch pointers. Native code and the manifest are trusted. Native
globals can be shared across sessions. Arbitrary dynamic libraries,
detached callbacks, arbitrary variadic tails and general pointer arguments
are unsupported.

Run `sh scripts/test-ffi.sh` to verify both modes with and without bindings.

### SQLite in memory

`gruby ext build -o db.grubyext sqlite3@2.12.0` builds SQLite 3.55.0
from the archive shipped inside the source gem. The upstream `extconf.rb`
uses `pkg-config`, a C toolchain and mini_portile2 2.8.9. The CLI fetches
and verifies this build helper separately. Cache both gems before building
offline. The helper stays on the build host. The SQLite engine is statically
linked into each native module and its notice is in `licenses -strict`.

Native memory connections support `dbstat` and read access to
`sqlite_dbpage`. Defensive mode restricts raw page writes. Temporary
storage stays in memory and the engine omits dynamic extension loading.
File URIs use the Wasm SQLite VFS with the URI flag, including `mode=ro`.
Both engines come from the same gem archive. At startup the SDK checks
the native build options and compares the engine version to Wasm.

The adapter extends the original Database and
Statement instances with guest-side handle management. Their classes
stay unchanged. Closing a database invalidates its connection ID and
finishes backups writing to it. Existing statements keep their connection
until they are finalized. VM shutdown closes remaining handles. The
limits per VM are 16 connections, 64 statements and 16 backups.

The native memory profile includes SQLite's [UINT collation](https://github.com/sqlite/sqlite/blob/version-3.49.1/ext/misc/uint.c).
It compares embedded unsigned integers numerically. The SDK copy removes
trailing spaces. Its original notice is included in `licenses -strict`.

```ruby
SQLite3::Database.new(":memory:", extensions: ["uint"]) do |db|
  p db.get_first_value("SELECT 'x9' < 'x10' COLLATE uint") # 1
end
```

The gem's C methods for enabling and loading extensions dispatch to a
per-connection permission flag and the linked initializer. Only the name
`uint` is currently accepted. The constructor disables further loading after
initialization. For an existing connection use `db.enable_load_extension(true)`,
`db.load_extension("uint")` and disable loading in an `ensure` block.
Host library paths and the SQL function `load_extension()` remain disabled.

For statements without callbacks the reactor sends integer handles and
indexed text bindings through the same native frame protocol using a
reusable reply buffer. The upstream C functions handle both `step` and
`bind_param`. After warmup, stepping to completion and binding UTF-8
or ASCII-only text with a small integer index allocate no guest Ruby
objects in the upstream allocation tests. Returned rows and errors use
the ordinary decoder with their own copy of the reply. Other argument
shapes and callbacks use the general bridge.

Default `:memory:` connections and the tested Active Record configuration
use this path. Files, custom VFS, strict mode and unrecognized
options retain the Wasm VFS. On private guest files, the bundled SQLite
uses the [WASI VFS](https://github.com/syumai/ruby-wasm/blob/597be90/wasi_sqlite.c)
for database locks and the WAL index. Connections in the same VM share
the index, which is limited to 32 MiB per database. Mounted files under
`/data` retain dot-file locking and do not support WAL. This distinction
also applies when a native extension package is loaded.

Mixed backups use a temporary Wasm memory
database and the original SQLite backup API for file locking and busy
handlers. A native source is snapshotted at backup creation and must fit
the serialization limit. A native destination is replaced only on DONE,
requires deserialization support and accepts the main schema only.
Native queries are limited to 30,000 SQL bytes and 256 columns.
The native memory database sets SQLite's length limit to 8 MiB.
Rows without callbacks must still fit one SDK frame. Native connections
deny raw ATTACH, DETACH and virtual tables.

With deserialization support, a memory connection can use
`execute("ATTACH DATABASE '/tmp/items.db' AS items")` for an existing
guest file. The SDK opens the file through Wasm and copies the database
into a private in-memory schema using SQLite backup. The host prepares
only fixed memory commands with bound schema names. This supports up to
four attachments, single statements with a quoted path and simple schema
names, without trace or authorizer callbacks. WAL files are unsupported.

Use this with exclusive access to small files. Each database image must
fit the 64,000-byte limit. Changes go back through the guest VFS at
`execute("DETACH items")` or explicit close, outside a transaction.
Other connections do not see live changes. There is no atomic commit
across files. A detected file replacement or data version change prevents
writeback, and an oversized image can prevent detach or close.

Scalar functions, aggregates, collations, trace and authorization use the
upstream SQLite callbacks. Ruby handlers stay in the guest. The native
registration stores a slot number. During evaluation a worker suspends
to call Ruby and returns through SQLite before unwinding an exception.
A guest authorizer cannot permit an operation denied by the host.
Reentering a connection during its callback raises BusyException, with
an exception for interrupt. Reentry is more restrictive while a backup
is active. Busy handlers and concurrent access remain limited.
Callback steps and batches can transfer large text and blob values outside
the 64 KiB message. The suspended worker copies SQLite input into a guest
string during a synchronous SDK call. For a large Ruby result, the SDK
copies the bytes into a temporary native buffer until SQLite has taken its
own copy. Neither path retains guest pointers across callbacks. These
copies are limited to 8 MiB per value and 32 MiB total per step or batch.
Metadata, small inline strings and references still use the bounded SDK
frame. Aggregate step arguments without new wire references can reuse
frame storage between rows.

The memory adapter supports errmsg, errcode, busy_timeout=,
statement_timeout= and extended_result_codes=. Database serialization
requires images that fit a 64,000-byte frame. Deserialization targets
main only and rejects outstanding statements and transactions.

Run `sh scripts/test-sqlite3.sh` for binding, GC, constraints, transaction
rollback, handle lifetime, backup, callbacks and reopening a guest database
file. Run `python3 compat/gem_suites.py --timeout 1800 sqlite3` for the
unchanged upstream tests in both modes.

## Choosing a backend

As in [gperl](https://github.com/goccy/go-perl/blob/98469560e8d967bddbb5c710f672078a6c3ad5ed/internal/gperl/install.go#L219-L250),
select the mode when building the app. One package contains both forms.
Only the selected form enters the executable.

| GRUBYNATIVE | C sources and SDK gems |
| --- | --- |
| `link` (default) | Link native extension objects into the Go executable with cgo |
| `load` | Extract embedded libraries to a private temporary directory and load them via purego |

Both modes execute trusted C in the host process. Link mode shares C globals
and serializes calls per module. Load mode opens a private copy of each
module per VM and closes the handle on release. External dependencies
and host resources may still be shared. Build and deploy on
the same OS and architecture. Loading requires an executable temporary
filesystem. Native code can read and write the guest's linear memory.
Only use extensions you trust with the whole process.

### Per-VM native state

Call `gruby_vm_data(sizeof(struct state), cleanup)` inside a method to
obtain a zero-initialized allocation private to this module and VM in
both modes. Use the same size and cleanup function on each call. Pass
`NULL` if no cleanup is needed. See [the counter](../examples/ext/flags.c)
and its [two-worker test](../scripts/test-callback.py).

The SDK calls `void cleanup(void *data)` once when releasing that VM,
including after an interrupted Ruby callback. Release any nested native
resources there. The SDK frees the outer allocation. Cleanup cannot call
Ruby or other SDK methods. Never store a Ruby VALUE, a guest address, or
a pointer into borrowed memory in this state. Rebuild native packages
with the updated SDK before linking them into an application.

## Linear memory

Like [gperl XS](https://github.com/goccy/go-perl/tree/main/xs), gruby
borrows the current instance's memory for one synchronous native call.
CRuby roots string arguments and prepares writable buffers with
`rb_str_modify` to detach shared storage. The SDK resolves wasm32 offsets
against the current memory base. No Ruby code runs while C holds the view.

Use `RSTRING_PTR` and `RSTRING_LEN` for input bytes. Call `rb_str_modify`
before writing. It raises `FrozenError` for frozen strings. In-place writes
are visible through every Ruby alias. Borrowed strings cannot be resized.
See [Demo.swap_ends!](../examples/ext/demo.c) for a complete example.

For trusted SDK code, `gruby_memory_size()` gives the current byte length,
`gruby_string_offset(str)` locates a borrowed string and
`gruby_memory_at(offset, size)` checks a span before returning a pointer.
Never retain these pointers or offsets, use them from another thread or
write into CRuby object headers. Bounds checks cannot isolate native code.
Rebuild older extensions with `gruby ext build` to enable direct access.
Older packages keep the protocol they were compiled against.

### Arrays and hashes

The [collection API](sdk/include/ruby/objects.h) supports array indexing,
store, push, pop, shift, unshift and clear. Hash operations include lookup,
assignment, delete, clear and iteration. Symbol, string and numeric keys
are distinct. Protocol 6 preserves cycles in input arrays and hashes and
compares container keys structurally. Lookup tracks pairs of ancestors
and limits comparisons to 65,536 per lookup. New cyclic containers built
entirely in C and custom Ruby `hash` and `eql?` callbacks are unsupported.

Protocol 8 packs arrays and hash pairs containing at least eight small
integers into 32-bit words. Repeated values use identity references.
Mixed inputs, unsigned values outside the signed 31-bit range and nested
containers keep the general encoding. Array results containing only
guest references can return a vector of IDs. Each VM keeps one empty
encoder for reuse. Nested calls use separate storage, and cleanup clears
references even if conversion or dispatch raises.

The SDK presents a call-local array of native `VALUE` handles. Writes
through `RARRAY_PTR` and the collection APIs are committed on successful
return. The SDK writes changed slots to the Wasm result buffer using
indices into a rooted object table. CRuby updates the original arrays and
hashes with its own write barriers. Ruby aliases see the changes and
frozen containers reject writes. Reacquire the pointer after any resize.

### TypedData

Register an allocator with `rb_define_alloc_func`. Use
`TypedData_Make_Struct` for a zero-initialized, pointer-free struct and
`TypedData_Get_Struct` to access it. The allocator initializes scratch
storage. On return CRuby creates a TypedData object in the guest and owns
the bytes from then on. On subsequent calls the pointer addresses those
bytes directly in linear memory. Check `rb_check_frozen(self)` before
writing. The SDK checks the extension, type name and struct size. Choose
a distinct type name for each layout.

The guest GC frees the payload. Never store native pointers, undeclared
`VALUE` handles or external resources in it. Custom mark, compact and
free callbacks are rejected. Use a null free callback or
`RUBY_TYPED_DEFAULT_FREE`.

For structs containing Ruby objects, declare each aligned `VALUE` field
once using `RUBY_REFERENCES`, `RUBY_REF_EDGE` and `RUBY_REF_END`. Pass
`RUBY_REFS_LIST_PTR` as the mark function with `RUBY_TYPED_DECL_MARKING`.
Leave references nil in the allocator. Assign them from initialize or
later methods. Use `TypedData_Get_Struct` on each call. The SDK restores
the fields in a temporary copy, keeps references in guest-managed slots
and writes the remaining bytes back with pointer fields zeroed. Changes
are committed at method return or on Ruby exceptions. The copy counts
toward the 64 KiB call workspace. Avoid direct raw payload access and
manual reference slots for these layouts.
See [Flags::Pair and Flags::Counter](../examples/ext/flags.c)
and their [Ruby tests](../examples/ext/both.rb).

## Wasm prelink

Use `gruby ext build -prelink -lock Gemfile.lock -o reactor.grubyext`
with GRUBYNATIVE unset and GRUBY_SDK set to a prepared
[ruby-wasm](https://github.com/syumai/ruby-wasm) checkout. This separate
workflow compiles the [16 tested gems](../compat/gemext) into the Wasm
reactor using CRuby headers. It requires Python 3.12+, make and host Ruby
with YAML during packaging. It does not enable native loading of arbitrary
CRuby extensions.

## API and distribution

The SDK registers nested modules and classes, singleton methods, module
functions and instance methods. Methods can take 0–4 fixed arguments or
use CRuby's `-1` convention with up to 64 arguments. The supported subset
of `rb_scan_args` handles required and optional arguments and a trailing
keyword hash.

The SDK marshals signed or unsigned 64-bit integers, doubles, booleans,
nil, strings, symbols, arrays, hashes and SDK TypedData. Repeated input
references preserve identity. With protocol 10, other positional arguments
can also round-trip as opaque guest references. Ordinary object receivers expose snapshots
of instance variables for simple attribute reads. Strings are treated as
UTF-8 or bytes.

Allow up to 64 KiB each for argument metadata and encoded output. Borrowed
input bytes do not count toward this limit. Calls support 16 levels of nesting,
4,096 array and hash slots across a call and 128 methods per module.
The SDK also uses fixed storage for intermediate values and strings.
See [demo.c](../examples/ext/demo.c). Custom GC hooks are outside the SDK.

The package copies the source directory's `LICENSE`. Include all required
library notices in the package's `LICENSE` before building the app.
Run `./app licenses -strict` to inspect the included manifest and notices.
A missing license triggers review. The check cannot determine whether
the supplied text covers all third-party code.

### Managed references and method returns

Protocol 10 preserves the identity comparison mode of incoming hashes
and distinguishes non-ASCII UTF-8 strings from binary keys. The
[parity test](../scripts/test-native-parity.sh) builds the same C source
against host CRuby and both SDK modes and compares their Ruby output.
User-defined hash and equality methods still require a Ruby callback.

SDK protocol 5 adds guest-managed reference slots to allocated TypedData.
Use `gruby_ref_set(self, index, object)` and `gruby_ref_get(self, index)`
on an existing instance. Keep integer slot indices in the struct. The
guest owns and traces the array, including self-references. Values returned
from a slot are opaque handles valid for the current call, except for
nil and booleans, which retain their Ruby truth values. Return them to
Ruby to recover the original object. Set a slot to Qnil to release it.
The usual 4,096-value and frame limits still apply.

`return gruby_return_call(receiver, rb_intern("reverse"), 0, NULL);`
asks the wrapper to dispatch a public Ruby method once native code has
returned and released memory. The Ruby result or exception goes to the
caller. Nested calls are limited to 16.

For synchronous `rb_funcall`, register a singleton method with
`gruby_define_callback_method(module, "calculate", calculate, 2)`.
The SDK starts a native thread per invocation. Each callback suspends that
thread, runs the method inside the original CRuby VM and resumes C with the
return value. A Ruby exception unwinds the native invocation. VM teardown
wakes and joins all suspended workers in reverse call order.

Protocol 9 forwards Ruby blocks to callback methods. Use
`rb_block_given_p`, `rb_block_proc`, `rb_yield`, `rb_yield_values`
or `rb_yield_values2`. A Proc stays in Ruby and its handle expires when
the invocation ends. These methods can also use `rb_funcallv` and
`rb_respond_to` to call back into Ruby. A block can invoke another
callback method. Exceptions and nonlocal exits such as `break` unwind
suspended calls. Ordinary synchronous SDK methods do not receive blocks.

For long-running native loops, call `rb_thread_check_ints()` periodically.
It unwinds the method if the host has cancelled this VM. To release
method-local resources first, poll `gruby_interrupted()`, release them,
then call `rb_thread_check_ints()`. Cancellation cannot force a blocking
system call or uncooperative native method to return. See the
[HTTP disconnect test](../scripts/test-callback.py).

Callback methods have no direct linear memory access. Integers, floats,
symbols and booleans are available in C. Strings are read-only snapshots.
Other guest objects are opaque references that can be passed back to Ruby.
On opaque arguments, `rb_ary_entry`, `rb_ary_store`, `rb_hash_aref`,
`rb_hash_lookup2`, `rb_hash_lookup`, `rb_hash_aset` and `rb_hash_delete`
dispatch Ruby methods on the live receiver. This preserves custom key
equality, defaults and mutations on exceptions. Overrides of `[]`, `[]=`,
`fetch` and `delete` also run. Use ordinary methods for direct access to
the SDK's local containers.
The 64 KiB input budget includes copied strings and callback replies.
Protocol 7 allows a callback to enter the same module recursively
up to 16 levels. Each suspended invocation keeps a separate native
stack and SDK scratch space. Replies must resume the most recent
invocation in that VM. A different VM can use the linked module while
Ruby is running. Native execution is still serialized per module.
Use `gruby_vm_data` for mutable state shared across nested calls in
one VM and `load` to separate ordinary C globals between VMs.
See [the methods](../examples/ext/flags.c)
and [integration assertions](../examples/ext/both.rb).

New native packages identify the exact SDK header digest and detected
libc family. Gem manifests also record build Ruby and compiler information.
Rebuild on mismatch. Older packages can lack these fields.

At application build time gruby also reads the selected object or shared
library. It rejects mismatched file types and CPU targets, including
ELF word size and byte order. For load mode the extension manifest in
`./app licenses` lists the direct shared libraries and their ELF symbol
version requirements or Mach-O compatibility versions. On a matching
build host, gruby checks numeric glibc requirements and the minimum macOS
version when the host reports its version. The deployment loader resolves
other dependencies. These checks do not establish trust or guarantee
that another machine has the same libraries.
