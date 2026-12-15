package faker

import "fmt"

// Provenance: fr_BE provider data and generator rules translated from
// fakerphp/faker v1.24.1 (src/Faker/Provider/fr_BE/*), MIT License.

var (
	frBEFirstNameMale = []string{
		"Aaron", "Adam", "Adrien", "Alessio", "Alexander", "Alexandre", "Antoine", "Arne", "Arthur",
		"Axel", "Ayoub", "Baptiste", "Benjamin", "Bo", "Clément", "Daan", "David", "Diego", "Dylan",
		"Elias", "Emiel", "Emile", "Enzo", "Ethan", "Finn", "Florian", "Gabriel", "Gilles", "Guillaume",
		"Hamza", "Hugo", "Ilias", "Janne", "Jasper", "Jelle", "Jonas", "Jules", "Julien", "Kato", "Lars",
		"Leon", "Liam", "Louis", "Loïc", "Luca", "Lucas", "Lukas", "Martin", "Mathias", "Mathis",
		"Mathéo", "Mats", "Matteo", "Mauro", "Maxim", "Maxime", "Mehdi", "Milan", "Mohamed", "Mohammed",
		"Nathan", "Nicolas", "Niels", "Noah", "Nolan", "Quinten", "Raphaël", "Rayan", "Robbe", "Romain",
		"Ruben", "Rune", "Sacha", "Sam", "Samuel", "Sander", "Simon", "Stan", "Thomas", "Théo", "Tibo",
		"Tom", "Tristan", "Vic", "Victor", "Vince", "Wout", "Xander", "Yanis", "Jarne", "Lowie",
		"Mathys", "Senne", "Seppe", "Siebe", "Tuur", "Warre",
	}
	frBEFirstNameFemale = []string{
		"Alexia", "Alexis", "Alice", "Alicia", "Alyssa", "Amber", "Amy", "Amélie", "Anaïs", "Anna",
		"Anouk", "Axelle", "Aya", "Camille", "Charlotte", "Chiara", "Chloé", "Clara", "Clémence",
		"Célia", "Elena", "Eline", "Elisa", "Elise", "Ella", "Eloïse", "Emilie", "Emma", "Estelle",
		"Eva", "Febe", "Femke", "Fien", "Fleur", "Giulia", "Hajar", "Hanne", "Helena", "Ines", "Inès",
		"Jade", "Jana", "Jeanne", "Julia", "Julie", "Juliette", "Kaat", "Kobe", "Lana", "Lander", "Lara",
		"Laura", "Laure", "Lena", "Lien", "Lilou", "Lily", "Lina", "Linde", "Lisa", "Lise", "Lola",
		"Lore", "Lotte", "Louise", "Lucie", "Luna", "Léa", "Malak", "Manon", "Margaux", "Margot",
		"Marie", "Marion", "Maya", "Maëlle", "Merel", "Mila", "Nina", "Noa", "Noor", "Nora", "Nore",
		"Noé", "Noémie", "Océane", "Olivia", "Pauline", "Rania", "Robin", "Romane", "Salma", "Sara",
		"Sarah", "Sofia", "Tess", "Victoria", "Yana", "Yasmine", "Zoé", "Zoë", "Ferre", "Roos",
	}
	frBELastName = []string{
		"Adam", "Aerts", "Amrani", "André", "Antoine", "Baert", "Bah", "Barry", "Bastin", "Bauwens",
		"Benali", "Bernard", "Bertrand", "Bodart", "Bogaert", "Bogaerts", "Borremans", "Bosmans",
		"Boulanger", "Bourgeois", "Brasseur", "Carlier", "Celik", "Ceulemans", "Charlier", "Christiaens",
		"Claes", "Claessens", "Claeys", "Collard", "Collignon", "Collin", "Cools", "Coppens", "Cornelis",
		"Cornet", "Cuvelier", "Daems", "De Backer", "De Clercq", "De Cock", "De Coninck", "De Coster",
		"De Greef", "De Groote", "De Meyer", "De Pauw", "De Ridder", "De Smedt", "De Smet", "De Vos",
		"De Wilde", "De Winter", "Declercq", "Delfosse", "Delhaye", "Delvaux", "Demir", "Denis",
		"Deprez", "Descamps", "Desmedt", "Desmet", "Dethier", "Devos", "Diallo", "Dierckx", "Dogan",
		"Dubois", "Dumont", "Dupont", "El Amrani", "Etienne", "Evrard", "Fontaine", "François",
		"Geerts", "Georges", "Gérard", "Gielen", "Gilles", "Gillet", "Gilson", "Goethals", "Goffin",
		"Goossens", "Grégoire", "Guillaume", "Hajji", "Hardy", "Hendrickx", "Henry", "Herman",
		"Hermans", "Heylen", "Heymans", "Hubert", "Jacob", "Jacobs", "Jacques", "Jacquet", "Jansen",
		"Janssen", "Janssens", "Kaya", "Lacroix", "Lambert", "Lambrechts", "Laurent", "Lauwers",
		"Lebrun", "Leclercq", "Lecocq", "Lecomte", "Lefebvre", "Lefèvre", "Legrand", "Lejeune",
		"Lemaire", "Lemmens", "Lenaerts", "Léonard", "Leroy", "Libert", "Lievens", "Louis", "Luyten",
		"Maes", "Mahieu", "Marchal", "Maréchal", "Martens", "Martin", "Massart", "Masson", "Mathieu",
		"Meert", "Mertens", "Messaoudi", "Meunier", "Michaux", "Michel", "Michiels", "Moens", "Moreau",
		"Nguyen", "Nicolas", "Nijs", "Noël", "Parmentier", "Pauwels", "Peeters", "Petit", "Pierre",
		"Pieters", "Piette", "Piron", "Pirotte", "Poncelet", "Raes", "Remy", "Renard", "Robert", "Roels",
		"Roland", "Rousseau", "Sahin", "Saidi", "Schmitz", "Segers", "Servais", "Simon", "Simons",
		"Smet", "Smets", "Somers", "Stevens", "Thijs", "Thiry", "Thomas", "Thys", "Timmermans",
		"Toussaint", "Tran", "Urbain", "Van Acker", "Van Damme", "Van de Velde", "Van den Bossche",
		"Van den Broeck", "Van Dyck", "Van Hecke", "Van Hoof", "Vandamme", "Vandenberghe", "Verbeeck",
		"Verbeke", "Verbruggen", "Vercammen", "Verhaegen", "Verhaeghe", "Verhelst", "Verheyen",
		"Verhoeven", "Verlinden", "Vermeersch", "Vermeiren", "Vermeulen", "Verschueren", "Verstraete",
		"Verstraeten", "Vervoort", "Wauters", "Willems", "Wouters", "Wuyts", "Yildirim", "Yilmaz",
	}
	frBETitleMale = []string{
		"M.", "Dr.", "Pr.", "Me.", "Mgr",
	}
	frBETitleFemale = []string{
		"Mme.", "Mlle", "Dr.", "Pr.", "Me.",
	}
	frBEPostcode = []string{
		"####",
	}
	frBEStreetAddressFormats = []string{
		"{{streetName}} {{buildingNumber}}",
	}
	frBEStreetNameFormats = []string{
		"{{streetSuffix}} {{lastName}}",
	}
	frBECityFormats = []string{
		"{{cityName}}",
	}
	frBEAddressFormats = []string{
		"{{streetAddress}}\n {{postcode}} {{city}}",
	}
	frBEStreetSuffix = []string{
		"rue", "avenue", "boulevard", "chemin", "chaussée", "impasse", "place",
	}
	frBECityNames = []string{
		"Aarschot", "Alost", "Andenne", "Antoing", "Anvers", "Arlon", "Ath", "Audenarde", "Bastogne",
		"Beaumont", "Beauraing", "Beringen", "Bilzen", "Binche", "Blankenberge", "Bouillon",
		"Braine-le-Comte", "Bree", "Bruges", "Bruxelles", "Charleroi", "Châtelet", "Chièvres",
		"Chimay", "Chiny", "Ciney", "Comines-Warneton", "Courtrai", "Couvin", "Damme", "Deinze", "Diest",
		"Dilsen-Stokkem", "Dinant", "Dixmude", "Durbuy", "Eeklo", "Enghien", "Eupen", "Fleurus",
		"Florenville", "Fontaine-l'Évêque", "Fosses-la-Ville", "Furnes", "Gand", "Geel", "Gembloux",
		"Genappe", "Genk", "Gistel", "Grammont", "Hal", "Halen", "Hamont-Achel", "Hannut", "Harelbeke",
		"Hasselt", "Herck-la-Ville", "Herentals", "Herstal", "Herve", "Hoogstraten", "Houffalize", "Huy",
		"Izegem", "Jodoigne", "La Louvière", "La Roche-en-Ardenne", "Landen", "Léau", "Le Rœulx",
		"Lessines", "Leuze-en-Hainaut", "Liège", "Lierre", "Limbourg", "Lokeren", "Lommel", "Looz",
		"Lo-Reninge", "Louvain", "Maaseik", "Malines", "Malmedy", "Marche-en-Famenne", "Menin",
		"Messines", "Mons", "Montaigu-Zichem", "Mortsel", "Mouscron", "Namur", "Neufchâteau",
		"Nieuport", "Ninove", "Nivelles", "Ostende", "Ottignies-Louvain-la-Neuve", "Oudenburg", "Peer",
		"Péruwelz", "Philippeville", "Poperinge", "Renaix", "Rochefort", "Roulers", "Saint-Ghislain",
		"Saint-Hubert", "Saint-Nicolas", "Saint-Trond", "Saint-Vith", "Seraing", "Soignies", "Stavelot",
		"Termonde", "Thuin", "Tielt", "Tirlemont", "Tongres", "Torhout", "Tournai", "Turnhout",
		"Verviers", "Vilvorde", "Virton", "Visé", "Walcourt", "Waregem", "Waremme", "Wavre", "Wervik",
		"Ypres", "Zottegem",
	}
	frBEProvince = []string{
		"Anvers", "Limbourg", "Flandre orientale", "Brabant flamand", "Flandre occidentale", "Hainaut",
		"Liège", "Luxembourg", "Namur", "Brabant wallon",
	}
	frBECompanyFormats = []string{
		"{{lastName}} {{companySuffix}}", "{{lastName}}",
	}
	frBECompanySuffix = []string{
		"ASBL", "SCS", "SNC", "SPRL", "Associations", "Entreprise individuelle", "GEIE", "GIE", "SA",
		"SCA", "SCRI", "SCRL",
	}
	frBEFreeEmailDomain = []string{
		"gmail.com", "hotmail.com", "yahoo.com", "advalvas.be",
	}
	frBETLD = []string{
		"com", "net", "org", "be",
	}
	frBEPhoneFormats = []string{
		"+32(0)########", "+32(0)### ######", "+32(0)# #######", "0#########", "0### ######",
		"0### ### ###", "0### ## ## ##", "0## ######", "0## ## ## ##", "0# #######", "0# ### ## ##",
	}
)

