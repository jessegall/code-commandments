namespace Shop.Pricing;

// The VAT rates, read from the tax file by whoever loads them last.
public static class TaxTable
{
    private static Dictionary<string, int> rates = [];

    public static void Load(Dictionary<string, int> read)
    {
        // @sin MutableStaticState
        rates = read;
    }

    public static int RateFor(string category) => rates[category];
}
