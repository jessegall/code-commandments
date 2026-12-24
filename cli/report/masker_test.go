package report

import (
	"strings"
	"testing"
)

var acme = Names{Projects: []string{"moon-harbour-6", "Tidal"}, Companies: []string{"acme-freight"}, People: []string{"Robin Vermeer", "rvermeer"}}

// TestEverySortOfSensitiveTextIsReplaced gives each sample the piece that may not come through, whatever stands around it.
func TestEverySortOfSensitiveTextIsReplaced(t *testing.T) {
	for name, sample := range map[string]struct {
		text   string
		hidden []string
		kind   Secrecy
	}{
		"a password in an array":            {`['password' => 'Tulip-42!']`, []string{"Tulip-42!"}, aSecret},
		"a password with a quote in it":     {`$password = 'Tul\'ip42';`, []string{"Tul", "ip42"}, aSecret},
		"a short word for a password":       {`'user' => 'x', 'pass' => 'Tulip42', 'DB_PASS' => 'Rose43'`, []string{"Tulip42", "Rose43"}, aSecret},
		"a name to sign in with":            {`'username' => 'rosamund'`, []string{"rosamund"}, aSecret},
		"a typed secret":                    {`const apiKey: string = "Tulip42";`, []string{"Tulip42"}, aSecret},
		"a secret in Go":                    {"clientSecret := `Tulip42`", []string{"Tulip42"}, aSecret},
		"a secret handed to a call":         {`$client->withToken('Tulip42')`, []string{"Tulip42"}, aSecret},
		"a secret compared":                 {`if token == "Tulip42":`, []string{"Tulip42"}, aSecret},
		"the default of a secret":           {`env('MAIL_PASSWORD', 'Tulip42')`, []string{"Tulip42"}, aSecret},
		"both words of a sign-in":           {`Http::withBasicAuth('robin', 'Tulip42')`, []string{"robin", "Tulip42"}, aSecret},
		"a database sign-in":                {`new PDO($dsn, 'shop', 'Tulip42')`, []string{"shop", "Tulip42"}, aSecret},
		"an exported variable":              {"export STRIPE_SECRET=Tulip42\n", []string{"Tulip42"}, aSecret},
		"a secret in a comment":             {"// the password is Tulip42 on staging", []string{"Tulip42"}, aSecret},
		"a secret in a Dutch comment":       {"# wachtwoord: welkom", []string{"welkom"}, aSecret},
		"a password in quotes in a comment": {"// it's 'Tulip42', the password: 'Rose43'", []string{"Rose43"}, aSecret},
		"a spoken password":                 {"# the password is welkom", []string{"welkom"}, aSecret},
		"an email address above code":       {"// ask jan@klant.nl\nif ($open) {", []string{"jan", "klant"}, anEmail},
		"a secret split over two lines":     {"$key = 'sk_live_4eC39H'\n    . 'qLyjWDarjtT1zdp7dc';", []string{"4eC39H", "qLyjWDarjtT1zdp7dc"}, aSecret},
		"a password split over two lines":   {"'password' => 'Tulip'\n    . '42moon',", []string{"Tulip", "42moon"}, aSecret},
		"a split secret in Python":          {"token = (\"ghp_16C7e42F29\"\n         \"2c6912E7710c838347Ae17\")", []string{"16C7e42F29", "2c6912E7710c838347Ae17"}, aSecret},
		"a split secret in TypeScript":      {"const at = 'AKIAIOSF' +\n  'ODNN7EXAMPLE'", []string{"AKIAIOSF", "ODNN7"}, aSecret},
		"a secret split inside a comment":   {"// key ghp_16C7e42F292c69\n// 12E7710c838347Ae178B4a", []string{"16C7e42F292c69", "12E7710c838347Ae178B4a"}, aSecret},
		"a key block":                       {"$pem = '-----BEGIN RSA PRIVATE KEY-----\nMIIEpAIBAAKCAQEA\nabcd\n-----END RSA PRIVATE KEY-----';", []string{"MIIEpAIBAAKCAQEA", "abcd"}, aSecret},
		"an access key":                     {`"AKIAIOSFODNN7EXAMPLE"`, []string{"AKIAIOSFODNN7"}, aSecret},
		"a signed token":                    {`"eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0In0.dozjgNryP4J3jVmN"`, []string{"eyJhbGci", "dozjgNryP4"}, aSecret},
		"an app key":                        {`'base64:Jx8Rk2n0pQ7sT4vW9yZ1aB3cD5eF6gH8iJ0kL2mN4oP='`, []string{"Jx8Rk2n0"}, aSecret},
		"a random word nobody named":        {`$x = 'a8f5f167f44f4964e6c998dee827110c';`, []string{"a8f5f167"}, aSecret},
		"a header":                          {`"Authorization: Bearer abcdefghijklmnop"`, []string{"abcdefghijklmnop"}, aSecret},
		"a connection address":              {`'mysql://shop:Tulip42@db.acme.nl:3306/orders'`, []string{"shop", "Tulip42", "acme", "orders"}, aConnection},
		"a connection in pairs":             {`"Server=db01;Database=orders;User Id=shop;Password=Tulip42"`, []string{"db01", "orders", "Tulip42"}, aConnection},
		"a data source":                     {`'mysql:host=10.4.0.9;dbname=orders'`, []string{"10.4.0.9", "orders"}, aConnection},
		"an email address":                  {`'to' => 'robin.vermeer@moonharbour.nl'`, []string{"robin", "moonharbour"}, anEmail},
		"an email address in a comment":     {"# ask jan@klant.example.nl", []string{"jan", "klant"}, anEmail},
		"a web address":                     {`'https://api.klant.nl/v1/orders?key=9'`, []string{"klant", "orders", "key=9"}, aHost},
		"a web address with a variable":     {`"https://api.klant.nl/v1/{$id}/lines"`, []string{"klant"}, aHost},
		"a host":                            {`'db.klant.internal'`, []string{"klant"}, aHost},
		"a host in a template":              {`<p>www.klant.com</p>`, []string{"klant"}, aHost},
		"a Git remote":                      {`# git@github.com:klant/order-api.git`, []string{"github", "klant", "order-api"}, aHost},
		"an address on the network":         {`'10.12.0.7'`, []string{"10.12.0.7"}, anAddress},
		"a long address on the network":     {`'2a02:a44:17::5'`, []string{"2a02"}, anAddress},
		"a home folder":                     {`'/Users/robin/projects/orders/app.php'`, []string{"robin", "orders"}, aPath},
		"a home folder on Windows":          {`"C:\\Users\\robin\\orders"`, []string{"robin", "orders"}, aPath},
		"a server's folder":                 {`/var/www/klant/current/artisan`, []string{"klant"}, aPath},
		"a record's id":                     {`'0192f3a4-5b6c-7d8e-9f00-112233445566'`, []string{"0192f3a4", "112233445566"}, aNumber},
		"a phone number":                    {`'+31 6 1234 5678'`, []string{"1234"}, aNumber},
		"a bank account":                    {`'NL91 ABNA 0417 1643 00'`, []string{"ABNA", "0417"}, aNumber},
		"a customer number":                 {`$id === 48213377`, []string{"48213377"}, aNumber},
		"the project's name in a type":      {`class MoonHarbourClient extends MoonHarbour6Base`, []string{"MoonHarbour"}, aName},
		"the project's name in a constant":  {`MOON_HARBOUR_KEY`, []string{"MOON_HARBOUR"}, aName},
		"the project's name joined":         {`namespace moonharbour`, []string{"moonharbour"}, aName},
		"a short name in a longer one":      {`$tidalOrder = new TidalOrder();`, []string{"tidal", "Tidal"}, aName},
		"the company's name":                {`// made for Acme Freight`, []string{"Acme", "Freight"}, aName},
		"a person's name":                   {`/** @author Robin Vermeer */`, []string{"Robin", "Vermeer"}, aPerson},
	} {
		t.Run(name, func(t *testing.T) {
			masker := NewMasker(acme)
			got := masker.Code("the code", sample.text)
			for _, piece := range sample.hidden {
				if strings.Contains(got, piece) {
					t.Errorf("%q still stands in %q", piece, got)
				}
			}
			if len(masker.Hidden) == 0 || !hides(masker.Hidden, sample.kind) {
				t.Errorf("the list names no %s: %v", sample.kind, masker.Hidden)
			}
			if strings.Count(got, "\n") != strings.Count(sample.text, "\n") {
				t.Errorf("the lines moved: %q", got)
			}
			if again := NewMasker(acme).Code("the code", got); again != got {
				t.Errorf("a second pass changes %q to %q", got, again)
			}
		})
	}
}

