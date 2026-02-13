package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/X-Vlad/go-hdwallet"
	"github.com/X-Vlad/go-hdwallet/networks"
)

const version = "1.1.0"

// Colors for terminal output
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorPurple = "\033[35m"
	colorCyan   = "\033[36m"
	colorWhite  = "\033[37m"
	colorBold   = "\033[1m"
)

type WalletResult struct {
	Network    string `json:"network"`
	Coin       string `json:"coin"`
	Address    string `json:"address"`
	PrivateKey string `json:"private_key"`
	PublicKey  string `json:"public_key,omitempty"`
	WIF        string `json:"wif,omitempty"`
	Path       string `json:"path"`
	Version    string `json:"version,omitempty"`
}

type ExportData struct {
	Mnemonic string                   `json:"mnemonic"`
	Password string                   `json:"password,omitempty"`
	Index    uint32                   `json:"index"`
	Wallets  map[string]*WalletResult `json:"wallets"`
}

func main() {
	// CLI flags
	mnemonicFlag := flag.String("mnemonic", "", "Use existing mnemonic phrase")
	passwordFlag := flag.String("password", "", "BIP39 passphrase (optional)")
	newFlag := flag.Bool("new", false, "Generate new random mnemonic")
	wordsFlag := flag.Int("words", 12, "Number of words for new mnemonic (12, 15, 18, 21, 24)")
	indexFlag := flag.Uint("index", 0, "Address index to generate")
	countFlag := flag.Uint("count", 1, "Number of addresses to generate per network")
	
	// Output flags
	jsonFlag := flag.Bool("json", false, "Output as JSON")
	csvFlag := flag.String("csv", "", "Export to CSV file")
	jsonFileFlag := flag.String("export", "", "Export to JSON file")
	quietFlag := flag.Bool("quiet", false, "Minimal output (only addresses)")
	noColorFlag := flag.Bool("no-color", false, "Disable colored output")
	
	// Network selection
	networkFlag := flag.String("network", "all", "Networks to generate (all, btc, eth, sol, ton, trx, ltc, doge, bch, xrp, dash, zec, xlm, dot, ksm, sui, xmr)")
	
	// Other
	versionFlag := flag.Bool("version", false, "Show version")
	helpFlag := flag.Bool("help", false, "Show help")
	
	flag.Parse()

	if *versionFlag {
		fmt.Printf("hdwallet-cli v%s\n", version)
		return
	}

	if *helpFlag {
		printHelp()
		return
	}

	// Disable colors if requested or if not a terminal
	useColor := !*noColorFlag && isTerminal()

	var mnemonic string
	var wallet *hdwallet.HDWallet
	var err error

	// Determine mnemonic source
	if *mnemonicFlag != "" {
		mnemonic = *mnemonicFlag
	} else if *newFlag {
		wallet, err = hdwallet.NewRandom(*wordsFlag)
		if err != nil {
			printError(useColor, "Failed to generate wallet: %v", err)
			os.Exit(1)
		}
		mnemonic = wallet.Mnemonic()
	} else {
		// Default test mnemonic
		mnemonic = "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
		if !*quietFlag && !*jsonFlag {
			printWarning(useColor, "Using test mnemonic. Use -new for real wallet or -mnemonic \"your phrase\"")
			fmt.Println()
		}
	}

	// Create wallet
	if wallet == nil {
		if *passwordFlag != "" {
			wallet, err = hdwallet.NewFromMnemonicWithPassword(mnemonic, *passwordFlag)
		} else {
			wallet, err = hdwallet.NewFromMnemonic(mnemonic)
		}
		if err != nil {
			printError(useColor, "Failed to create wallet: %v", err)
			os.Exit(1)
		}
	}

	index := uint32(*indexFlag)
	count := uint32(*countFlag)
	
	// Get generators based on network selection
	generators := getGenerators(*networkFlag)
	if len(generators) == 0 {
		printError(useColor, "Unknown network: %s", *networkFlag)
		os.Exit(1)
	}

	// Generate wallets
	results := make(map[string]*WalletResult)
	var allResults []map[string]*WalletResult
	
	if count > 1 {
		allResults = make([]map[string]*WalletResult, count)
	}

	// Print header
	if !*quietFlag && !*jsonFlag {
		printHeader(useColor)
		fmt.Println()
		printMnemonic(useColor, mnemonic, *passwordFlag)
		fmt.Printf("\n%sIndex:%s %d", colorCyan, colorReset, index)
		if count > 1 {
			fmt.Printf(" (generating %d addresses)", count)
		}
		fmt.Println("\n")
	}

	for i := uint32(0); i < count; i++ {
		currentIndex := index + i
		currentResults := make(map[string]*WalletResult)
		
		for _, g := range generators {
			w, err := wallet.Generate(g.gen, currentIndex)
			if err != nil {
				if !*quietFlag && !*jsonFlag {
					printNetworkError(useColor, g.name, err)
				}
				continue
			}
			
			result := &WalletResult{
				Network:    w.Network,
				Coin:       w.Coin,
				Address:    w.Address,
				PrivateKey: w.PrivateKey,
				PublicKey:  w.PublicKey,
				WIF:        w.WIF,
				Path:       w.Path,
				Version:    w.Version,
			}
			
			currentResults[g.key] = result
			
			if count == 1 {
				results[g.key] = result
			}
			
			if !*quietFlag && !*jsonFlag {
				printWallet(useColor, g.name, g.emoji, w, currentIndex)
			} else if *quietFlag && !*jsonFlag {
				fmt.Printf("%s: %s\n", g.key, w.Address)
			}
		}
		
		if count > 1 {
			allResults[i] = currentResults
		}
	}

	// JSON output
	if *jsonFlag {
		exportData := ExportData{
			Mnemonic: mnemonic,
			Password: *passwordFlag,
			Index:    index,
			Wallets:  results,
		}
		jsonData, _ := json.MarshalIndent(exportData, "", "  ")
		fmt.Println(string(jsonData))
	}

	// Export to JSON file
	if *jsonFileFlag != "" {
		exportData := ExportData{
			Mnemonic: mnemonic,
			Password: *passwordFlag,
			Index:    index,
			Wallets:  results,
		}
		jsonData, _ := json.MarshalIndent(exportData, "", "  ")
		err := os.WriteFile(*jsonFileFlag, jsonData, 0600)
		if err != nil {
			printError(useColor, "Failed to write JSON file: %v", err)
		} else if !*quietFlag {
			printSuccess(useColor, "Exported to %s", *jsonFileFlag)
		}
	}

	// Export to CSV file
	if *csvFlag != "" {
		err := exportCSV(*csvFlag, mnemonic, results)
		if err != nil {
			printError(useColor, "Failed to write CSV file: %v", err)
		} else if !*quietFlag {
			printSuccess(useColor, "Exported to %s", *csvFlag)
		}
	}

	// Footer
	if !*quietFlag && !*jsonFlag {
		printFooter(useColor)
	}
}

