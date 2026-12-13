package statsdb

import (
	"strings"

	"worldline/internal/kernel"
)

// GeneratedIdentity holds culturally authentic bilingual name and nationality fields.
type GeneratedIdentity struct {
	FirstNameEN   string
	LastNameEN    string
	FullNameEN    string
	FirstNameRU   string
	LastNameRU    string
	FullNameRU    string
	NationalityEN string
	NationalityRU string
	Culture       string
}

type biName struct {
	en string
	ru string
}

type culturePool struct {
	first []biName
	last  []biName
}

var culturePools = map[string]culturePool{
	"germanic": {
		first: []biName{
			{"Lukas", "Лукас"},
			{"Hannah", "Ханна"},
			{"Jonas", "Йонас"},
			{"Clara", "Клара"},
			{"Felix", "Феликс"},
			{"Lena", "Лена"},
			{"Maximilian", "Максимилиан"},
			{"Sofia", "София"},
			{"Moritz", "Мориц"},
			{"Emma", "Эмма"},
			{"Niklas", "Никлас"},
			{"Mia", "Мия"},
			{"Paul", "Пауль"},
			{"Anna", "Анна"},
			{"Jan", "Ян"},
			{"Laura", "Лаура"},
		},
		last: []biName{
			{"Weber", "Вебер"},
			{"Meyer", "Майер"},
			{"Wagner", "Вагнер"},
			{"Fischer", "Фишер"},
			{"Becker", "Беккер"},
			{"Hoffmann", "Хоффманн"},
			{"Richter", "Рихтер"},
			{"Klein", "Кляйн"},
			{"Schulz", "Шульц"},
			{"Neumann", "Нойманн"},
			{"Zimmermann", "Циммерманн"},
			{"Braun", "Браун"},
		},
	},
	"anglo": {
		first: []biName{
			{"Ethan", "Итан"},
			{"Claire", "Клэр"},
			{"Noah", "Ноа"},
			{"Maya", "Майя"},
			{"Liam", "Лиам"},
			{"Olivia", "Оливия"},
			{"Daniel", "Дэниел"},
			{"Grace", "Грейс"},
			{"Owen", "Оуэн"},
			{"Hannah", "Ханна"},
			{"Caleb", "Калеб"},
			{"Chloe", "Хлоя"},
			{"Lucas", "Лукас"},
			{"Abigail", "Эбигейл"},
			{"Samuel", "Сэмюэл"},
			{"Emily", "Эмили"},
		},
		last: []biName{
			{"Brooks", "Брукс"},
			{"Bennett", "Беннетт"},
			{"Carter", "Картер"},
			{"Hayes", "Хейз"},
			{"Morgan", "Морган"},
			{"Foster", "Фостер"},
			{"Reed", "Рид"},
			{"Parker", "Паркер"},
			{"Collins", "Коллинз"},
			{"Sullivan", "Салливан"},
			{"Turner", "Тёрнер"},
			{"Mitchell", "Митчелл"},
		},
	},
	"japanese": {
		first: []biName{
			{"Haruki", "Харуки"},
			{"Yui", "Юи"},
			{"Ren", "Рэн"},
			{"Hina", "Хина"},
			{"Sora", "Сора"},
			{"Aoi", "Аои"},
			{"Kaito", "Кайто"},
			{"Sakura", "Сакура"},
			{"Yuto", "Юто"},
			{"Mei", "Мэй"},
			{"Daiki", "Дайки"},
			{"Rina", "Рина"},
			{"Takumi", "Такуми"},
			{"Yuna", "Юна"},
			{"Haruto", "Харуто"},
			{"Ayaka", "Аяка"},
		},
		last: []biName{
			{"Sato", "Сато"},
			{"Takahashi", "Такахаси"},
			{"Watanabe", "Ватанабэ"},
			{"Tanaka", "Танака"},
			{"Kobayashi", "Кобаяси"},
			{"Nakamura", "Накамура"},
			{"Yamamoto", "Ямамото"},
			{"Ito", "Ито"},
			{"Fujimoto", "Фудзимото"},
			{"Shimizu", "Симидзу"},
			{"Mori", "Мори"},
			{"Hayashi", "Хаяси"},
		},
	},
	"west_african": {
		first: []biName{
			{"Chinedu", "Чинеду"},
			{"Amara", "Амара"},
			{"Tunde", "Тунде"},
			{"Zainab", "Зайнаб"},
			{"Kofi", "Кофи"},
			{"Ngozi", "Нгози"},
			{"Emeka", "Эмека"},
			{"Amina", "Амина"},
			{"Segun", "Сегун"},
			{"Adaeze", "Адаэзе"},
			{"Babatunde", "Бабатунде"},
			{"Chiamaka", "Чиамака"},
			{"Obinna", "Обинна"},
			{"Ifeoma", "Ифеома"},
			{"Damilola", "Дамилола"},
			{"Yewande", "Йеванде"},
		},
		last: []biName{
			{"Okafor", "Окафор"},
			{"Adeyemi", "Адейеми"},
			{"Balogun", "Балогун"},
			{"Mensah", "Менса"},
			{"Eze", "Эзе"},
			{"Ogunleye", "Огунлейе"},
			{"Diallo", "Диалло"},
			{"Nwosu", "Нвосу"},
			{"Adebayo", "Адебайо"},
			{"Chukwu", "Чукву"},
			{"Lawal", "Лаваль"},
			{"Boateng", "Боатенг"},
		},
	},
	"turkish": {
		first: []biName{
			{"Emre", "Эмре"},
			{"Elif", "Элиф"},
			{"Kerem", "Керем"},
			{"Zeynep", "Зейнеп"},
			{"Mert", "Мерт"},
			{"Defne", "Дефне"},
			{"Deniz", "Дениз"},
			{"Selin", "Селин"},
			{"Arda", "Арда"},
			{"Ece", "Эдже"},
			{"Kaan", "Каан"},
			{"Derya", "Дерья"},
			{"Burak", "Бурак"},
			{"Asli", "Аслы"},
			{"Onur", "Онур"},
			{"Melis", "Мелис"},
		},
		last: []biName{
			{"Yilmaz", "Йылмаз"},
			{"Kaya", "Кая"},
			{"Demir", "Демир"},
			{"Celik", "Челик"},
			{"Sahin", "Шахин"},
			{"Yildiz", "Йылдыз"},
			{"Aydin", "Айдын"},
			{"Ozturk", "Озтюрк"},
			{"Arslan", "Арслан"},
			{"Dogan", "Доган"},
			{"Koc", "Коч"},
			{"Kurt", "Курт"},
		},
	},
	"southeast_asian": {
		first: []biName{
			{"Wei Lin", "Вэй Лин"},
			{"Mei Ling", "Мэй Лин"},
			{"Arif", "Ариф"},
			{"Siti", "Сити"},
			{"Jia Hao", "Цзя Хао"},
			{"Nadia", "Надя"},
			{"Minh", "Минь"},
			{"Hui Min", "Хуэй Минь"},
			{"Rizky", "Ризки"},
			{"Linh", "Линь"},
			{"Daniel", "Дэниел"},
			{"Ananya", "Ананья"},
			{"Farhan", "Фархан"},
			{"Aisyah", "Айша"},
			{"Bryan", "Брайан"},
			{"Siew Ling", "Сю Лин"},
		},
		last: []biName{
			{"Tan", "Тан"},
			{"Lim", "Лим"},
			{"Lee", "Ли"},
			{"Ng", "Нг"},
			{"Pratama", "Пратама"},
			{"Nguyen", "Нгуен"},
			{"Wong", "Вонг"},
			{"Rahman", "Рахман"},
			{"Chong", "Чонг"},
			{"Santoso", "Сантосо"},
			{"Pham", "Фам"},
			{"Goh", "Го"},
		},
	},
	"east_slavic": {
		first: []biName{
			{"Alexey", "Алексей"},
			{"Alina", "Алина"},
			{"Dmitry", "Дмитрий"},
			{"Elena", "Елена"},
			{"Sergey", "Сергей"},
			{"Maria", "Мария"},
			{"Ivan", "Иван"},
			{"Daria", "Дарья"},
			{"Kirill", "Кирилл"},
			{"Polina", "Полина"},
			{"Andrey", "Андрей"},
			{"Anna", "Анна"},
			{"Mikhail", "Михаил"},
			{"Ekaterina", "Екатерина"},
			{"Nikita", "Никита"},
			{"Olga", "Ольга"},
		},
		last: []biName{
			{"Sokolov", "Соколов"},
			{"Morozov", "Морозов"},
			{"Volkov", "Волков"},
			{"Orlov", "Орлов"},
			{"Kuznetsov", "Кузнецов"},
			{"Lebedev", "Лебедев"},
			{"Smirnov", "Смирнов"},
			{"Novikov", "Новиков"},
			{"Fedorov", "Фёдоров"},
			{"Petrov", "Петров"},
			{"Vasiliev", "Васильев"},
			{"Pavlov", "Павлов"},
		},
	},
	"balkan_slavic": {
		first: []biName{
			{"Marko", "Марко"},
			{"Milica", "Милица"},
			{"Nikola", "Никола"},
			{"Jovana", "Йована"},
			{"Luka", "Лука"},
			{"Ana", "Ана"},
			{"Stefan", "Стефан"},
			{"Ivana", "Ивана"},
			{"Filip", "Филип"},
			{"Maja", "Майя"},
			{"Tomasz", "Томаш"},
			{"Klara", "Клара"},
			{"Stefanos", "Стефан"},
			{"Elena", "Елена"},
			{"Dragan", "Драган"},
			{"Tijana", "Тияна"},
		},
		last: []biName{
			{"Petrovic", "Петрович"},
			{"Jovanovic", "Йованович"},
			{"Kovacevic", "Ковачевич"},
			{"Nikolic", "Николич"},
			{"Markovic", "Маркович"},
			{"Djordjevic", "Джорджевич"},
			{"Novak", "Новак"},
			{"Kowalski", "Ковальский"},
			{"Horvat", "Хорват"},
			{"Popovic", "Попович"},
			{"Stojanovic", "Стоянович"},
			{"Dvorak", "Дворжак"},
		},
	},
	"french": {
		first: []biName{
			{"Lucas", "Лукас"},
			{"Camille", "Камиль"},
			{"Hugo", "Юго"},
			{"Chloe", "Хлоя"},
			{"Louis", "Луи"},
			{"Manon", "Манон"},
			{"Arthur", "Артюр"},
			{"Lea", "Леа"},
			{"Gabriel", "Габриэль"},
			{"Ines", "Инес"},
			{"Theo", "Тео"},
			{"Emma", "Эмма"},
			{"Raphael", "Рафаэль"},
			{"Alice", "Алис"},
			{"Jules", "Жюль"},
			{"Louise", "Луиз"},
			{"Antoine", "Антуан"},
			{"Claire", "Клэр"},
		},
		last: []biName{
			{"Moreau", "Моро"},
			{"Laurent", "Лоран"},
			{"Lefevre", "Лефевр"},
			{"Roux", "Ру"},
			{"Girard", "Жирар"},
			{"Mercier", "Мерсье"},
			{"Dupont", "Дюпон"},
			{"Fontaine", "Фонтен"},
		},
	},
	"hispanic": {
		first: []biName{
			{"Mateo", "Матео"},
			{"Sofia", "София"},
			{"Diego", "Диего"},
			{"Valentina", "Валентина"},
			{"Lucas", "Лукас"},
			{"Camila", "Камила"},
			{"Santiago", "Сантьяго"},
			{"Lucia", "Лусия"},
			{"Alejandro", "Алехандро"},
			{"Mariana", "Мариана"},
			{"Carlos", "Карлос"},
			{"Isabela", "Исабела"},
			{"Javier", "Хавьер"},
			{"Paula", "Паула"},
			{"Andres", "Андрес"},
			{"Daniela", "Даниэла"},
			{"Miguel", "Мигель"},
			{"Carmen", "Кармен"},
		},
		last: []biName{
			{"Herrera", "Эррера"},
			{"Vargas", "Варгас"},
			{"Mendoza", "Мендоса"},
			{"Castillo", "Кастильо"},
			{"Rojas", "Рохас"},
			{"Navarro", "Наварро"},
			{"Salazar", "Саласар"},
			{"Morales", "Моралес"},
		},
	},
	"lusophone": {
		first: []biName{
			{"Gabriel", "Габриэл"},
			{"Beatriz", "Беатрис"},
			{"Rafael", "Рафаэл"},
			{"Helena", "Элена"},
			{"Pedro", "Педру"},
			{"Mariana", "Мариана"},
			{"Tiago", "Тьягу"},
			{"Laura", "Лаура"},
			{"Joao", "Жуан"},
			{"Ines", "Инеш"},
			{"Lucas", "Лукас"},
			{"Sofia", "София"},
			{"Diogo", "Диогу"},
			{"Clara", "Клара"},
			{"Matheus", "Матеус"},
			{"Carolina", "Каролина"},
			{"Bruno", "Бруну"},
			{"Julia", "Жулия"},
		},
		last: []biName{
			{"Silva", "Силва"},
			{"Almeida", "Алмейда"},
			{"Oliveira", "Оливейра"},
			{"Costa", "Коста"},
			{"Ferreira", "Феррейра"},
			{"Pereira", "Перейра"},
			{"Ribeiro", "Рибейру"},
			{"Carvalho", "Карвалью"},
		},
	},
	"italian": {
		first: []biName{
			{"Matteo", "Маттео"},
			{"Giulia", "Джулия"},
			{"Lorenzo", "Лоренцо"},
			{"Chiara", "Кьяра"},
			{"Marco", "Марко"},
			{"Elena", "Элена"},
			{"Alessandro", "Алессандро"},
			{"Sara", "Сара"},
			{"Leonardo", "Леонардо"},
			{"Sofia", "София"},
			{"Francesco", "Франческо"},
			{"Alice", "Аличе"},
			{"Andrea", "Андреа"},
			{"Martina", "Мартина"},
			{"Gabriele", "Габриэле"},
			{"Beatrice", "Беатриче"},
			{"Federico", "Федерико"},
			{"Camilla", "Камилла"},
		},
		last: []biName{
			{"Conti", "Конти"},
			{"Moretti", "Моретти"},
			{"Rossi", "Росси"},
			{"Bianchi", "Бьянки"},
			{"Romano", "Романо"},
			{"Gallo", "Галло"},
			{"Ferrari", "Феррари"},
			{"Marino", "Марино"},
		},
	},
	"nordic": {
		first: []biName{
			{"Erik", "Эрик"},
			{"Astrid", "Астрид"},
			{"Oskar", "Оскар"},
			{"Freja", "Фрейя"},
			{"Mikkel", "Миккель"},
			{"Linnea", "Линнея"},
			{"Henrik", "Хенрик"},
			{"Ingrid", "Ингрид"},
			{"Lars", "Ларс"},
			{"Maja", "Майя"},
			{"Soren", "Сёрен"},
			{"Signe", "Сигне"},
			{"Kasper", "Каспер"},
			{"Ida", "Ида"},
			{"Anders", "Андерс"},
			{"Nora", "Нора"},
			{"Jonas", "Йонас"},
			{"Emma", "Эмма"},
		},
		last: []biName{
			{"Lindqvist", "Линдквист"},
			{"Bergstrom", "Бергстрём"},
			{"Holm", "Хольм"},
			{"Nyman", "Нюман"},
			{"Hansen", "Хансен"},
			{"Solberg", "Сольберг"},
			{"Korhonen", "Корхонен"},
			{"Nieminen", "Ниеминен"},
		},
	},
	"east_asian": {
		first: []biName{
			{"Jihoon", "Джихун"},
			{"Seoyeon", "Соён"},
			{"Ming", "Мин"},
			{"Yuxin", "Юйсинь"},
			{"Minjun", "Минджун"},
			{"Jieun", "Чжиын"},
			{"Hao", "Хао"},
			{"Lin", "Линь"},
			{"Wei", "Вэй"},
			{"Xinyi", "Синьи"},
			{"Junho", "Джунхо"},
			{"Minji", "Минджи"},
			{"Zihan", "Цзыхань"},
			{"Yuna", "Юна"},
			{"Batu", "Бату"},
			{"Saruul", "Саруул"},
			{"Chen", "Чэнь"},
			{"Hana", "Хана"},
		},
		last: []biName{
			{"Park", "Пак"},
			{"Kim", "Ким"},
			{"Chen", "Чэнь"},
			{"Wang", "Ван"},
			{"Zhang", "Чжан"},
			{"Choi", "Чхве"},
			{"Liu", "Лю"},
			{"Jung", "Чон"},
		},
	},
	"south_asian": {
		first: []biName{
			{"Aarav", "Аарав"},
			{"Priya", "Прия"},
			{"Rohan", "Рохан"},
			{"Ananya", "Ананья"},
			{"Vikram", "Викрам"},
			{"Meera", "Мира"},
			{"Kabir", "Кабир"},
			{"Neha", "Неха"},
			{"Arjun", "Арджун"},
			{"Diya", "Дия"},
			{"Aditya", "Адитья"},
			{"Kavya", "Кавья"},
			{"Siddharth", "Сиддхарт"},
			{"Isha", "Иша"},
			{"Vihaan", "Вихаан"},
			{"Pooja", "Пуджа"},
			{"Dev", "Дев"},
			{"Nisha", "Ниша"},
		},
		last: []biName{
			{"Sharma", "Шарма"},
			{"Patel", "Патель"},
			{"Verma", "Верма"},
			{"Nair", "Наир"},
			{"Kapoor", "Капур"},
			{"Mehta", "Мехта"},
			{"Iyer", "Айер"},
			{"Gupta", "Гупта"},
		},
	},
	"mena": {
		first: []biName{
			{"Omar", "Омар"},
			{"Layla", "Лейла"},
			{"Tariq", "Тарик"},
			{"Nour", "Нур"},
			{"Karim", "Карим"},
			{"Yasmin", "Ясмин"},
			{"Zaid", "Зайд"},
			{"Salma", "Сальма"},
			{"Youssef", "Юссеф"},
			{"Amina", "Амина"},
			{"Hassan", "Хасан"},
			{"Mariam", "Марьям"},
			{"Ibrahim", "Ибрагим"},
			{"Lina", "Лина"},
			{"Tarek", "Тарек"},
			{"Nadia", "Надя"},
			{"Sami", "Сами"},
			{"Rania", "Рания"},
		},
		last: []biName{
			{"Haddad", "Хаддад"},
			{"Mansour", "Мансур"},
			{"Al-Rashid", "Аль-Рашид"},
			{"Farouk", "Фарук"},
			{"Nasser", "Насер"},
			{"Khoury", "Хури"},
			{"Saleh", "Салех"},
			{"Zayed", "Зайед"},
		},
	},
	"east_south_african": {
		first: []biName{
			{"Jabari", "Джабари"},
			{"Zuri", "Зури"},
			{"Kamau", "Камау"},
			{"Thandi", "Танди"},
			{"Dawit", "Давит"},
			{"Amani", "Амани"},
			{"Sipho", "Сифо"},
			{"Wanjiku", "Ванджику"},
			{"Baraka", "Барака"},
			{"Asha", "Аша"},
			{"Tendai", "Тендай"},
			{"Rudo", "Рудо"},
			{"Juma", "Джума"},
			{"Neema", "Неема"},
			{"Yonas", "Йонас"},
			{"Mekdes", "Мекдес"},
			{"Mandla", "Мандла"},
			{"Nomsa", "Номса"},
		},
		last: []biName{
			{"Mwangi", "Мванги"},
			{"Ndlovu", "Ндлову"},
			{"Kenyatta", "Кеньятта"},
			{"Dlamini", "Дламини"},
			{"Bekele", "Бекеле"},
			{"Ochieng", "Очиенг"},
			{"Mokoena", "Мокоена"},
			{"Tadesse", "Тадессе"},
		},
	},
	"central_african": {
		first: []biName{
			{"Patrick", "Патрик"},
			{"Chantal", "Шанталь"},
			{"Didier", "Дидье"},
			{"Nadine", "Надин"},
			{"Fabrice", "Фабрис"},
			{"Mireille", "Мирей"},
			{"Yves", "Ив"},
			{"Clarisse", "Кларисс"},
			{"Clement", "Клеман"},
			{"Aline", "Алин"},
			{"Cedric", "Седрик"},
			{"Sandrine", "Сандрин"},
			{"Jean-Luc", "Жан-Люк"},
			{"Solange", "Соланж"},
			{"Blaise", "Блез"},
			{"Estelle", "Эстель"},
			{"Thierry", "Тьерри"},
			{"Beatrice", "Беатрис"},
		},
		last: []biName{
			{"Mukendi", "Мукенди"},
			{"Kasongo", "Касонго"},
			{"Ilunga", "Илунга"},
			{"Nzuzi", "Нзузи"},
			{"Mbala", "Мбала"},
			{"Kalala", "Калала"},
			{"Banza", "Банза"},
			{"Mulamba", "Муламба"},
			{"Kabongo", "Кабонго"},
			{"Mbuyi", "Мбуйи"},
		},
	},
	"south_asian_muslim": {
		first: []biName{
			{"Bilal", "Билал"},
			{"Ayesha", "Аиша"},
			{"Tariq", "Тарик"},
			{"Fatima", "Фатима"},
			{"Hamza", "Хамза"},
			{"Sana", "Сана"},
			{"Imran", "Имран"},
			{"Zainab", "Зайнаб"},
			{"Usman", "Усман"},
			{"Hina", "Хина"},
			{"Zafar", "Зафар"},
			{"Maryam", "Марьям"},
			{"Kamran", "Камран"},
			{"Nadia", "Надя"},
			{"Salman", "Салман"},
			{"Farah", "Фара"},
			{"Saad", "Саад"},
			{"Bushra", "Бушра"},
		},
		last: []biName{
			{"Khan", "Хан"},
			{"Siddiqui", "Сиддики"},
			{"Rahman", "Рахман"},
			{"Chowdhury", "Чоудхури"},
			{"Ahmed", "Ахмед"},
			{"Malik", "Малик"},
			{"Qureshi", "Куреши"},
			{"Hussain", "Хуссейн"},
		},
	},
	"persian": {
		first: []biName{
			{"Darius", "Дариуш"},
			{"Parisa", "Париса"},
			{"Reza", "Реза"},
			{"Maryam", "Марьям"},
			{"Amir", "Амир"},
			{"Soraya", "Сорайя"},
			{"Farhad", "Фархад"},
			{"Narges", "Наргес"},
			{"Rostam", "Ростам"},
			{"Setareh", "Сетаре"},
			{"Kaveh", "Каве"},
			{"Shirin", "Ширин"},
			{"Arman", "Арман"},
			{"Azadeh", "Азаде"},
			{"Sohrab", "Сохраб"},
			{"Niloufar", "Нилуфар"},
			{"Babak", "Бабак"},
			{"Mahsa", "Махса"},
		},
		last: []biName{
			{"Rahimi", "Рахими"},
			{"Ahmadi", "Ахмади"},
			{"Karimi", "Карими"},
			{"Hosseini", "Хоссейни"},
			{"Mohammadi", "Мохаммади"},
			{"Nazari", "Назари"},
			{"Shirazi", "Ширази"},
			{"Azizi", "Азизи"},
		},
	},
	"greek": {
		first: []biName{
			{"Nikos", "Никос"},
			{"Elena", "Елена"},
			{"Kostas", "Костас"},
			{"Sofia", "София"},
			{"Dimitris", "Димитрис"},
			{"Maria", "Мария"},
			{"Georgios", "Георгиос"},
			{"Eleni", "Элени"},
			{"Yiannis", "Яннис"},
			{"Katerina", "Катерина"},
			{"Alexandros", "Александрос"},
			{"Vasiliki", "Василики"},
			{"Andreas", "Андреас"},
			{"Despina", "Деспина"},
			{"Petros", "Петрос"},
			{"Ioanna", "Иоанна"},
			{"Christos", "Христос"},
			{"Niki", "Ники"},
		},
		last: []biName{
			{"Papadopoulos", "Пападопулос"},
			{"Nikolaidis", "Николаидис"},
			{"Georgiou", "Георгиу"},
			{"Dimitriou", "Димитриу"},
			{"Ioannou", "Иоанну"},
			{"Christodoulou", "Христодулу"},
			{"Vasilakis", "Василакис"},
			{"Alexiou", "Алексиу"},
		},
	},
	"caucasus": {
		first: []biName{
			{"Giorgi", "Георгий"},
			{"Nino", "Нино"},
			{"Levan", "Леван"},
			{"Tamar", "Тамар"},
			{"Aram", "Арам"},
			{"Ani", "Ани"},
			{"Davit", "Давид"},
			{"Mariam", "Мариам"},
			{"Tornike", "Торнике"},
			{"Salome", "Саломе"},
			{"Tigran", "Тигран"},
			{"Anahit", "Анаит"},
			{"Nikoloz", "Николоз"},
			{"Ketevan", "Кетеван"},
			{"Hayk", "Айк"},
			{"Lilit", "Лилит"},
			{"Irakli", "Ираклий"},
			{"Nana", "Нана"},
		},
		last: []biName{
			{"Beridze", "Беридзе"},
			{"Kapanadze", "Капанадзе"},
			{"Grigoryan", "Григорян"},
			{"Sargsyan", "Саргсян"},
			{"Maisuradze", "Маисурадзе"},
			{"Petrosyan", "Петросян"},
			{"Lomidze", "Ломидзе"},
			{"Hakobyan", "Акопян"},
		},
	},
	"pacific": {
		first: []biName{
			{"Manu", "Ману"},
			{"Moana", "Моана"},
			{"Tane", "Тане"},
			{"Leilani", "Лейлани"},
			{"Sione", "Сионе"},
			{"Aroha", "Ароха"},
			{"Kava", "Кава"},
			{"Mele", "Меле"},
			{"Sefa", "Сефа"},
			{"Sina", "Сина"},
			{"Pita", "Пита"},
			{"Mere", "Мере"},
			{"Viliami", "Вилиами"},
			{"Langi", "Ланги"},
			{"Tama", "Тама"},
			{"Ana", "Ана"},
			{"Ioane", "Иоане"},
			{"Fetu", "Фету"},
		},
		last: []biName{
			{"Tavita", "Тавита"},
			{"Malo", "Мало"},
			{"Ratu", "Рату"},
			{"Vaka", "Вака"},
			{"Matai", "Матаи"},
			{"Fale", "Фале"},
			{"Tui", "Туи"},
			{"Koro", "Коро"},
		},
	},
}