func hides(hidden []Masked, kind Secrecy) bool {
	for _, one := range hidden {
		if one.Kind == kind {
			return true
		}
	}

	return false
}

// TestCodeThatHidesNothingStaysAsItIs is the twin of the samples: words that only look like them.
func TestCodeThatHidesNothingStaysAsItIs(t *testing.T) {
	for _, code := range []string{
		`$password = $request->string('password');`,
		`'password' => 'required|string|min:8',`,
		`'password' => 'hashed',`,
		`protected $hidden = ['password', 'remember_token'];`,
		`public function token(): string { return $this->token; }`,
		`const token = await getToken(user)`,
		"const header = `Bearer ${token}`",
		`expect(order.lines).to.be.equal(3)`,
		`this.app.dev = props.org.name`,
		`console.info(response.net)`,
		`use App\Http\Controllers\OrderController;`,
		`import { computed } from 'vue'`,
		`import "github.com/spf13/cobra"`,
		`xmlns="http://www.w3.org/2000/svg"`,
		`Http::get('http://localhost:8000/up')`,
		`return Order::query()->where('state', 'open')->first();`,
		`$seconds = 31536000;`,
		`final class OrderNumberFormatterForInvoicesOfTheLastYear`,
		`<div class="grid-cols-2 md:grid-cols-4 lg:gap-x-8">`,
		`if ($total > 1000 && $rate === 0.21) {`,
		`Abc::c2`,
		`tidally, untidal`,
		"// the token is checked by the caller",
		"// it doesn't matter which order comes first",
		"<button data-open-task\n    @click.stop=\"open\">",
		`<div class="lg:grid-cols-[minmax(0,1fr)_110px_130px_170px_120px_16px]">`,
		`d="M10.6 2.8l2.6 2.6-7.4 7.4-3.3.7.7-3.3z"`,
		`public const int BYTES_LIMIT = 67108864;`,
		"/**\n * Opens OrderController2024Overview\n */",
		`<Field v-model="page.secret" :label="form.client.secretLabel" secret />`,
		`<Field :secret="field.type === 'password'" />`,
		`return ['--config', 'model_token_limit='.$start->limit, 'x'];`,
		`#[Regex('/^'.LinkSecret::PATTERN.'$/D')]`,
		`return self::SECRETS_VARIABLE."='".implode(' ', $names)."'";`,
		"// the token is posted to make the account",
		"// what the user reads once the secret is saved",
		"// whom the secret is given to",
		`'~^https://([^/?#@\s]{1,200})/invites/~'`,
		`'Fill in an address, such as https://example.com.'`,
		`route('scripts.test-runs.store', $script)`,
		`__('toolkits.filters.local')`,
		`strlen($bytes) !== SODIUM_CRYPTO_AEAD_XCHACHA20POLY1305_IETF_KEYBYTES`,
		`#[Min(0), Max(2147483647)]`,
		`self::NAME_START.'0123456789'`,
		`'203.0.113.7:22'`,
		`d="M8 2.2a3.3 3.3 0 0 0-3.3 3.3c0 1.2.6 2 1.2 2.7.4.5.6 1 .6 1.6h3"`,
	} {
		masker := NewMasker(acme)
		if got := masker.Code("the code", code); got != code {
			t.Errorf("%q became %q (%v)", code, got, masker.Hidden)
		}
	}
}