type generatorInfo struct {
	name  string
	key   string
	emoji string
	gen   hdwallet.Generator
}

func getGenerators(network string) []generatorInfo {
	all := []generatorInfo{
		{"Bitcoin (Native SegWit)", "btc", "🔶", networks.Bitcoin()},
		{"Bitcoin (Taproot)", "btc_taproot", "🔶", networks.BitcoinTaproot()},
		{"Bitcoin (SegWit Compat)", "btc_compat", "🔶", networks.BitcoinSegWitCompat()},
		{"Bitcoin (Legacy)", "btc_legacy", "🔶", networks.BitcoinLegacy()},
		{"Ethereum", "eth", "⚡", networks.Ethereum()},
		{"Solana (Phantom)", "sol", "☀️", networks.Solana()},
		{"Solana (Trust)", "sol_trust", "☀️", networks.SolanaTrustWallet()},
		{"Tron", "trx", "🔺", networks.Tron()},
		{"TON (Trust Wallet)", "ton", "💎", networks.TONTrustWallet()},
		{"Litecoin (SegWit)", "ltc", "🔷", networks.Litecoin()},
		{"Litecoin (SegWit Compat)", "ltc_compat", "🔷", networks.LitecoinSegWitCompat()},
		{"Litecoin (Legacy)", "ltc_legacy", "🔷", networks.LitecoinLegacy()},
		{"Dogecoin", "doge", "🐕", networks.Dogecoin()},
		{"Bitcoin Cash", "bch", "💰", networks.BitcoinCash()},
		{"Ripple", "xrp", "💧", networks.Ripple()},
		{"Dash", "dash", "🔵", networks.Dash()},
		{"Zcash", "zec", "🛡️", networks.Zcash()},
		{"Stellar", "xlm", "🌟", networks.Stellar()},
		{"Polkadot", "dot", "⭕", networks.Polkadot()},
		{"Kusama", "ksm", "🐦", networks.Kusama()},
		{"SUI", "sui", "🌊", networks.SUI()},
		{"Monero", "xmr", "⬛", networks.Monero()},
	}

	if network == "all" {
		return all
	}

	// Filter by network
	var filtered []generatorInfo
	networks := strings.Split(network, ",")
	
	for _, n := range networks {
		n = strings.TrimSpace(strings.ToLower(n))
		for _, g := range all {
			if strings.HasPrefix(g.key, n) || strings.ToLower(g.key) == n {
				filtered = append(filtered, g)
			}
		}
	}
	
	return filtered
}