var isoCultureMap = map[string]string{
	"DEU": "germanic", "AUT": "germanic", "CHE": "germanic", "LUX": "germanic", "LIE": "germanic",
	"NLD": "dutch_flemish", "BEL": "dutch_flemish", "SUR": "dutch_flemish",
	"USA": "anglo", "GBR": "anglo", "CAN": "anglo", "AUS": "anglo", "NZL": "anglo", "GUY": "anglo", "BLZ": "anglo",
	"IRL": "irish_celtic",
	"JAM": "caribbean", "TTO": "caribbean", "BHS": "caribbean", "BRB": "caribbean", "LCA": "caribbean", "GRD": "caribbean", "ATG": "caribbean", "VCT": "caribbean", "DMA": "caribbean", "KNA": "caribbean",
	"JPN": "japanese",
	"NGA": "west_african", "GHA": "west_african", "SLE": "west_african", "LBR": "west_african", "GMB": "west_african",
	"SEN": "west_african_francophone", "CIV": "west_african_francophone", "CMR": "west_african_francophone", "BEN": "west_african_francophone", "TGO": "west_african_francophone", "MLI": "west_african_francophone", "BFA": "west_african_francophone", "NER": "west_african_francophone", "TCD": "west_african_francophone", "GIN": "west_african_francophone",
	"COD": "central_african", "COG": "central_african", "GAB": "central_african", "BDI": "central_african",
	"TUR": "turkish", "AZE": "turkish",
	"KAZ": "central_asian_turkic", "UZB": "central_asian_turkic", "TKM": "central_asian_turkic", "KGZ": "central_asian_turkic",
	"SGP": "singaporean_chinese",
	"MYS": "malay_indonesian", "IDN": "malay_indonesian", "BRN": "malay_indonesian",
	"THA": "thai_khmer_lao", "KHM": "thai_khmer_lao", "LAO": "thai_khmer_lao", "MMR": "thai_khmer_lao",
	"VNM": "vietnamese", "PHL": "filipino",
	"RUS": "east_slavic", "BLR": "east_slavic", "UKR": "east_slavic",
	"ROU": "romanian", "MDA": "romanian",
	"SRB": "balkan_slavic", "HRV": "balkan_slavic", "BIH": "balkan_slavic", "MNE": "balkan_slavic", "BGR": "balkan_slavic", "MKD": "balkan_slavic", "SVN": "balkan_slavic",
	"POL": "west_slavic", "CZE": "west_slavic", "SVK": "west_slavic",
	"ALB": "albanian", "HUN": "hungarian",
	"GRC": "greek", "CYP": "greek",
	"GEO": "caucasus", "ARM": "caucasus",
	"FRA": "french", "MCO": "french", "HTI": "french", "MUS": "french", "SYC": "french",
	"ESP": "hispanic", "AND": "hispanic", "MEX": "hispanic", "ARG": "hispanic", "COL": "hispanic", "CHL": "hispanic", "PER": "hispanic", "VEN": "hispanic", "ECU": "hispanic", "URY": "hispanic", "PRY": "hispanic", "BOL": "hispanic", "CRI": "hispanic", "PAN": "hispanic", "CUB": "hispanic", "DOM": "hispanic", "GTM": "hispanic", "HND": "hispanic", "SLV": "hispanic", "NIC": "hispanic", "PRI": "hispanic",
	"BRA": "lusophone", "PRT": "lusophone", "AGO": "lusophone", "MOZ": "lusophone", "CPV": "lusophone", "TLS": "lusophone",
	"ITA": "italian", "SMR": "italian", "MLT": "italian",
	"SWE": "nordic", "NOR": "nordic", "DNK": "nordic", "FIN": "nordic", "ISL": "nordic",
	"EST": "baltic", "LVA": "baltic", "LTU": "baltic",
	"CHN": "chinese", "TWN": "chinese", "HKG": "chinese", "MAC": "chinese",
	"KOR": "korean", "PRK": "korean",
	"MNG": "mongolian",
	"IND": "south_asian", "LKA": "south_asian", "NPL": "south_asian", "BTN": "south_asian",
	"PAK": "south_asian_muslim", "BGD": "south_asian_muslim", "MDV": "south_asian_muslim",
	"IRN": "persian", "AFG": "persian", "TJK": "persian",
	"ISR": "hebrew_israeli",
	"ARE": "mena", "SAU": "mena", "EGY": "mena", "MAR": "mena", "DZA": "mena", "TUN": "mena", "JOR": "mena", "LBN": "mena", "QAT": "mena", "KWT": "mena", "OMN": "mena", "BHR": "mena", "IRQ": "mena", "LBY": "mena", "SYR": "mena", "YEM": "mena", "SDN": "mena", "MRT": "mena", "PSE": "mena",
	"ETH": "horn_of_africa", "SOM": "horn_of_africa", "DJI": "horn_of_africa",
	"ZAF": "southern_african", "ZMB": "southern_african", "ZWE": "southern_african", "BWA": "southern_african", "NAM": "southern_african", "MWI": "southern_african", "SWZ": "southern_african", "LSO": "southern_african",
	"KEN": "east_south_african", "TZA": "east_south_african", "UGA": "east_south_african", "RWA": "east_south_african", "MDG": "east_south_african", "SSD": "east_south_african",
	"PNG": "pacific", "FJI": "pacific", "SLB": "pacific", "VUT": "pacific", "WSM": "pacific", "TON": "pacific",
}