func TestTheSameValueGetsTheSameWordEverywhere(t *testing.T) {
	masker := NewMasker(acme)
	code := masker.Code("the code", "$a = 'robin@klant.nl';\n$b = 'jan@klant.nl';\n$c = 'robin@klant.nl';\n")
	if want := "$a = 'user1@example.com';\n$b = 'user2@example.com';\n$c = 'user1@example.com';\n"; code != want {
		t.Errorf("got %q", code)
	}
	if prose := masker.Prose("why", "It goes to robin@klant.nl"); prose != "It goes to user1@example.com" {
		t.Errorf("got %q", prose)
	}
	if last := masker.Hidden[len(masker.Hidden)-1]; last != (Masked{anEmail, "why", 1}) || masker.Hidden[1].Line != 2 {
		t.Errorf("the list reads %v", masker.Hidden)
	}
}

func TestAMaskedNameKeepsItsCaseSoTheCodeStaysValid(t *testing.T) {
	got := NewMasker(acme).Code("the code", "class MoonHarbourClient { const MOON_HARBOUR_URL = 'moon-harbour'; } $moonHarbour->run();")
	if want := "class ProjectClient { const PROJECT_URL = 'project'; } $project->run();"; got != want {
		t.Errorf("got %q", got)
	}
}

func TestWhatAnAgentWritesNamesNoFolder(t *testing.T) {
	got := NewMasker(acme).Prose("why", "See app/Domain/Orders/OrderLine.php: the password is hunter2.")
	if want := "See OrderLine.php: the password is secret1"; !strings.HasPrefix(got, want) {
		t.Errorf("got %q", got)
	}
}
