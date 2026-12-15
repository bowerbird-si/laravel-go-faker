package faker

import (
	"fmt"
	"strconv"
)

// Provenance: nl_BE provider data and generator rules translated from
// fakerphp/faker v1.24.1 (src/Faker/Provider/nl_BE/*), MIT License.

var (
	nlBEFirstNameMale = []string{
		"Aaron", "Adam", "Adrien", "Alessio", "Alexander", "Alexandre", "Alexis", "Antoine", "Arne",
		"Arthur", "Axel", "Ayoub", "Baptiste", "Benjamin", "Clément", "Daan", "David", "Diego", "Dylan",
		"Elias", "Emiel", "Emile", "Enzo", "Ethan", "Ferre", "Finn", "Florian", "Gabriel", "Gilles",
		"Guillaume", "Hamza", "Hugo", "Ilias", "Janne", "Jarne", "Jasper", "Jelle", "Jonas", "Jules",
		"Julien", "Kato", "Kobe", "Lander", "Lars", "Leon", "Liam", "Linde", "Loïc", "Louis", "Lowie",
		"Luca", "Lucas", "Lukas", "Martin", "Mathéo", "Mathias", "Mathis", "Mathys", "Mats", "Matteo",
		"Mauro", "Maxim", "Maxime", "Mehdi", "Milan", "Mohamed", "Mohammed", "Nathan", "Nicolas",
		"Niels", "Noah", "Noé", "Nolan", "Nore", "Quinten", "Raphaël", "Rayan", "Robbe", "Robin",
		"Romain", "Ruben", "Rune", "Sacha", "Sam", "Samuel", "Sander", "Seppe", "Simon", "Stan", "Théo",
		"Thomas", "Tibo", "Tom", "Tristan", "Tuur", "Vic", "Victor", "Vince", "Warre", "Xander", "Yanis",
	}
	nlBEFirstNameFemale = []string{
		"Alexia", "Alice", "Alicia", "Alyssa", "Amber", "Amélie", "Amy", "Anaïs", "Anna", "Anouk",
		"Axelle", "Aya", "Bo", "Camille", "Célia", "Charlotte", "Chiara", "Chloé", "Clara",
		"Clémence", "Elena", "Elias", "Eline", "Elisa", "Elise", "Ella", "Eloïse", "Emilie", "Emma",
		"Estelle", "Eva", "Febe", "Femke", "Fien", "Fleur", "Giulia", "Hajar", "Hanne", "Helena", "Ines",
		"Inès", "Jade", "Jana", "Jeanne", "Julia", "Julie", "Juliette", "Kaat", "Lana", "Lara", "Laura",
		"Laure", "Léa", "Lena", "Lien", "Lilou", "Lily", "Lina", "Lisa", "Lise", "Lola", "Lore",
		"Lotte", "Louise", "Luna", "Maëlle", "Malak", "Manon", "Margaux", "Margot", "Marie", "Marion",
		"Maya", "Merel", "Mila", "Nina", "Noa", "Noémie", "Noor", "Nora", "Océane", "Olivia",
		"Pauline", "Rania", "Robin", "Romane", "Roos", "Salma", "Sara", "Sarah", "Senne", "Siebe",
		"Sofia", "Tess", "Victoria", "Wout", "Yana", "Yasmine", "Zoé", "Zoë",
	}
	nlBELastName = []string{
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
	nlBEPostcodes = []string{
		"2970", "3700", "7510", "9420", "8511", "3800", "9300", "9880", "3200", "8700", "8211", "2630",
		"4557", "4280", "3930", "5590", "5362", "4219", "6280", "9991", "8660", "1790", "9051", "5544",
		"4317", "5310", "6250", "5070", "3570", "5550", "4432", "1652", "8690", "4540", "6680", "6953",
		"4770", "6997", "7750", "5300", "1070", "6150", "4821", "4031", "7387", "5537", "6721", "6890",
		"4430", "5500", "5520", "4520", "4160", "7640", "2000", "2018", "2020", "2030", "2040", "2050",
		"2060", "2099", "7910", "8570", "9200", "9400", "5170", "7811", "4990", "1390", "8850", "2370",
		"4601", "6700", "7181", "5060", "6870", "3665", "9404", "9890", "7040", "1730", "8310", "1007",
		"9960", "6860", "3460", "5330", "9800", "7800", "6791", "3404", "3384", "6717", "7941", "6790",
		"7972", "4880", "5660", "6880", "7382", "6706", "1367", "5580", "8630", "8580", "4260", "3271",
		"4340", "4400", "6900", "4630", "4920", "3128", "9310", "2387", "4837", "6464", "6460", "5555",
		"7730", "5377", "7380", "1470", "5190", "9860", "2490", "6951", "6500", "4671", "5570", "7534",
		"5370", "6940", "7971", "4983", "4690", "9968", "7830", "6600", "3870", "4651", "7130", "7331",
		"7870", "7604", "1401", "9520", "8531", "9150", "4052", "6980", "1320", "6594", "7532", "3960",
	}
	nlBEStreetAddressFormats = []string{
		"{{streetName}} {{buildingNumber}}",
	}
	nlBEStreetNameFormats = []string{
		"{{lastName}}{{streetSuffix}}",
	}
	nlBECityFormats = []string{
		"{{cityName}}",
	}
	nlBEAddressFormats = []string{
		"{{streetAddress}}\n {{postcode}} {{city}}",
	}
	nlBEStreetSuffix = []string{
		"baan", "boulevard", "dreef", "hof", "laan", "pad", "ring", "singel", "steeg", "straat", "weg",
	}
	nlBECityNames = []string{
		"Aalst", "Aarlen", "Aarschot", "Aat", "Andenne", "Antoing", "Antwerpen", "Bastenaken",
		"Beringen", "Beaumont", "Beauraing", "Bergen", "Bilzen", "Binche", "Blankenberge", "Borgloon",
		"Borgworm", "Bouillon", "Bree", "Brugge", "Brussel", "Charleroi", "Châtelet", "Chièvres",
		"Chimay", "Chiny", "Ciney", "Couvin", "Damme", "Deinze", "Dendermonde", "Diest", "Diksmuide",
		"Dilsen-Stokkem", "Dinant", "Doornik", "Durbuy", "Edingen", "Eeklo", "Eupen", "Fleurus",
		"Florenville", "Fontaine-l'Evêque", "Fosses-la-Ville", "Geel", "Geldenaken", "Gembloers",
		"Genepiën", "Genk", "Gent", "Geraardsbergen", "Gistel", "'s-Gravenbrakel", "Halen", "Halle",
		"Hamont-Achel", "Hannuit", "Harelbeke", "Hasselt", "Herentals", "Herk-de-Stad", "Herstal",
		"Herve", "Hoei", "Hoogstraten", "Houffalize", "Ieper", "Izegem", "Komen-Waasten", "Kortrijk",
		"La Louvière", "La Roche-en-Ardenne", "Landen", "Le Rœulx", "Lessen", "Leuze-en-Hainaut",
		"Leuven", "Lier", "Limburg", "Lo-Reninge", "Lokeren", "Lommel", "Luik", "Maaseik", "Malmedy",
		"Marche-en-Famenne", "Mechelen", "Menen", "Mesen", "Moeskroen", "Mortsel", "Namen",
		"Neufchâteau", "Nieuwpoort", "Nijvel", "Ninove", "Oostende", "Ottignies", "Oudenaarde",
		"Oudenburg", "Peer", "Péruwelz", "Philippeville", "Poperinge", "Rochefort", "Roeselare",
		"Ronse", "Saint-Ghislain", "Saint-Hubert", "Sankt Vith", "Scherpenheuvel-Zichem", "Seraing",
		"Sint-Niklaas", "Sint-Truiden", "Spa", "Stavelot", "Thuin", "Tielt", "Tienen", "Tongeren",
		"Torhout", "Turnhout", "Verviers", "Veurne", "Vilvoorde", "Virton", "Walcourt", "Waregem",
		"Waver", "Wervik", "Wezet", "Zinnik", "Zottegem", "Zoutleeuw",
	}
	nlBEState = []string{
		"Antwerpen", "Limburg", "Oost-Vlaanderen", "Vlaams-Brabant", "West-Vlaanderen", "Henegouwen",
		"Luik", "Luxemburg", "Namen", "Waals-Brabant",
	}
	nlBECountry = []string{
		"Afghanistan", "Albanië", "Algerije", "Amerikaans-Samoa", "Andorra", "Angola",
		"Amerikaanse Virgineilanden", "Anguilla", "Antartica", "Antigua en Barbuda", "Argentinië",
		"Armenië", "Aruba", "Australië", "Azerbeidzjan", "Bahamas", "Bahrein", "Bangladesh",
		"Barbados", "België", "Belize", "Benin", "Bermuda", "Bhutan", "Bolivia", "Bosnië-Herzegovina",
		"Botswana", "Bouvet Eiland (Bouvetoya)", "Brazilië", "Britse Maagdeneilanden",
		"Brunei Darussalam", "Bulgarije", "Burkina Faso", "Burundi", "Cambodja", "Canada",
		"Centraal-Afrikaanse Republiek", "Chili", "China", "Christmaseiland", "Cocoseilanden",
		"Colombia", "Comoren", "Congo", "Cookeilanden", "Costa Rica", "Cuba", "Cyprus", "Denemarken",
		"Djibouti", "Dominica", "Dominicaanse Republiek", "Duitsland", "Ecuador", "Egypte",
		"El salvador", "Equatoriaal-Guinea", "Eritrea", "Estland", "Ethiopië", "Faroe Eilanden",
		"Falklandeilanden", "Fiji", "Finland", "Frankrijk", "Frans-Guyana", "Frans-Polynesië",
		"Franse Zuidelijke en Antarctische Gebieden", "Gabon", "Gambia", "Georgië", "Ghana",
		"Gibraltar", "Griekenland", "Groenland", "Grenada", "Guadeloupe", "Guam", "Guatemala",
		"Guernsey", "Guinee", "Guinee-Bissau", "Guyana", "Haïti", "Heard en McDonaldeilanden",
		"Honduras", "Hong Kong", "Hongarije", "IJsland", "India", "Indonesië", "Iran", "Irak",
		"Ierland", "Man", "Israel", "Ivoorkust", "Italië", "Jamaica", "Japan", "Jersey", "Jordanië",
		"Jemen", "Kazachstan", "Kenia", "Kleinere afgelegen eilanden van de Verenigde staten",
		"Kiribati", "Korea", "Koeweit", "Kirgizië", "Kameroen", "Kaapverdië", "Kaaimaneilanden",
		"Kroatië", "Laos", "Letland", "Libanon", "Lesotho", "Liberia", "Libië", "Liechtenstein",
		"Litouwen", "Luxemburg", "Macau", "Macedonië", "Madagascar", "Malawi", "Maleisië", "Maldiven",
		"Mali", "Malta", "Marshalleilanden", "Martinique", "Mauritus", "Mauritania", "Mayotte", "Mexico",
		"Micronesië", "Moldavië", "Monaco", "Mongolië", "Montenegro", "Monsterrat", "Marokko",
		"Mozambique", "Myanmar", "Namibië", "Nauru", "Nepal", "Nederlandse Antillen", "Nederland",
		"Nieuw-Caledonië", "Nieuw-Zeeland", "Nicaragua", "Niger", "Nigeria", "Niue", "Norfolk",
		"Noordelijke Marianen", "Noorwegen", "Oman", "Oostenrijk", "Oeganda", "Oekraïne", "Oezbakistan",
		"Pakistan", "Palau", "Palestina", "Panama", "Papoea-Nieuw-Guinea", "Paraguay", "Peru",
		"Filipijnen", "Pitcairneilanden", "Polen", "Portugal", "Puerto Rico", "Qatar", "Réunion",
		"Roemenië", "Rusland", "Rwanda", "Rwanda", "Sint-Bartholomeus", "Sint-Helena",
		"Saint Kitts en Nevis", "Saint Lucia", "Sint Maarten", "Saint-Pierre en Miquelon",
		"Saint Vincent en de Grenadines", "Samoa", "San Marino", "Sao Toma en Principe",
		"Saoedi-Arabië", "Senegal", "Servië", "Seychellen", "Sierra Leone", "Singapore", "Slovenië",
		"Salomonseilanden", "Somalië", "Spanje", "Sri Lanka", "Soedan", "Suriname",
		"Spitsbergen en Jan Mayen", "Swaziland", "Zweden", "Zwitserland", "Syrië", "Taiwan",
		"Tadzjikistan", "Tanzania", "Thailand", "Tsjaad", "Timor-Leste", "Togo", "Tokelau-eilanden",
		"Tonga", "Trinidad en Trobago", "Tunesië", "Turkije", "Turkmenistan",
		"Turks- en Caicoseilanden", "Tuvalu", "Tsjechische Republiek", "Uruguay", "Vanuatu", "Venezuela",
		"Verenigde Arabische Emiraten", "Verenigd Koninkrijk", "Verenigde Staten van Amerika",
		"Vaticaanstad", "Vietnam", "Wallis en Futuna", "Westerlijke Shara", "Wit-Rusland", "Zambia",
		"Zuid-Afrika", "Zuid-Georgia en de Zuidelijke Sandwicheilanden", "Zimbabwe",
	}
	nlBECompanyFormats = []string{
		"{{lastName}} {{companySuffix}}", "{{lastName}}",
	}
	nlBECompanySuffix = []string{
		"VZW", "Comm.V", "VOF", "BVBA", "EBVBA", "ESV", "NV", "Comm.VA", "CVOA", "CVBA", "& Zonen",
		"& Zn",
	}
	nlBEFreeEmailDomain = []string{
		"gmail.com", "hotmail.com", "yahoo.com", "advalvas.be",
	}
	nlBETLD = []string{
		"com", "com", "com", "net", "org", "be", "be", "be",
	}
	nlBEPhoneFormats = []string{
		"+32(0)########", "+32(0)### ######", "+32(0)# #######", "0#########", "0### ######",
		"0### ### ###", "0### ## ## ##", "0## ######", "0## ## ## ##", "0# #######", "0# ### ## ##",
	}
)

func init() {
	registerLocale("nl_BE", buildLocaleNlBE)
}

func buildLocaleNlBE() *localeData {
	d := newBaseLocaleData("nl_BE")

	// Person
	d.firstNameMale = nlBEFirstNameMale
	d.firstNameFemale = nlBEFirstNameFemale
	d.lastName = nlBELastName
	d.rrnFn = func(g *Generator, gender Gender) string {
		middle := g.rng.IntRange(1, 997)
		switch gender {
		case GenderMale:
			if middle%2 == 0 {
				middle++
			}
		case GenderFemale:
			if middle%2 == 1 {
				middle++
			}
		}
		midStr := fmt.Sprintf("%03d", middle)
		dt := g.DateTimeThisCentury()
		dob := formatPHPDate(dt, "ymd")
		help := ""
		if dt.Year() >= 2000 {
			help = "2"
		}
		check, _ := strconv.ParseInt(help+dob+midStr, 10, 64)
		rest := fmt.Sprintf("%02d", 97-(check%97))
		return dob + midStr + rest
	}

	// Address
	d.postcodeFn = func(g *Generator) string { return g.pickString(nlBEPostcodes) }
	d.streetAddressFormats = nlBEStreetAddressFormats
	d.streetNameFormats = nlBEStreetNameFormats
	d.cityFormats = nlBECityFormats
	d.addressFormats = nlBEAddressFormats
	d.streetSuffix = nlBEStreetSuffix
	d.cityNames = nlBECityNames
	d.state = nlBEState
	d.country = nlBECountry

	// Company
	d.companyFormats = nlBECompanyFormats
	d.companySuffix = nlBECompanySuffix

	// Internet
	d.freeEmailDomain = nlBEFreeEmailDomain
	d.tld = nlBETLD

	// Payment
	d.bankAccountNumberFn = ibanBankAccountFn("BE")
	d.paymentVatFn = func(g *Generator, spaced bool) string {
		prefix := "BE"
		if spaced {
			prefix = "BE "
		}
		firstSeven, _ := g.RandomNumberWith(7, true)
		checksum := 97 - (firstSeven % 97)
		return fmt.Sprintf("%s0%d%02d", prefix, firstSeven, checksum)
	}

	// PhoneNumber
	d.phoneFormats = nlBEPhoneFormats

	// Text
	d.baseText = loadCorpus("nl_BE")

	return d
}