var nationalityByISO = map[string]biName{
	// 6 Core Active Economies
	"USA": {"American", "Американец"},
	"DEU": {"German", "Немец"},
	"JPN": {"Japanese", "Японец"},
	"SGP": {"Singaporean", "Сингапурец"},
	"TUR": {"Turkish", "Турок"},
	"NGA": {"Nigerian", "Нигериец"},

	// Europe
	"GBR": {"British", "Британец"},
	"FRA": {"French", "Француз"},
	"CHE": {"Swiss", "Швейцарец"},
	"NLD": {"Dutch", "Нидерландец"},
	"SWE": {"Swedish", "Швед"},
	"NOR": {"Norwegian", "Норвежец"},
	"POL": {"Polish", "Поляк"},
	"ESP": {"Spanish", "Испанец"},
	"ITA": {"Italian", "Итальянец"},
	"SRB": {"Serbian", "Серб"},
	"UKR": {"Ukrainian", "Украинец"},
	"ROU": {"Romanian", "Румын"},
	"CZE": {"Czech", "Чех"},
	"HUN": {"Hungarian", "Венгр"},
	"GRC": {"Greek", "Грек"},
	"PRT": {"Portuguese", "Португалец"},
	"AUT": {"Austrian", "Австриец"},
	"BEL": {"Belgian", "Бельгиец"},
	"IRL": {"Irish", "Ирландец"},
	"FIN": {"Finnish", "Финн"},
	"DNK": {"Danish", "Датчанин"},
	"GEO": {"Georgian", "Грузин"},
	"ARM": {"Armenian", "Армянин"},
	"CYP": {"Cypriot", "Киприот"},
	"EST": {"Estonian", "Эстонец"},
	"LVA": {"Latvian", "Латвиец"},
	"LTU": {"Lithuanian", "Литовец"},
	"HRV": {"Croatian", "Хорват"},
	"SVN": {"Slovenian", "Словенец"},
	"SVK": {"Slovak", "Словак"},
	"BGR": {"Bulgarian", "Болгарин"},
	"ALB": {"Albanian", "Албанец"},
	"MNE": {"Montenegrin", "Черногорец"},
	"BIH": {"Bosnian", "Босниец"},
	"MKD": {"Macedonian", "Македонец"},
	"MDA": {"Moldovan", "Молдаванин"},
	"BLR": {"Belarusian", "Белорус"},
	"RUS": {"Russian", "Россиянин"},
	"ISL": {"Icelandic", "Исландец"},
	"LUX": {"Luxembourgish", "Люксембуржец"},
	"MLT": {"Maltese", "Мальтиец"},
	"AND": {"Andorran", "Андоррец"},
	"LIE": {"Liechtensteiner", "Лихтенштейнец"},
	"MCO": {"Monegasque", "Монегаск"},
	"SMR": {"Sammarinese", "Санмаринец"},
	"AZE": {"Azerbaijani", "Азербайджанец"},

	// Asia & Oceania
	"CHN": {"Chinese", "Китаец"},
	"IND": {"Indian", "Индиец"},
	"AUS": {"Australian", "Австралиец"},
	"KOR": {"South Korean", "Южнокореец"},
	"IDN": {"Indonesian", "Индонезиец"},
	"VNM": {"Vietnamese", "Вьетнамец"},
	"THA": {"Thai", "Таец"},
	"MYS": {"Malaysian", "Малайзиец"},
	"PHL": {"Filipino", "Филиппинец"},
	"NZL": {"New Zealander", "Новозеландец"},
	"TWN": {"Taiwanese", "Тайванец"},
	"HKG": {"Hong Konger", "Гонконгец"},
	"KAZ": {"Kazakhstani", "Казахстанец"},
	"UZB": {"Uzbek", "Узбек"},
	"PAK": {"Pakistani", "Пакистанец"},
	"BGD": {"Bangladeshi", "Бангладешец"},
	"LKA": {"Sri Lankan", "Шриланкиец"},
	"NPL": {"Nepalese", "Непалец"},
	"MMR": {"Burmese", "Бирманец"},
	"KHM": {"Cambodian", "Камбоджиец"},
	"LAO": {"Laotian", "Лаосец"},
	"MNG": {"Mongolian", "Монгол"},
	"KGZ": {"Kyrgyz", "Кыргызстанец"},
	"TJK": {"Tajik", "Таджик"},
	"TKM": {"Turkmen", "Туркмен"},
	"AFG": {"Afghan", "Афганец"},
	"BRN": {"Bruneian", "Брунеец"},
	"BTN": {"Bhutanese", "Бутанец"},
	"MDV": {"Maldivian", "Мальдивец"},
	"TLS": {"Timorese", "Тиморец"},
	"PNG": {"Papua New Guinean", "Папуас"},
	"FJI": {"Fijian", "Фиджиец"},
	"SLB": {"Solomon Islander", "Соломоновец"},
	"VUT": {"Ni-Vanuatu", "Вануатец"},
	"WSM": {"Samoan", "Самоанец"},
	"TON": {"Tongan", "Тонганец"},
	"MAC": {"Macanese", "Житель Макао"},
	"PRK": {"North Korean", "Северокореец"},

	// MENA
	"ARE": {"Emirati", "Житель ОАЭ"},
	"SAU": {"Saudi", "Саудовец"},
	"ISR": {"Israeli", "Израильтянин"},
	"EGY": {"Egyptian", "Египтянин"},
	"MAR": {"Moroccan", "Марокканец"},
	"QAT": {"Qatari", "Катарец"},
	"KWT": {"Kuwaiti", "Кувейтец"},
	"OMN": {"Omani", "Оманец"},
	"BHR": {"Bahraini", "Бахрейнец"},
	"JOR": {"Jordanian", "Иорданец"},
	"LBN": {"Lebanese", "Ливанец"},
	"IRQ": {"Iraqi", "Иракец"},
	"IRN": {"Iranian", "Иранец"},
	"TUN": {"Tunisian", "Тунисец"},
	"DZA": {"Algerian", "Алжирец"},
	"LBY": {"Libyan", "Ливиец"},
	"SYR": {"Syrian", "Сириец"},
	"YEM": {"Yemeni", "Йеменец"},
	"SDN": {"Sudanese", "Суданец"},
	"MRT": {"Mauritanian", "Мавританец"},
	"PSE": {"Palestinian", "Палестинец"},

	// Americas & Caribbean
	"BRA": {"Brazilian", "Бразилец"},
	"CAN": {"Canadian", "Канадец"},
	"MEX": {"Mexican", "Мексиканец"},
	"ARG": {"Argentine", "Аргентинец"},
	"CHL": {"Chilean", "Чилиец"},
	"COL": {"Colombian", "Колумбиец"},
	"PER": {"Peruvian", "Перуанец"},
	"VEN": {"Venezuelan", "Венесуэлец"},
	"ECU": {"Ecuadorian", "Эквадорец"},
	"BOL": {"Bolivian", "Боливиец"},
	"PRY": {"Paraguayan", "Парагваец"},
	"URY": {"Uruguayan", "Уругваец"},
	"GUY": {"Guyanese", "Гайанец"},
	"SUR": {"Surinamese", "Суринамец"},
	"PAN": {"Panamanian", "Панамец"},
	"CRI": {"Costa Rican", "Костариканец"},
	"GTM": {"Guatemalan", "Гватемалец"},
	"HND": {"Honduran", "Гондурасец"},
	"SLV": {"Salvadoran", "Сальвадорец"},
	"NIC": {"Nicaraguan", "Никарагуанец"},
	"BLZ": {"Belizean", "Белизец"},
	"DOM": {"Dominican", "Доминиканец"},
	"CUB": {"Cuban", "Кубинец"},
	"HTI": {"Haitian", "Гаитянин"},
	"JAM": {"Jamaican", "Ямаец"},
	"TTO": {"Trinidadian", "Тринидадец"},
	"BHS": {"Bahamian", "Багамец"},
	"BRB": {"Barbadian", "Барбадосец"},
	"PRI": {"Puerto Rican", "Пуэрториканец"},
	"LCA": {"Saint Lucian", "Сент-люсиец"},
	"GRD": {"Grenadian", "Гренадец"},
	"ATG": {"Antiguan", "Антигуанец"},
	"VCT": {"Vincentian", "Сент-винсентец"},
	"DMA": {"Dominican", "Житель Доминики"},
	"KNA": {"Kittitian", "Сент-китсец"},

	// Sub-Saharan Africa
	"ZAF": {"South African", "Южноафриканец"},
	"KEN": {"Kenyan", "Кениец"},
	"ETH": {"Ethiopian", "Эфиоп"},
	"GHA": {"Ghanaian", "Ганец"},
	"TZA": {"Tanzanian", "Танзаниец"},
	"UGA": {"Ugandan", "Угандиец"},
	"AGO": {"Angolan", "Анголец"},
	"CIV": {"Ivorian", "Ивуариец"},
	"CMR": {"Cameroonian", "Камерунец"},
	"SEN": {"Senegalese", "Сенегалец"},
	"RWA": {"Rwandan", "Руандиец"},
	"ZMB": {"Zambian", "Замбиец"},
	"ZWE": {"Zimbabwean", "Зимбабвиец"},
	"MOZ": {"Mozambican", "Мозамбикец"},
	"COD": {"Congolese", "Конголезец"},
	"COG": {"Congolese", "Конголезец"},
	"GAB": {"Gabonese", "Габонец"},
	"BWA": {"Motswana", "Ботсванец"},
	"NAM": {"Namibian", "Намибиец"},
	"MUS": {"Mauritian", "Маврикиец"},
	"MDG": {"Malagasy", "Малагасиец"},
	"MWI": {"Malawian", "Малавиец"},
	"MLI": {"Malian", "Малиец"},
	"BFA": {"Burkinabe", "Буркиниец"},
	"NER": {"Nigerien", "Нигерец"},
	"TCD": {"Chadian", "Чадец"},
	"BEN": {"Beninese", "Бенинец"},
	"TGO": {"Togolese", "Тоголезец"},
	"GIN": {"Guinean", "Гвинеец"},
	"SLE": {"Sierra Leonean", "Сьерралеонец"},
	"LBR": {"Liberian", "Либериец"},
	"GMB": {"Gambian", "Гамбиец"},
	"CPV": {"Cabo Verdean", "Кабовердианец"},
	"BDI": {"Burundian", "Бурундиец"},
	"SOM": {"Somali", "Сомалиец"},
	"SSD": {"South Sudanese", "Южносуданец"},
	"DJI": {"Djiboutian", "Джибутиец"},
	"SWZ": {"Swazi", "Свазилендец"},
	"LSO": {"Mosotho", "Лесотец"},
	"SYC": {"Seychellois", "Сейшелец"},
}