func printHeader(useColor bool) {
	line := strings.Repeat("═", 70)
	if useColor {
		fmt.Printf("%s%s%s\n", colorCyan, line, colorReset)
		fmt.Printf("%s%s  🔑 HD WALLET GENERATOR v%s%s\n", colorBold, colorCyan, version, colorReset)
		fmt.Printf("%s%s%s\n", colorCyan, line, colorReset)
	} else {
		fmt.Println(line)
		fmt.Printf("  HD WALLET GENERATOR v%s\n", version)
		fmt.Println(line)
	}
}

func printFooter(useColor bool) {
	fmt.Println()
	line := strings.Repeat("═", 70)
	if useColor {
		fmt.Printf("%s%s%s\n", colorCyan, line, colorReset)
		fmt.Printf("%s⚠️  SECURITY: Never share your mnemonic or private keys!%s\n", colorYellow, colorReset)
		fmt.Printf("%s%s%s\n", colorCyan, line, colorReset)
	} else {
		fmt.Println(line)
		fmt.Println("SECURITY: Never share your mnemonic or private keys!")
		fmt.Println(line)
	}
}

func printMnemonic(useColor bool, mnemonic, password string) {
	if useColor {
		fmt.Printf("%s📝 Mnemonic:%s\n", colorBold, colorReset)
		fmt.Printf("   %s%s%s\n", colorGreen, mnemonic, colorReset)
		if password != "" {
			fmt.Printf("%s🔐 Password:%s %s\n", colorBold, colorReset, password)
		}
	} else {
		fmt.Println("Mnemonic:")
		fmt.Printf("   %s\n", mnemonic)
		if password != "" {
			fmt.Printf("Password: %s\n", password)
		}
	}
}

func printWallet(useColor bool, name, emoji string, w *hdwallet.WalletInfo, index uint32) {
	if useColor {
		fmt.Printf("%s%s %s%s\n", colorBold, emoji, name, colorReset)
		fmt.Printf("   %sAddress:%s  %s%s%s\n", colorWhite, colorReset, colorGreen, w.Address, colorReset)
		fmt.Printf("   %sPath:%s     %s\n", colorWhite, colorReset, w.Path)
		fmt.Printf("   %sPrivKey:%s  %s...%s\n", colorWhite, colorReset, w.PrivateKey[:16], colorReset)
		if w.WIF != "" {
			fmt.Printf("   %sWIF:%s      %s...%s\n", colorWhite, colorReset, w.WIF[:16], colorReset)
		}
	} else {
		fmt.Printf("%s %s\n", emoji, name)
		fmt.Printf("   Address:  %s\n", w.Address)
		fmt.Printf("   Path:     %s\n", w.Path)
		fmt.Printf("   PrivKey:  %s...\n", w.PrivateKey[:16])
		if w.WIF != "" {
			fmt.Printf("   WIF:      %s...\n", w.WIF[:16])
		}
	}
	fmt.Println()
}

func printNetworkError(useColor bool, name string, err error) {
	if useColor {
		fmt.Printf("%s❌ %s: %v%s\n\n", colorRed, name, err, colorReset)
	} else {
		fmt.Printf("ERROR %s: %v\n\n", name, err)
	}
}