func init() {
	registerLocale("fr_BE", buildLocaleFrBE)
}

func buildLocaleFrBE() *localeData {
	d := newBaseLocaleData("fr_BE")

	// Person (extends base Person)
	d.firstNameMale = frBEFirstNameMale
	d.firstNameFemale = frBEFirstNameFemale
	d.lastName = frBELastName
	d.titleMale = frBETitleMale
	d.titleFemale = frBETitleFemale

	// Address (extends fr_FR\Address)
	d.citySuffix = frFRCitySuffix
	d.streetPrefix = frFRStreetPrefix
	d.buildingNumber = frFRBuildingNumber
	d.country = frFRCountry
	d.secondaryAddressFormats = frFRSecondaryAddressFormats
	d.departments = frFRDepartments
	// Note: fr_FR\Address::region() reads static::$regions (not $region)
	d.region = frFRRegions
	d.postcode = frBEPostcode
	d.streetAddressFormats = frBEStreetAddressFormats
	d.streetNameFormats = frBEStreetNameFormats
	d.cityFormats = frBECityFormats
	d.addressFormats = frBEAddressFormats
	d.streetSuffix = frBEStreetSuffix
	d.cityNames = frBECityNames
	d.province = frBEProvince

	// Color (extends fr_FR\Color)
	d.safeColorNames = frFRSafeColorNames
	d.allColorNames = frFRAllColorNames

	// Company (extends fr_FR\Company)
	d.companyFormats = frBECompanyFormats
	d.companySuffix = frBECompanySuffix
	d.catchPhraseNouns = frFRCatchPhraseNoun
	d.catchPhraseVerbs = frFRCatchPhraseVerb
	d.catchPhraseAttrs = frFRCatchPhraseAttr
	d.jobTitleFormat = frFRJobTitleFormat
	d.catchPhraseFn = frCatchPhrase
	d.sirenFn = frSiren
	d.siretFn = frSiret

	// Internet
	d.freeEmailDomain = frBEFreeEmailDomain
	d.tld = frBETLD

	// Payment
	d.bankAccountNumberFn = ibanBankAccountFn("BE")
	d.paymentVatFn = func(g *Generator, spaced bool) string {
		prefix := "BE"
		if spaced {
			prefix = "BE "
		}
		n9, _ := g.RandomNumberWith(9, true)
		return fmt.Sprintf("%s0%d", prefix, n9)
	}

	// PhoneNumber
	d.phoneFormats = frBEPhoneFormats

	// Text fallback to en_US (matching Faker\Factory::getProviderClassname)
	d.baseText = loadCorpus("en_US")

	return d
}