// HasCulture reports whether iso3 has an explicit cultural name pool mapping.
func HasCulture(iso3 string) bool {
	_, ok := isoCultureMap[strings.ToUpper(strings.TrimSpace(iso3))]
	return ok
}

// HasNationality reports whether iso3 has an explicit bilingual EN/RU demonym entry.
func HasNationality(iso3 string) bool {
	_, ok := nationalityByISO[strings.ToUpper(strings.TrimSpace(iso3))]
	return ok
}

func resolveNationality(code string) biName {
	if nat, hasNat := nationalityByISO[code]; hasNat {
		return nat
	}
	if code == "" {
		return biName{"Citizen", "Гражданин"}
	}
	return biName{"Global Citizen", "Гражданин мира"}
}

// GenerateIdentity deterministically creates a culturally authentic bilingual full name and nationality for iso3.
func GenerateIdentity(rng *kernel.RNG, iso3 string) GeneratedIdentity {
	return GenerateIdentityForSex(rng, iso3, "")
}

// GenerateIdentityForSex deterministically selects a sex-matched (even=male, odd=female) culturally authentic
// bilingual first name paired with a surname and nationality for iso3.
func GenerateIdentityForSex(rng *kernel.RNG, iso3, sex string) GeneratedIdentity {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	culture, ok := isoCultureMap[code]
	if !ok {
		culture = "anglo"
	}
	pool := culturePools[culture]
	var f biName
	normSex := strings.ToLower(strings.TrimSpace(sex))
	switch {
	case (normSex == "male" || normSex == "man") && len(pool.first) >= 2:
		half := len(pool.first) / 2
		f = pool.first[rng.IntN(half)*2]
	case (normSex == "female" || normSex == "woman") && len(pool.first) >= 2:
		half := len(pool.first) / 2
		f = pool.first[rng.IntN(half)*2+1]
	default:
		f = pool.first[rng.IntN(len(pool.first))]
	}
	l := pool.last[rng.IntN(len(pool.last))]

	nat := resolveNationality(code)
	return GeneratedIdentity{
		FirstNameEN:   f.en,
		LastNameEN:    l.en,
		FullNameEN:    f.en + " " + l.en,
		FirstNameRU:   f.ru,
		LastNameRU:    l.ru,
		FullNameRU:    f.ru + " " + l.ru,
		NationalityEN: nat.en,
		NationalityRU: nat.ru,
		Culture:       culture,
	}
}

