package python_test

import (
	"slices"
	"testing"

	"github.com/jessegall/code-commandments/contract"
	"github.com/jessegall/code-commandments/engine"
	"github.com/jessegall/code-commandments/engine/python/pythontest"
)

func docstringOf(t *testing.T, codebase *engine.Codebase, path, name string) engine.Commented {
	t.Helper()
	for _, comment := range pythontest.File(t, codebase, path).Codebase().Comments() {
		if comment.Form == "doc" && comment.Documents().Name() == name {
			return comment
		}
	}
	t.Fatalf("no docstring of %s in %s", name, path)

	return engine.Commented{}
}

func TestADocstringIsReadAsItsProseAndItsTaggedParts(t *testing.T) {
	codebase := pythontest.FromSource(t, map[string]string{"shop/__init__.py": "", "shop/pricing.py": `
def google(order, rate: int = 1):
    """Price an order.

    Held per session, in the order of:
      - the day
      - the hour

    .. versionadded:: 2.0
        The rate.

    >>> google(None)
    0

    Args:
        order (Order): the order,
            as it was placed.
        rate (int, optional): the rate.

    Returns:
        int: the price in cents.

    Raises:
        ValueError: when it is empty.

    Note:
        It rounds down.
    """
    return 0


def numpy(code, used):
    """
    Parameters
    ----------
    code : str
        The voucher's code.
    used : set[str]

    Returns
    -------
    bool
        Whether it still counts.
    """
    return code not in used


def sphinx(discount):
    """Take it off.

    :param discount: how much,
        in cents
    :type discount: int
    :param str reason: why
    :rtype: int
    :returns: what is left
    :raises ValueError: when it is too much
    """
    return discount


def plain(order):
    """Says what it does: every line of it.

    See this example:
    it is no section.
    """
    return order
`})
	for name, want := range map[string]struct {
		description []string
		tags        []contract.DocTag
	}{
		"google": {[]string{"Price an order.", "", "Held per session, in the order of:", "- the day", "- the hour"}, []contract.DocTag{
			{Name: "param", Type: "Order", Subject: "order", Text: "the order, as it was placed."},
			{Name: "param", Type: "int", Subject: "rate", Text: "the rate."},
			{Name: "returns", Type: "int", Text: "the price in cents."},
			{Name: "raises", Type: "ValueError", Text: "when it is empty."},
			{Name: "note", Text: "It rounds down."},
		}},
		"numpy": {nil, []contract.DocTag{
			{Name: "param", Type: "str", Subject: "code", Text: "The voucher's code."},
			{Name: "param", Type: "set[str]", Subject: "used"},
			{Name: "returns", Type: "bool", Text: "Whether it still counts."},
		}},
		"sphinx": {[]string{"Take it off."}, []contract.DocTag{
			{Name: "param", Type: "int", Subject: "discount", Text: "how much, in cents"},
			{Name: "param", Type: "str", Subject: "reason", Text: "why"},
			{Name: "returns", Type: "int", Text: "what is left"},
			{Name: "raises", Type: "ValueError", Text: "when it is too much"},
		}},
		"plain": {[]string{"Says what it does: every line of it.", "", "See this example:", "it is no section."}, nil},
	} {
		read := docstringOf(t, codebase, "shop/pricing.py", name)
		if !slices.Equal(read.Comment.Description, want.description) {
			t.Errorf("%s says %q, not %q", name, read.Comment.Description, want.description)
		}
		if !slices.Equal(read.Tags, want.tags) {
			t.Errorf("%s has the tags %+v, not %+v", name, read.Tags, want.tags)
		}
	}
}

func TestADocstringsReferenceDanglesOnlyWhereTheProjectLacksWhatItNames(t *testing.T) {
	codebase := pythontest.FromSource(t, map[string]string{
		"shop/__init__.py": "from shop.cart import Cart as Basket\n",
		"shop/open.py":     "from shop.cart import *\n",
		"shop/data.txt":    "",
		"shop/cart.py": `
class Line:
    pass


class Cart:
    def __init__(self):
        self.lines = []


class Saved(Cart):
    pass
`,
		"shop/pages.py": "def page():\n    \"\"\"" +
			":class:`shop.cart.Cart` :attr:`~shop.cart.Cart.lines` :mod:`shop.cart` :class:`shop.Basket` :func:`total <shop.cart.total>` " +
			":meth:`shop.cart.Cart.empty` :meth:`shop.cart.Saved.empty` :func:`shop.open.anything` :mod:`shop.ledger` :mod:`shop.data` " +
			":func:`json.dumps` :class:`Cart`\"\"\"\n",
	})
	dangling := map[string]bool{}
	for _, ref := range docstringOf(t, codebase, "shop/pages.py", "page").Refs {
		dangling[ref.Text] = engine.Dangling(ref)
	}
	want := map[string]bool{
		"shop.cart.Cart": false, "shop.cart.Cart.lines": false, "shop.cart": false, "shop.Basket": false, "shop.cart.total": true,
		"shop.cart.Cart.empty": true, "shop.cart.Saved.empty": false, "shop.open.anything": false, "shop.ledger": true, "shop.data": false,
		"json.dumps": false,
	}
	for name, expected := range want {
		if got, read := dangling[name]; !read || got != expected {
			t.Errorf("%s: read %v, dangling %v, where %v is right", name, read, got, expected)
		}
	}
	if len(dangling) != len(want) {
		t.Errorf("%d references are read, not %d: %v", len(dangling), len(want), dangling)
	}
}
