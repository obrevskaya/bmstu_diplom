import json
# list1 = ['j', 't', 'w', 'x', 'c', 'z', 'l', 'r', 'f', 'h', 'h', 'v', 'k', 'a', 's', 'd', 'q', 'e', 'g', 'y']
# list2 = [8, 6, -3, -10, -2, -2, -4, 6, 1, 2, -3, 7, 13, -3, 13, 11, 13]
# N = 19
# ans = dict()
# print(len(list1), len(list2))
# for i in range(N):
#     if i < len(list1) and i < len(list2):
#         ans[list1[i]] = list2[i]
#     if i >= len (list2):
#         ans[list1[i]] = i
#
# print(ans)
# print(ans['h'])

import json

data = {
    "Valute": {
        "AUD": {
            "ID": "R01010",
            "NumCode": "036",
            "CharCode": "AUD",
            "Nominal": 1,
            "Name": "Австралийский доллар",
            "Value": 59.3355,
            "Previous": 59.4847
        },
        "AZN": {
            "ID": "R01020A",
            "NumCode": "944",
            "CharCode": "AZN",
            "Nominal": 1,
            "Name": "Азербайджанский манат",
            "Value": 51.816,
            "Previous": 51.9308
        },
        "GBP": {
            "ID": "R01035",
            "NumCode": "826",
            "CharCode": "GBP",
            "Nominal": 1,
            "Name": "Фунт стерлингов Соединенного королевства",
            "Value": 114.0553,
            "Previous": 114.6259
        },
        "AMD": {
            "ID": "R01060",
            "NumCode": "051",
            "CharCode": "AMD",
            "Nominal": 100,
            "Name": "Армянских драмов",
            "Value": 22.6894,
            "Previous": 22.755
        },
        "BYN": {
            "ID": "R01090B",
            "NumCode": "933",
            "CharCode": "BYN",
            "Nominal": 1,
            "Name": "Белорусский рубль",
            "Value": 27.6508,
            "Previous": 27.6081
        },
        "BGN": {
            "ID": "R01100",
            "NumCode": "975",
            "CharCode": "BGN",
            "Nominal": 1,
            "Name": "Болгарский лев",
            "Value": 49.1007,
            "Previous": 49.232
        },
        "BRL": {
            "ID": "R01115",
            "NumCode": "986",
            "CharCode": "BRL",
            "Nominal": 1,
            "Name": "Бразильский реал",
            "Value": 16.231,
            "Previous": 16.1808
        },
        "HUF": {
            "ID": "R01135",
            "NumCode": "348",
            "CharCode": "HUF",
            "Nominal": 100,
            "Name": "Венгерских форинтов",
            "Value": 24.657,
            "Previous": 24.5878
        },
        "VND": {
            "ID": "R01150",
            "NumCode": "704",
            "CharCode": "VND",
            "Nominal": 10000,
            "Name": "Вьетнамских донгов",
            "Value": 36.3156,
            "Previous": 36.4126
        },
        "HKD": {
            "ID": "R01200",
            "NumCode": "344",
            "CharCode": "HKD",
            "Nominal": 1,
            "Name": "Гонконгский доллар",
            "Value": 11.3019,
            "Previous": 11.3328
        },
        "GEL": {
            "ID": "R01210",
            "NumCode": "981",
            "CharCode": "GEL",
            "Nominal": 1,
            "Name": "Грузинский лари",
            "Value": 32.683,
            "Previous": 32.5561
        },
        "DKK": {
            "ID": "R01215",
            "NumCode": "208",
            "CharCode": "DKK",
            "Nominal": 1,
            "Name": "Датская крона",
            "Value": 12.8711,
            "Previous": 12.9051
        },
        "AED": {
            "ID": "R01230",
            "NumCode": "784",
            "CharCode": "AED",
            "Nominal": 1,
            "Name": "Дирхам ОАЭ",
            "Value": 23.9856,
            "Previous": 24.0388
        },
        "USD": {
            "ID": "R01235",
            "NumCode": "840",
            "CharCode": "USD",
            "Nominal": 1,
            "Name": "Доллар США",
            "Value": 88.0872,
            "Previous": 88.2824
        },
        "EUR": {
            "ID": "R01239",
            "NumCode": "978",
            "CharCode": "EUR",
            "Nominal": 1,
            "Name": "Евро",
            "Value": 96.3046,
            "Previous": 96.2637
        },
        "EGP": {
            "ID": "R01240",
            "NumCode": "818",
            "CharCode": "EGP",
            "Nominal": 10,
            "Name": "Египетских фунтов",
            "Value": 18.2655,
            "Previous": 18.3786
        },
        "INR": {
            "ID": "R01270",
            "NumCode": "356",
            "CharCode": "INR",
            "Nominal": 10,
            "Name": "Индийских рупий",
            "Value": 10.5395,
            "Previous": 10.5629
        },
        "IDR": {
            "ID": "R01280",
            "NumCode": "360",
            "CharCode": "IDR",
            "Nominal": 10000,
            "Name": "Индонезийских рупий",
            "Value": 54.3647,
            "Previous": 54.5829
        },
        "KZT": {
            "ID": "R01335",
            "NumCode": "398",
            "CharCode": "KZT",
            "Nominal": 100,
            "Name": "Казахстанских тенге",
            "Value": 18.5595,
            "Previous": 18.6845
        },
        "CAD": {
            "ID": "R01350",
            "NumCode": "124",
            "CharCode": "CAD",
            "Nominal": 1,
            "Name": "Канадский доллар",
            "Value": 64.363,
            "Previous": 64.6095
        },
        "QAR": {
            "ID": "R01355",
            "NumCode": "634",
            "CharCode": "QAR",
            "Nominal": 1,
            "Name": "Катарский риал",
            "Value": 24.1998,
            "Previous": 24.2534
        },
        "KGS": {
            "ID": "R01370",
            "NumCode": "417",
            "CharCode": "KGS",
            "Nominal": 10,
            "Name": "Киргизских сомов",
            "Value": 10.3683,
            "Previous": 10.3578
        },
        "CNY": {
            "ID": "R01375",
            "NumCode": "156",
            "CharCode": "CNY",
            "Nominal": 1,
            "Name": "Китайский юань",
            "Value": 12.0537,
            "Previous": 12.0492
        },
        "MDL": {
            "ID": "R01500",
            "NumCode": "498",
            "CharCode": "MDL",
            "Nominal": 10,
            "Name": "Молдавских леев",
            "Value": 49.7322,
            "Previous": 49.7422
        },
        "NZD": {
            "ID": "R01530",
            "NumCode": "554",
            "CharCode": "NZD",
            "Nominal": 1,
            "Name": "Новозеландский доллар",
            "Value": 53.557,
            "Previous": 53.5212
        },
        "NOK": {
            "ID": "R01535",
            "NumCode": "578",
            "CharCode": "NOK",
            "Nominal": 10,
            "Name": "Норвежских крон",
            "Value": 81.5117,
            "Previous": 81.9767
        },
        "PLN": {
            "ID": "R01565",
            "NumCode": "985",
            "CharCode": "PLN",
            "Nominal": 1,
            "Name": "Польский злотый",
            "Value": 22.4655,
            "Previous": 22.5884
        },
        "RON": {
            "ID": "R01585F",
            "NumCode": "946",
            "CharCode": "RON",
            "Nominal": 1,
            "Name": "Румынский лей",
            "Value": 19.4008,
            "Previous": 19.3793
        },
        "XDR": {
            "ID": "R01589",
            "NumCode": "960",
            "CharCode": "XDR",
            "Nominal": 1,
            "Name": "СДР (специальные права заимствования)",
            "Value": 116.8212,
            "Previous": 117.1737
        },
        "SGD": {
            "ID": "R01625",
            "NumCode": "702",
            "CharCode": "SGD",
            "Nominal": 1,
            "Name": "Сингапурский доллар",
            "Value": 65.585,
            "Previous": 65.6668
        },
        "TJS": {
            "ID": "R01670",
            "NumCode": "972",
            "CharCode": "TJS",
            "Nominal": 10,
            "Name": "Таджикских сомони",
            "Value": 82.6194,
            "Previous": 82.7125
        },
        "THB": {
            "ID": "R01675",
            "NumCode": "764",
            "CharCode": "THB",
            "Nominal": 10,
            "Name": "Таиландских батов",
            "Value": 24.5068,
            "Previous": 24.3793
        },
        "TRY": {
            "ID": "R01700J",
            "NumCode": "949",
            "CharCode": "TRY",
            "Nominal": 10,
            "Name": "Турецких лир",
            "Value": 26.6511,
            "Previous": 26.8038
        },
        "TMT": {
            "ID": "R01710A",
            "NumCode": "934",
            "CharCode": "TMT",
            "Nominal": 1,
            "Name": "Новый туркменский манат",
            "Value": 25.1678,
            "Previous": 25.2235
        },
        "UZS": {
            "ID": "R01717",
            "NumCode": "860",
            "CharCode": "UZS",
            "Nominal": 10000,
            "Name": "Узбекских сумов",
            "Value": 69.9881,
            "Previous": 70.023
        },
        "UAH": {
            "ID": "R01720",
            "NumCode": "980",
            "CharCode": "UAH",
            "Nominal": 10,
            "Name": "Украинских гривен",
            "Value": 21.3506,
            "Previous": 21.5267
        },
        "CZK": {
            "ID": "R01760",
            "NumCode": "203",
            "CharCode": "CZK",
            "Nominal": 10,
            "Name": "Чешских крон",
            "Value": 38.0918,
            "Previous": 37.9481
        },
        "SEK": {
            "ID": "R01770",
            "NumCode": "752",
            "CharCode": "SEK",
            "Nominal": 10,
            "Name": "Шведских крон",
            "Value": 83.1128,
            "Previous": 83.4579
        },
        "CHF": {
            "ID": "R01775",
            "NumCode": "756",
            "CharCode": "CHF",
            "Nominal": 1,
            "Name": "Швейцарский франк",
            "Value": 99.2644,
            "Previous": 98.6175
        },
        "RSD": {
            "ID": "R01805F",
            "NumCode": "941",
            "CharCode": "RSD",
            "Nominal": 100,
            "Name": "Сербских динаров",
            "Value": 82.0594,
            "Previous": 82.1736
        },
        "ZAR": {
            "ID": "R01810",
            "NumCode": "710",
            "CharCode": "ZAR",
            "Nominal": 10,
            "Name": "Южноафриканских рэндов",
            "Value": 48.4867,
            "Previous": 48.5751
        },
        "KRW": {
            "ID": "R01815",
            "NumCode": "410",
            "CharCode": "KRW",
            "Nominal": 1000,
            "Name": "Вон Республики Корея",
            "Value": 63.555,
            "Previous": 63.8848
        },
        "JPY": {
            "ID": "R01820",
            "NumCode": "392",
            "CharCode": "JPY",
            "Nominal": 100,
            "Name": "Японских иен",
            "Value": 55.572,
            "Previous": 55.7409
        }
    }
}

# Извлечение валют из словаря и сортировка по CharCode
sorted_valutes = sorted(data["Valute"].values(), key=lambda x: x["CharCode"])

# Печать отсортированных валют
print(len(sorted_valutes))
print(sorted_valutes[len(sorted_valutes) - 22])