var surnameParticleSet = map[string]bool{
	"al": true, "ben": true, "bin": true, "da": true, "das": true, "de": true,
	"del": true, "della": true, "den": true, "der": true, "des": true, "di": true,
	"dos": true, "du": true, "el": true, "ibn": true, "la": true, "le": true,
	"st": true, "st.": true, "van": true, "von": true,
	"аль": true, "ван": true, "де": true, "фон": true,
}

// ExtractSurname extracts the trailing family surname (including multi-word nobiliary/preposition particles) from a bilingual full name.
func ExtractSurname(fullName string) string {
	fields := strings.Fields(strings.TrimSpace(fullName))
	if len(fields) == 0 {
		return ""
	}
	if len(fields) == 1 {
		return fields[0]
	}
	start := len(fields) - 1
	// Walk backward across at most 2 surname particles while keeping at least fields[0] as the given name.
	for step := 0; step < 2 && start > 1; step++ {
		prev := strings.ToLower(strings.TrimSpace(fields[start-1]))
		if !surnameParticleSet[prev] {
			break
		}
		start--
	}
	return strings.Join(fields[start:], " ")
}

// GenerateRelativeIdentity deterministically creates a culturally authentic bilingual relative identity
// sharing the protagonist's family surname in EN and RU. When female is non-nil, selects strictly from
// female (odd-indexed) or male (even-indexed) first names in the culture pool.
func GenerateRelativeIdentity(rng *kernel.RNG, iso3, surnameEN, surnameRU string, female *bool) GeneratedIdentity {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	culture, ok := isoCultureMap[code]
	if !ok {
		culture = "anglo"
	}
	pool := culturePools[culture]
	var f biName
	if female != nil && len(pool.first) >= 2 {
		half := len(pool.first) / 2
		idx := rng.IntN(half) * 2
		if *female {
			idx++
		}
		f = pool.first[idx]
	} else {
		f = pool.first[rng.IntN(len(pool.first))]
	}
	lastEN := strings.TrimSpace(surnameEN)
	lastRU := strings.TrimSpace(surnameRU)
	if lastEN == "" || lastRU == "" {
		l := pool.last[rng.IntN(len(pool.last))]
		if lastEN == "" {
			lastEN = l.en
		}
		if lastRU == "" {
			lastRU = l.ru
		}
	}
	if female != nil {
		declClass := inferSlavicDeclensionClass(lastEN, lastRU, culture)
		if declClass != "" {
			lastEN = InflectSurnameEN(lastEN, declClass, *female)
			lastRU = InflectSurnameRU(lastRU, declClass, *female)
		}
	}
	nat := resolveNationality(code)
	return GeneratedIdentity{
		FirstNameEN:   f.en,
		LastNameEN:    lastEN,
		FullNameEN:    f.en + " " + lastEN,
		FirstNameRU:   f.ru,
		LastNameRU:    lastRU,
		FullNameRU:    f.ru + " " + lastRU,
		NationalityEN: nat.en,
		NationalityRU: nat.ru,
		Culture:       culture,
	}
}