func printError(useColor bool, format string, args ...interface{}) {
	if useColor {
		fmt.Fprintf(os.Stderr, "%s❌ Error: "+format+"%s\n", append([]interface{}{colorRed}, append(args, colorReset)...)...)
	} else {
		fmt.Fprintf(os.Stderr, "Error: "+format+"\n", args...)
	}
}

func printWarning(useColor bool, format string, args ...interface{}) {
	if useColor {
		fmt.Fprintf(os.Stderr, "%s⚠️  "+format+"%s\n", append([]interface{}{colorYellow}, append(args, colorReset)...)...)
	} else {
		fmt.Fprintf(os.Stderr, "Warning: "+format+"\n", args...)
	}
}

func printSuccess(useColor bool, format string, args ...interface{}) {
	if useColor {
		fmt.Printf("%s✅ "+format+"%s\n", append([]interface{}{colorGreen}, append(args, colorReset)...)...)
	} else {
		fmt.Printf("OK: "+format+"\n", args...)
	}
}

func printHelp() {
	fmt.Printf(`hdwallet-cli v%s - Multi-chain HD Wallet Generator

USAGE:
    hdwallet-cli [OPTIONS]

MNEMONIC OPTIONS:
    -new                Generate new random mnemonic
    -words N            Number of words (12, 15, 18, 21, 24) [default: 12]
    -mnemonic "..."     Use existing mnemonic phrase
    -password "..."     BIP39 passphrase (optional)

ADDRESS OPTIONS:
    -index N            Starting address index [default: 0]
    -count N            Number of addresses per network [default: 1]
    -network NETS       Networks to generate [default: all]
                        Options: all, btc, eth, sol, trx, ton, ltc, doge, bch,
                                 xrp, dash, zec, xlm, dot, ksm, sui, xmr
                        Multiple: -network "btc,eth,sol"

OUTPUT OPTIONS:
    -json               Output as JSON to stdout
    -export FILE        Export to JSON file
    -csv FILE           Export to CSV file
    -quiet              Minimal output (addresses only)
    -no-color           Disable colored output

OTHER:
    -version            Show version
    -help               Show this help

EXAMPLES:
    # Generate new 24-word wallet
    hdwallet-cli -new -words 24

    # Use existing mnemonic
    hdwallet-cli -mnemonic "word1 word2 ... word12"

    # Generate with passphrase
    hdwallet-cli -new -password "my secret"

    # Only Bitcoin and Ethereum
    hdwallet-cli -new -network "btc,eth"

    # Export to files
    hdwallet-cli -new -export wallet.json -csv wallet.csv

    # Generate 5 addresses per network
    hdwallet-cli -mnemonic "..." -count 5

    # JSON output for scripting
    hdwallet-cli -new -json

SUPPORTED NETWORKS:
    btc      Bitcoin (Native SegWit bc1..., Taproot bc1p..., SegWit Compat 3..., Legacy 1...)
    eth      Ethereum (0x... - works on all EVM chains)
    sol      Solana (Phantom and Trust Wallet paths)
    trx      Tron (T...)
    ton      TON (Trust Wallet compatible)
    ltc      Litecoin (SegWit ltc1..., SegWit Compat M..., Legacy L...)
    doge     Dogecoin (D...)
    bch      Bitcoin Cash (CashAddr)
    xrp      Ripple (r...)
    dash     Dash (X...)
    zec      Zcash (t1...)
    xlm      Stellar (G...)
    dot      Polkadot (1...)
    ksm      Kusama (C.../D.../E...)
    sui      SUI (0x...)
    xmr      Monero (4...)

`, version)
}

func exportCSV(filename, mnemonic string, results map[string]*WalletResult) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	// Set file permissions to 0600 (owner read/write only)
	os.Chmod(filename, 0600)

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Header
	writer.Write([]string{"network", "coin", "address", "private_key", "wif", "path"})

	// Data
	for _, r := range results {
		writer.Write([]string{
			r.Network,
			r.Coin,
			r.Address,
			r.PrivateKey,
			r.WIF,
			r.Path,
		})
	}

	return nil
}

func isTerminal() bool {
	fileInfo, _ := os.Stdout.Stat()
	return (fileInfo.Mode() & os.ModeCharDevice) != 0
}