// HasCulturePool reports whether poolID exists in the naming registry.
func HasCulturePool(poolID string) bool {
	_, ok := culturePools[strings.TrimSpace(poolID)]
	return ok
}

// CulturePoolCounts returns (firstNamesTotal, lastNamesTotal) for poolID.
func CulturePoolCounts(poolID string) (int, int) {
	p, ok := culturePools[strings.TrimSpace(poolID)]
	if !ok {
		return 0, 0
	}
	return len(p.first), len(p.last)
}

var femRussianDemonymOverrides = map[string]string{
	"Россиянин":      "Россиянка",
	"Американец":     "Американка",
	"Немец":          "Немка",
	"Француз":        "Француженка",
	"Турок":          "Турчанка",
	"Японец":         "Японка",
	"Китаец":         "Китаянка",
	"Южнокореец":     "Южнокореянка",
	"Северокореец":   "Северокореянка",
	"Индиец":         "Индианка",
	"Швед":           "Шведка",
	"Поляк":          "Полька",
	"Чех":            "Чешка",
	"Грек":           "Гречанка",
	"Серб":           "Сербка",
	"Хорват":         "Хорватка",
	"Монгол":         "Монголка",
	"Финн":           "Финка",
	"Узбек":          "Узбечка",
	"Таджик":         "Таджичка",
	"Туркмен":        "Туркменка",
	"Белорус":        "Белоруска",
	"Армянин":        "Армянка",
	"Грузин":         "Грузинка",
	"Румын":          "Румынка",
	"Казахстанец":    "Казахстанка",
	"Кыргызстанец":   "Кыргызстанка",
	"Венгр":          "Венгерка",
	"Киприот":        "Киприотка",
	"Словак":         "Словачка",
	"Болгарин":       "Болгарка",
	"Монегаск":       "Монегаска",
	"Папуас":         "Папуаска",
	"Эфиоп":          "Эфиопка",
	"Бразилец":       "Бразильянка",
	"Иракец":         "Жительница Ирака",
	"Гонконгец":      "Жительница Гонконга",
	"Мозамбикец":     "Мозамбичанка",
	"Лаосец":         "Лаотянка",
	"Нигерец":        "Жительница Нигера",
	"Бангладешец":    "Бангладешчанка",
	"Кувейтец":       "Жительница Кувейта",
	"Чадец":          "Жительница Чада",
	"Вануатец":       "Жительница Вануату",
	"Лесотец":        "Жительница Лесото",
	"Соломоновец":    "Жительница Соломоновых Островов",
	"Сент-винсентец": "Жительница Сент-Винсента",
	"Сент-китсец":    "Жительница Сент-Китса",
	"Саудовец":       "Саудовка",
}

// ResolveNationalityForSex returns EN/RU bilingual demonyms with natural feminine Russian inflection when female=true.
func ResolveNationalityForSex(iso3 string, female bool) (string, string) {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	nat := resolveNationality(code)
	if !female {
		return nat.en, nat.ru
	}
	if ov, ok := femRussianDemonymOverrides[nat.ru]; ok {
		return nat.en, ov
	}
	ru := nat.ru
	switch {
	case strings.HasPrefix(ru, "Житель "):
		return nat.en, "Жительница " + strings.TrimPrefix(ru, "Житель ")
	case ru == "Гражданин" || ru == "Гражданин мира":
		return nat.en, strings.Replace(ru, "Гражданин", "Гражданка", 1)
	case strings.HasSuffix(ru, "анин"):
		return nat.en, strings.TrimSuffix(ru, "анин") + "анка"
	case strings.HasSuffix(ru, "янин"):
		return nat.en, strings.TrimSuffix(ru, "янин") + "янка"
	case strings.HasSuffix(ru, "еец"):
		return nat.en, strings.TrimSuffix(ru, "еец") + "ейка"
	case strings.HasSuffix(ru, "иец"):
		return nat.en, strings.TrimSuffix(ru, "иец") + "ийка"
	case strings.HasSuffix(ru, "аец"):
		return nat.en, strings.TrimSuffix(ru, "аец") + "айка"
	case strings.HasSuffix(ru, "ец"):
		return nat.en, strings.TrimSuffix(ru, "ец") + "ка"
	}
	return nat.en, ru
}

var neutralOriginRU = map[string]string{
	// Core 6
	"USA": "Из США", "DEU": "Из Германии", "JPN": "Из Японии", "SGP": "Из Сингапура", "TUR": "Из Турции", "NGA": "Из Нигерии",
	// Europe
	"GBR": "Из Великобритании", "FRA": "Из Франции", "CHE": "Из Швейцарии", "NLD": "Из Нидерландов",
	"SWE": "Из Швеции", "NOR": "Из Норвегии", "POL": "Из Польши", "ESP": "Из Испании",
	"ITA": "Из Италии", "SRB": "Из Сербии", "UKR": "Из Украины", "ROU": "Из Румынии",
	"CZE": "Из Чехии", "HUN": "Из Венгрии", "GRC": "Из Греции", "PRT": "Из Португалии",
	"AUT": "Из Австрии", "BEL": "Из Бельгии", "IRL": "Из Ирландии", "FIN": "Из Финляндии",
	"DNK": "Из Дании", "GEO": "Из Грузии", "ARM": "Из Армении", "CYP": "С Кипра",
	"EST": "Из Эстонии", "LVA": "Из Латвии", "LTU": "Из Литвы", "HRV": "Из Хорватии",
	"SVN": "Из Словении", "SVK": "Из Словакии", "BGR": "Из Болгарии", "ALB": "Из Албании",
	"MNE": "Из Черногории", "BIH": "Из Боснии и Герцеговины", "MKD": "Из Северной Македонии", "MDA": "Из Молдовы",
	"BLR": "Из Беларуси", "RUS": "Из России", "ISL": "Из Исландии", "LUX": "Из Люксембурга",
	"MLT": "С Мальты", "AND": "Из Андорры", "LIE": "Из Лихтенштейна", "MCO": "Из Монако",
	"SMR": "Из Сан-Марино", "AZE": "Из Азербайджана",
	// Asia & Oceania
	"CHN": "Из Китая", "IND": "Из Индии", "AUS": "Из Австралии", "KOR": "Из Южной Кореи",
	"IDN": "Из Индонезии", "VNM": "Из Вьетнама", "THA": "Из Таиланда", "MYS": "Из Малайзии",
	"PHL": "С Филиппин", "NZL": "Из Новой Зеландии", "TWN": "С Тайваня", "HKG": "Из Гонконга",
	"KAZ": "Из Казахстана", "UZB": "Из Узбекистана", "PAK": "Из Пакистана", "BGD": "Из Бангладеш",
	"LKA": "Со Шри-Ланки", "NPL": "Из Непала", "MMR": "Из Мьянмы", "KHM": "Из Камбоджи",
	"LAO": "Из Лаоса", "MNG": "Из Монголии", "KGZ": "Из Кыргызстана", "TJK": "Из Таджикистана",
	"TKM": "Из Туркменистана", "AFG": "Из Афганистана", "BRN": "Из Брунея", "BTN": "Из Бутана",
	"MDV": "С Мальдив", "TLS": "Из Восточного Тимора", "PNG": "Из Папуа — Новой Гвинеи", "FJI": "С Фиджи",
	"SLB": "С Соломоновых Островов", "VUT": "Из Вануату", "WSM": "С Самоа", "TON": "С Тонга",
	"MAC": "Из Макао", "PRK": "Из КНДР",
	// MENA
	"ARE": "Из ОАЭ", "SAU": "Из Саудовской Аравии", "ISR": "Из Израиля", "EGY": "Из Египта",
	"MAR": "Из Марокко", "QAT": "Из Катара", "KWT": "Из Кувейта", "OMN": "Из Омана",
	"BHR": "Из Бахрейна", "JOR": "Из Иордании", "LBN": "Из Ливана", "IRQ": "Из Ирака",
	"IRN": "Из Ирана", "TUN": "Из Туниса", "DZA": "Из Алжира", "LBY": "Из Ливии",
	"SYR": "Из Сирии", "YEM": "Из Йемена", "SDN": "Из Судана", "MRT": "Из Мавритании",
	"PSE": "Из Палестины",
	// Americas & Caribbean
	"BRA": "Из Бразилии", "CAN": "Из Канады", "MEX": "Из Мексики", "ARG": "Из Аргентины",
	"CHL": "Из Чили", "COL": "Из Колумбии", "PER": "Из Перу", "VEN": "Из Венесуэлы",
	"ECU": "Из Эквадора", "BOL": "Из Боливии", "PRY": "Из Парагвая", "URY": "Из Уругвая",
	"GUY": "Из Гайаны", "SUR": "Из Суринама", "PAN": "Из Панамы", "CRI": "Из Коста-Рики",
	"GTM": "Из Гватемалы", "HND": "Из Гондураса", "SLV": "Из Сальвадора", "NIC": "Из Никарагуа",
	"BLZ": "Из Белиза", "DOM": "Из Доминиканской Республики", "CUB": "С Кубы", "HTI": "С Гаити",
	"JAM": "С Ямайки", "TTO": "С Тринидада и Тобаго", "BHS": "С Багам", "BRB": "С Барбадоса",
	"PRI": "Из Пуэрто-Рико", "LCA": "С Сент-Люсии", "GRD": "С Гренады", "ATG": "С Антигуа и Барбуды",
	"VCT": "С Сент-Винсента", "DMA": "С Доминики", "KNA": "С Сент-Китса и Невиса",
	// Sub-Saharan Africa
	"ZAF": "Из ЮАР", "KEN": "Из Кении", "ETH": "Из Эфиопии", "GHA": "Из Ганы",
	"TZA": "Из Танзании", "UGA": "Из Уганды", "AGO": "Из Анголы", "CIV": "Из Кот-д'Ивуара",
	"CMR": "Из Камеруна", "SEN": "Из Сенегала", "RWA": "Из Руанды", "ZMB": "Из Замбии",
	"ZWE": "Из Зимбабве", "MOZ": "Из Мозамбика", "COD": "Из ДР Конго", "COG": "Из Республики Конго",
	"GAB": "Из Габона", "BWA": "Из Ботсваны", "NAM": "Из Намибии", "MUS": "С Маврикия",
	"MDG": "С Мадагаскара", "MWI": "Из Малави", "MLI": "Из Мали", "BFA": "Из Буркина-Фасо",
	"NER": "Из Нигера", "TCD": "Из Чада", "BEN": "Из Бенина", "TGO": "Из Того",
	"GIN": "Из Гвинеи", "SLE": "Из Сьерра-Леоне", "LBR": "Из Либерии", "GMB": "Из Гамбии",
	"CPV": "Из Кабо-Верде", "BDI": "Из Бурунди", "SOM": "Из Сомали", "SSD": "Из Южного Судана",
	"DJI": "Из Джибути", "SWZ": "Из Эсватини", "LSO": "Из Лесото", "SYC": "С Сейшел",
}

// ResolveNationalityForGender resolves EN and RU demonyms honoring masculine, feminine, and non-binary identities.
func ResolveNationalityForGender(iso3, genderIdentity string) (string, string) {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	switch strings.ToLower(strings.TrimSpace(genderIdentity)) {
	case "woman", "fem", "female":
		return ResolveNationalityForSex(code, true)
	case "non_binary", "nb", "plural":
		nat := resolveNationality(code)
		if ov, ok := neutralOriginRU[code]; ok {
			return nat.en, ov
		}
		if strings.HasPrefix(nat.ru, "Житель ") {
			return nat.en, "Из " + strings.TrimPrefix(nat.ru, "Житель ")
		}
		if nat.ru == "" || strings.HasPrefix(nat.ru, "Гражданин") {
			return nat.en, "Житель"
		}
		return nat.en, "Человек (" + nat.ru + ")"
	default:
		return ResolveNationalityForSex(code, false)
	}
}

// PatronymicFromFather derives the authentic Russian patronymic from an East Slavic father's nominative given name.
func PatronymicFromFather(fatherFirstRU string, female bool) string {
	name := strings.TrimSpace(fatherFirstRU)
	if name == "" {
		return ""
	}
	low := strings.ToLower(name)
	type patPair struct{ m, f string }
	irregular := map[string]patPair{
		"илья": {"Ильич", "Ильинична"}, "никита": {"Никитич", "Никитична"},
		"фома": {"Фомич", "Фоминична"}, "лука": {"Лукич", "Лукинична"},
		"кузьма": {"Кузьмич", "Кузьминична"}, "яков": {"Яковлевич", "Яковлевна"},
		"павел": {"Павлович", "Павловна"}, "пётр": {"Петрович", "Петровна"},
		"петр": {"Петрович", "Петровна"}, "лев": {"Львович", "Львовна"},
		"данила": {"Данилович", "Даниловна"}, "михаил": {"Михайлович", "Михайловна"},
	}
	if p, ok := irregular[low]; ok {
		if female {
			return p.f
		}
		return p.m
	}
	rs := []rune(low)
	if len(rs) < 2 {
		return ""
	}
	// Reject non-Cyrillic father names cleanly.
	for _, r := range rs {
		if r < 'а' || r > 'я' {
			if r != 'ё' {
				return ""
			}
		}
	}
	last := rs[len(rs)-1]
	title := func(s string) string {
		r := []rune(s)
		if len(r) == 0 {
			return s
		}
		// Uppercase first Cyrillic rune matching А..Я / Ё.
		if r[0] >= 'а' && r[0] <= 'я' {
			r[0] -= 'а' - 'А'
		} else if r[0] == 'ё' {
			r[0] = 'Ё'
		}
		return string(r)
	}
	var mForm, fForm string
	switch {
	case strings.HasSuffix(low, "ий"):
		stem := string(rs[:len(rs)-2])
		if low == "георгий" || low == "дмитрий" || low == "аркадий" || low == "геннадий" {
			mForm, fForm = stem+"иевич", stem+"иевна"
		} else {
			mForm, fForm = stem+"ьевич", stem+"ьевна"
		}
	case last == 'й' || last == 'ь':
		stem := string(rs[:len(rs)-1])
		mForm, fForm = stem+"евич", stem+"евна"
	case last == 'а' || last == 'я':
		stem := string(rs[:len(rs)-1])
		sLast := rs[len(rs)-2]
		if sLast == 'ж' || sLast == 'ч' || sLast == 'ш' || sLast == 'щ' || sLast == 'ц' {
			mForm, fForm = stem+"евич", stem+"евна"
		} else {
			mForm, fForm = stem+"ович", stem+"овна"
		}
	case last == 'ж' || last == 'ч' || last == 'ш' || last == 'щ':
		mForm, fForm = low+"евич", low+"евна"
	default:
		mForm, fForm = low+"ович", low+"овна"
	}
	if female {
		return title(fForm)
	}
	return title(mForm)
}

func inferSlavicDeclensionClass(lastEN, lastRU, culture string) string {
	lowerEN := strings.ToLower(lastEN)
	for _, suf := range []string{"ский", "цкий", "ская", "цкая"} {
		if strings.HasSuffix(lastRU, suf) {
			return "slavic_adjectival"
		}
	}
	for _, suf := range []string{"sky", "ski", "cki", "skaya", "ska", "cka"} {
		if strings.HasSuffix(lowerEN, suf) {
			return "slavic_adjectival"
		}
	}
	if isSlavicDeclensionCulture(culture) {
		for _, suf := range []string{"ов", "ев", "ёв", "ин", "ын", "ова", "ева", "ёва", "ина", "ына"} {
			if strings.HasSuffix(lastRU, suf) {
				return "slavic_possessive"
			}
		}
		for _, suf := range []string{"ov", "ev", "in", "yn", "ova", "eva", "ina", "yna"} {
			if strings.HasSuffix(lowerEN, suf) {
				return "slavic_possessive"
			}
		}
	}
	return ""
}

func isSlavicDeclensionCulture(culture string) bool {
	switch culture {
	case "east_slavic", "west_slavic", "balkan_slavic", "volga_tatar", "north_caucasus", "central_asian_turkic":
		return true
	default:
		return false
	}
}

// InflectSurnameEN applies bi-directional EN Slavic surname inflection:
// adds feminine suffixes when female=true and strips them back to masculine stems when female=false.
func InflectSurnameEN(surname, declClass string, female bool) string {
	s := strings.TrimSpace(surname)
	if s == "" {
		return s
	}
	lower := strings.ToLower(s)
	if !female {
		switch declClass {
		case "slavic_possessive":
			for _, suf := range []string{"ova", "eva", "ina", "yna"} {
				if strings.HasSuffix(lower, suf) && len(s) > len(suf) {
					return s[:len(s)-1]
				}
			}
		case "slavic_adjectival":
			switch {
			case strings.HasSuffix(lower, "skaya") && len(s) > 5:
				return s[:len(s)-5] + "sky"
			case strings.HasSuffix(lower, "cka") && len(s) > 3:
				return s[:len(s)-1] + "i"
			case strings.HasSuffix(lower, "ska") && len(s) > 3:
				return s[:len(s)-1] + "i"
			case strings.HasSuffix(lower, "na") && len(s) > 3:
				return s[:len(s)-1] + "y"
			}
		}
		return s
	}
	switch declClass {
	case "slavic_possessive":
		for _, suf := range []string{"ov", "ev", "in", "yn"} {
			if strings.HasSuffix(lower, suf) {
				return s + "a"
			}
		}
	case "slavic_adjectival":
		switch {
		case strings.HasSuffix(lower, "sky"):
			return s[:len(s)-3] + "skaya"
		case strings.HasSuffix(lower, "cki"):
			return s[:len(s)-1] + "a"
		case strings.HasSuffix(lower, "ski"):
			return s[:len(s)-1] + "a"
		case strings.HasSuffix(lower, "ny"):
			return s[:len(s)-1] + "a"
		}
	}
	return s
}

// InflectSurnameRU applies bi-directional Russian surname inflection according to Rosenthal/Gramota.ru DeclensionClass:
// adds feminine suffixes when female=true and de-inflects feminine suffixes back to masculine when female=false.
func InflectSurnameRU(surname, declClass string, female bool) string {
	s := strings.TrimSpace(surname)
	if s == "" {
		return s
	}
	if !female {
		switch declClass {
		case "slavic_possessive":
			for _, suf := range []string{"ова", "ева", "ёва", "ина", "ына"} {
				if strings.HasSuffix(s, suf) && len(s) > len(suf) {
					return strings.TrimSuffix(s, "а")
				}
			}
		case "slavic_adjectival":
			switch {
			case strings.HasSuffix(s, "ская"):
				return strings.TrimSuffix(s, "ая") + "ий"
			case strings.HasSuffix(s, "цкая"):
				return strings.TrimSuffix(s, "ая") + "ий"
			case strings.HasSuffix(s, "ая") && len(s) > len("ая"):
				return strings.TrimSuffix(s, "ая") + "ой"
			case strings.HasSuffix(s, "на") && len(s) > len("на"):
				return strings.TrimSuffix(s, "а") + "ы"
			}
		}
		return s
	}
	switch declClass {
	case "slavic_possessive":
		for _, suf := range []string{"ов", "ев", "ёв", "ин", "ын"} {
			if strings.HasSuffix(s, suf) {
				return s + "а"
			}
		}
	case "slavic_adjectival":
		switch {
		case strings.HasSuffix(s, "ский"):
			return strings.TrimSuffix(s, "ий") + "ая"
		case strings.HasSuffix(s, "цкий"):
			return strings.TrimSuffix(s, "ий") + "ая"
		case strings.HasSuffix(s, "ой"):
			return strings.TrimSuffix(s, "ой") + "ая"
		case strings.HasSuffix(s, "ны"):
			return strings.TrimSuffix(s, "ы") + "а"
		}
	}
	return s
}

// GenerateIdentityForPool creates a sex-matched identity drawn explicitly from poolID and iso3 citizenship.
func GenerateIdentityForPool(rng *kernel.RNG, iso3, poolID, sex, declClass string) GeneratedIdentity {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	culture := strings.TrimSpace(poolID)
	pool, ok := culturePools[culture]
	if !ok {
		culture, ok = isoCultureMap[code]
		if !ok {
			culture = "anglo"
		}
		pool = culturePools[culture]
	}
	normSex := strings.ToLower(strings.TrimSpace(sex))
	isFemale := normSex == "female" || normSex == "woman"
	var f biName
	switch {
	case (normSex == "male" || normSex == "man") && len(pool.first) >= 2:
		half := len(pool.first) / 2
		f = pool.first[rng.IntN(half)*2]
	case isFemale && len(pool.first) >= 2:
		half := len(pool.first) / 2
		f = pool.first[rng.IntN(half)*2+1]
	default:
		f = pool.first[rng.IntN(len(pool.first))]
	}
	l := pool.last[rng.IntN(len(pool.last))]
	lastEN := InflectSurnameEN(l.en, declClass, isFemale)
	lastRU := InflectSurnameRU(l.ru, declClass, isFemale)
	natEN, natRU := ResolveNationalityForSex(code, isFemale)
	return GeneratedIdentity{
		FirstNameEN:   f.en,
		LastNameEN:    lastEN,
		FullNameEN:    f.en + " " + lastEN,
		FirstNameRU:   f.ru,
		LastNameRU:    lastRU,
		FullNameRU:    f.ru + " " + lastRU,
		NationalityEN: natEN,
		NationalityRU: natRU,
		Culture:       culture,
	}
}

// GenerateRelativeIdentityForPool creates a sex-matched relative using poolID given name and inflected/supplied family surname.
func GenerateRelativeIdentityForPool(rng *kernel.RNG, iso3, poolID, surnameEN, surnameRU, declClass string, female *bool) GeneratedIdentity {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	culture := strings.TrimSpace(poolID)
	pool, ok := culturePools[culture]
	if !ok {
		culture, ok = isoCultureMap[code]
		if !ok {
			culture = "anglo"
		}
		pool = culturePools[culture]
	}
	isFemale := false
	var f biName
	if female != nil && len(pool.first) >= 2 {
		isFemale = *female
		half := len(pool.first) / 2
		idx := rng.IntN(half) * 2
		if isFemale {
			idx++
		}
		f = pool.first[idx]
	} else {
		f = pool.first[rng.IntN(len(pool.first))]
	}
	lastEN := strings.TrimSpace(surnameEN)
	lastRU := strings.TrimSpace(surnameRU)
	if lastEN == "" || lastRU == "" {
		l := pool.last[rng.IntN(len(pool.last))]
		if lastEN == "" {
			lastEN = l.en
		}
		if lastRU == "" {
			lastRU = l.ru
		}
	}
	if female != nil {
		lastEN = InflectSurnameEN(lastEN, declClass, *female)
		lastRU = InflectSurnameRU(lastRU, declClass, *female)
	}
	natEN, natRU := ResolveNationalityForSex(code, isFemale)
	return GeneratedIdentity{
		FirstNameEN:   f.en,
		LastNameEN:    lastEN,
		FullNameEN:    f.en + " " + lastEN,
		FirstNameRU:   f.ru,
		LastNameRU:    lastRU,
		FullNameRU:    f.ru + " " + lastRU,
		NationalityEN: natEN,
		NationalityRU: natRU,
		Culture:       culture,
	}
}
