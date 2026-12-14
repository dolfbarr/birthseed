package statsdb

import (
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

func init() {
	for k, v := range expandedCulturePoolsV131 {
		culturePools[k] = v
	}
}

// 32 expanded sub-national & authentic naming pools (23 base + 32 expanded = 55 total pools, >= 8M + >= 8F + >= 8 last each).
var expandedCulturePoolsV131 = map[string]culturePool{
	"nigerian_hausa": {
		first: []biName{
			{"Ibrahim", "Ибрагим"},
			{"Amina", "Амина"},
			{"Musa", "Муса"},
			{"Zainab", "Зайнаб"},
			{"Sadiq", "Садик"},
			{"Hafsat", "Хафсат"},
			{"Umar", "Умар"},
			{"Fatima", "Фатима"},
			{"Abubakar", "Абубакар"},
			{"Halima", "Халима"},
			{"Kabir", "Кабир"},
			{"Aisha", "Аиша"},
			{"Bashir", "Башир"},
			{"Mariam", "Марьям"},
			{"Yusuf", "Юсуф"},
			{"Khadija", "Хадиджа"},
		},
		last: []biName{
			{"Bello", "Белло"},
			{"Dantata", "Дантата"},
			{"Abubakar", "Абубакар"},
			{"Sanusi", "Сануси"},
			{"Danladi", "Данлади"},
			{"Mohammed", "Мохаммед"},
			{"Suleiman", "Сулейман"},
			{"Usman", "Усман"},
		},
	},
	"nigerian_yoruba": {
		first: []biName{
			{"Tunde", "Тунде"},
			{"Folake", "Фолаке"},
			{"Adebayo", "Адебайо"},
			{"Yewande", "Йеванде"},
			{"Segun", "Сегун"},
			{"Bolanle", "Боланле"},
			{"Kayode", "Кайоде"},
			{"Titilayo", "Титилайо"},
			{"Oluwaseun", "Олувасеун"},
			{"Funke", "Функе"},
			{"Babatunde", "Бабатунде"},
			{"Omolara", "Омолара"},
			{"Damilola", "Дамилола"},
			{"Kemi", "Кеми"},
			{"Ayodele", "Айоделе"},
			{"Simisola", "Симисола"},
		},
		last: []biName{
			{"Adeyemi", "Адейеми"},
			{"Ogunleye", "Огунлейе"},
			{"Balogun", "Балогун"},
			{"Fashola", "Фашола"},
			{"Adebisi", "Адебиси"},
			{"Soyinka", "Шойинка"},
			{"Akinola", "Акинола"},
			{"Oladipo", "Оладипо"},
		},
	},
	"nigerian_igbo": {
		first: []biName{
			{"Chinedu", "Чинеду"},
			{"Ngozi", "Нгози"},
			{"Emeka", "Эмека"},
			{"Adaeze", "Адаэзе"},
			{"Chukwuemeka", "Чуквуэмека"},
			{"Chiamaka", "Чиамака"},
			{"Ikechukwu", "Икечукву"},
			{"Uchenna", "Ученна"},
			{"Obinna", "Обинна"},
			{"Nneka", "Ннека"},
			{"Kelechi", "Келечи"},
			{"Chidinma", "Чидинма"},
			{"Nnamdi", "Ннамди"},
			{"Ifeoma", "Ифеома"},
			{"Chidi", "Чиди"},
			{"Amara", "Амара"},
		},
		last: []biName{
			{"Okafor", "Окафор"},
			{"Nwosu", "Нвосу"},
			{"Okonkwo", "Оконкво"},
			{"Eze", "Эзе"},
			{"Udeh", "Уде"},
			{"Obi", "Оби"},
			{"Okeke", "Океке"},
			{"Chukwu", "Чукву"},
		},
	},
	"african_american": {
		first: []biName{
			{"Marcus", "Маркус"},
			{"Aaliyah", "Алия"},
			{"Malik", "Малик"},
			{"Brianna", "Брианна"},
			{"Darius", "Дариус"},
			{"Imani", "Имани"},
			{"Terrence", "Терренс"},
			{"Nia", "Ниа"},
			{"Jamal", "Джамал"},
			{"Maya", "Майя"},
			{"Andre", "Андре"},
			{"Zoe", "Зои"},
			{"Isaiah", "Исайя"},
			{"Simone", "Симона"},
			{"Xavier", "Ксавьер"},
			{"Gabrielle", "Габриэль"},
		},
		last: []biName{
			{"Washington", "Вашингтон"},
			{"Jefferson", "Джефферсон"},
			{"Robinson", "Робинсон"},
			{"Jackson", "Джексон"},
			{"Freeman", "Фримен"},
			{"Brooks", "Брукс"},
			{"Coleman", "Коулман"},
			{"Jenkins", "Дженкинс"},
		},
	},
	"kurdish": {
		first: []biName{
			{"Baran", "Баран"},
			{"Rojin", "Рожин"},
			{"Serdar", "Сердар"},
			{"Dilan", "Дилан"},
			{"Azad", "Азад"},
			{"Zozan", "Зозан"},
			{"Hakan", "Хакан"},
			{"Berfin", "Берфин"},
			{"Renas", "Ренас"},
			{"Helin", "Хелин"},
			{"Cihan", "Джихан"},
			{"Narin", "Нарин"},
			{"Sivan", "Сиван"},
			{"Arjin", "Аржин"},
			{"Kawa", "Кава"},
			{"Jiyan", "Джиян"},
		},
		last: []biName{
			{"Demir", "Демир"},
			{"Kaya", "Кая"},
			{"Yildiz", "Йылдыз"},
			{"Barzani", "Барзани"},
			{"Talabani", "Талабани"},
			{"Arslan", "Арслан"},
			{"Karahan", "Карахан"},
			{"Celik", "Челик"},
		},
	},
	"volga_tatar": {
		first: []biName{
			{"Timur", "Тимур"},
			{"Alsu", "Алсу"},
			{"Damir", "Дамир"},
			{"Gulnaz", "Гульназ"},
			{"Marat", "Марат"},
			{"Aigul", "Айгуль"},
			{"Rinat", "Ринат"},
			{"Leysan", "Ляйсан"},
			{"Bulat", "Булат"},
			{"Dinara", "Динара"},
			{"Ildar", "Ильдар"},
			{"Chulpan", "Чулпан"},
			{"Rustam", "Рустам"},
			{"Zulfiya", "Зульфия"},
			{"Aidar", "Айдар"},
			{"Kamila", "Камила"},
		},
		last: []biName{
			{"Akhmetov", "Ахметов"},
			{"Safiullin", "Сафиуллин"},
			{"Galiullin", "Галиуллин"},
			{"Khabibullin", "Хабибуллин"},
			{"Nurgaliyev", "Нургалиев"},
			{"Shakirov", "Шакиров"},
			{"Karimov", "Каримов"},
			{"Zaynullin", "Зайнуллин"},
		},
	},
	"north_caucasus": {
		first: []biName{
			{"Magomed", "Магомед"},
			{"Madina", "Мадина"},
			{"Ruslan", "Руслан"},
			{"Patimat", "Патимат"},
			{"Adam", "Адам"},
			{"Amina", "Амина"},
			{"Aslan", "Аслан"},
			{"Zarema", "Зарема"},
			{"Islam", "Ислам"},
			{"Malika", "Малика"},
			{"Murad", "Мурад"},
			{"Aishat", "Айшат"},
			{"Shamil", "Шамиль"},
			{"Leila", "Лейла"},
			{"Khasan", "Хасан"},
			{"Indira", "Индира"},
		},
		last: []biName{
			{"Magomedov", "Магомедов"},
			{"Akhmatov", "Ахматов"},
			{"Dudaev", "Дудаев"},
			{"Gadzhiyev", "Гаджиев"},
			{"Kadyrov", "Кадыров"},
			{"Aliev", "Алиев"},
			{"Musaev", "Мусаев"},
			{"Ibragimov", "Ибрагимов"},
		},
	},
	"north_indian": {
		first: []biName{
			{"Aarav", "Арав"},
			{"Ananya", "Ананья"},
			{"Rohan", "Рохан"},
			{"Priya", "Прия"},
			{"Vikram", "Викрам"},
			{"Kavya", "Кавья"},
			{"Siddharth", "Сиддхарт"},
			{"Meera", "Мира"},
			{"Aditya", "Адитья"},
			{"Neha", "Неха"},
			{"Karan", "Каран"},
			{"Pooja", "Пуджа"},
			{"Rahul", "Рахул"},
			{"Shreya", "Шрея"},
			{"Nikhil", "Никхил"},
			{"Nandini", "Нандини"},
		},
		last: []biName{
			{"Sharma", "Шарма"},
			{"Verma", "Верма"},
			{"Gupta", "Гупта"},
			{"Patel", "Патель"},
			{"Mehta", "Мехта"},
			{"Malhotra", "Малхотра"},
			{"Chatterjee", "Чаттерджи"},
			{"Singh", "Сингх"},
		},
	},
	"south_indian": {
		first: []biName{
			{"Karthik", "Картик"},
			{"Divya", "Дивья"},
			{"Arjun", "Арджун"},
			{"Lakshmi", "Лакшми"},
			{"Pranav", "Пранав"},
			{"Aishwarya", "Айшвария"},
			{"Surya", "Сурья"},
			{"Deepika", "Дипика"},
			{"Harish", "Хариш"},
			{"Keerthana", "Киртана"},
			{"Naveen", "Навин"},
			{"Revathi", "Ревати"},
			{"Vignesh", "Вигнеш"},
			{"Swathi", "Свати"},
			{"Anand", "Ананд"},
			{"Padma", "Падма"},
		},
		last: []biName{
			{"Subramanian", "Субраманиан"},
			{"Nair", "Наир"},
			{"Reddy", "Редди"},
			{"Krishnan", "Кришнан"},
			{"Iyer", "Айер"},
			{"Menon", "Менон"},
			{"Rao", "Рао"},
			{"Venkatesh", "Венкатеш"},
		},
	},
	"andean_indigenous": {
		first: []biName{
			{"Inti", "Инти"},
			{"Nayra", "Найра"},
			{"Tupac", "Тупак"},
			{"Killa", "Килья"},
			{"Amaru", "Амару"},
			{"Sisa", "Сиса"},
			{"Yuri", "Юри"},
			{"Sumac", "Сумак"},
			{"Rumi", "Руми"},
			{"Kantuta", "Кантута"},
			{"Wayra", "Вайра"},
			{"Urpi", "Урпи"},
			{"Mallku", "Мальку"},
			{"Chaska", "Часка"},
			{"Illari", "Ильяри"},
			{"Nina", "Нина"},
		},
		last: []biName{
			{"Quispe", "Киспе"},
			{"Mamani", "Мамани"},
			{"Condori", "Кондори"},
			{"Huaman", "Уаман"},
			{"Choque", "Чоке"},
			{"Apaza", "Апаса"},
			{"Cahuana", "Кауана"},
			{"Ticona", "Тикона"},
		},
	},
	"mesoamerican_indigenous": {
		first: []biName{
			{"Balam", "Балам"},
			{"Ixchel", "Ишчель"},
			{"Cuauhtli", "Куаутли"},
			{"Xochitl", "Шочитль"},
			{"Tonatiuh", "Тонатиу"},
			{"Citlali", "Ситлали"},
			{"Yaotl", "Яотль"},
			{"Metztli", "Мецтли"},
			{"Ehecatl", "Ээкатль"},
			{"Nayat", "Наят"},
			{"Ikal", "Икаль"},
			{"Zazil", "Сасиль"},
			{"Kukul", "Кукуль"},
			{"Yatzil", "Ятсиль"},
			{"Cipactli", "Сипактли"},
			{"Eréndira", "Эрендира"},
		},
		last: []biName{
			{"Tzunun", "Цунун"},
			{"Batz", "Бац"},
			{"Cocom", "Коком"},
			{"Pech", "Печ"},
			{"Chan", "Чан"},
			{"Xol", "Шоль"},
			{"Canul", "Кануль"},
			{"May", "Май"},
		},
	},
	"hebrew_israeli": {
		first: []biName{
			{"Noam", "Ноам"},
			{"Tamar", "Тамар"},
			{"Ori", "Ори"},
			{"Maya", "Майя"},
			{"Eitan", "Эйтан"},
			{"Shira", "Шира"},
			{"Yair", "Яир"},
			{"Roni", "Рони"},
			{"Omer", "Омер"},
			{"Adi", "Ади"},
			{"Yonatan", "Йонатан"},
			{"Noga", "Нога"},
			{"Ido", "Идо"},
			{"Michal", "Михаль"},
			{"Lior", "Лиор"},
			{"Avigail", "Авигайль"},
		},
		last: []biName{
			{"Cohen", "Коэн"},
			{"Levi", "Леви"},
			{"Mizrahi", "Мизрахи"},
			{"Peretz", "Перец"},
			{"Biton", "Битон"},
			{"Friedman", "Фридман"},
			{"Katz", "Кац"},
			{"Azulay", "Азулай"},
		},
	},
	"central_asian_turkic": {
		first: []biName{
			{"Nurlan", "Нурлан"},
			{"Aigerim", "Айгерим"},
			{"Alisher", "Алишер"},
			{"Madina", "Мадина"},
			{"Baurzhan", "Бауыржан"},
			{"Dinara", "Динара"},
			{"Timur", "Тимур"},
			{"Zarina", "Зарина"},
			{"Sardor", "Сардор"},
			{"Gulsara", "Гульсара"},
			{"Azamat", "Азамат"},
			{"Kamola", "Камола"},
			{"Daniyar", "Данияр"},
			{"Malika", "Малика"},
			{"Erbol", "Ербол"},
			{"Assel", "Асель"},
		},
		last: []biName{
			{"Nazarbayev", "Назарбаев"},
			{"Kurbanov", "Курбанов"},
			{"Rakhimov", "Рахимов"},
			{"Suleymenov", "Сулейменов"},
			{"Alimov", "Алимов"},
			{"Tursunov", "Турсунов"},
			{"Bekmuratov", "Бекмуратов"},
			{"Ismailov", "Исмаилов"},
		},
	},
	"singaporean_chinese": {
		first: []biName{
			{"Wei Ming", "Вэй Мин"},
			{"Jia Hui", "Цзя Хуэй"},
			{"Jun Hao", "Цзюнь Хао"},
			{"Xin Yi", "Синь И"},
			{"Zhi Wei", "Чжи Вэй"},
			{"Rachel", "Рэйчел"},
			{"Bryan", "Брайан"},
			{"Cheryl", "Шерил"},
			{"Marcus", "Маркус"},
			{"Shu Ting", "Шу Тин"},
			{"Ethan", "Итан"},
			{"Yi Xuan", "И Сюань"},
			{"Darren", "Даррен"},
			{"Michelle", "Мишель"},
			{"Caleb", "Калеб"},
			{"Wen Qi", "Вэнь Ци"},
		},
		last: []biName{
			{"Tan", "Тань"},
			{"Lim", "Лим"},
			{"Lee", "Ли"},
			{"Ng", "Нг"},
			{"Ong", "Онг"},
			{"Wong", "Вонг"},
			{"Goh", "Го"},
			{"Chua", "Чуа"},
		},
	},
	"malay_indonesian": {
		first: []biName{
			{"Hafiz", "Хафиз"},
			{"Nurul", "Нурул"},
			{"Rizky", "Ризки"},
			{"Siti", "Сити"},
			{"Adi", "Ади"},
			{"Dewi", "Деви"},
			{"Farhan", "Фархан"},
			{"Aisyah", "Аиша"},
			{"Budi", "Буди"},
			{"Putri", "Путри"},
			{"Ilham", "Ильхам"},
			{"Nadia", "Надя"},
			{"Arif", "Ариф"},
			{"Ratna", "Ратна"},
			{"Zaki", "Заки"},
			{"Intan", "Интан"},
		},
		last: []biName{
			{"Pratama", "Пратама"},
			{"Santoso", "Сантосо"},
			{"Wijaya", "Виджая"},
			{"Rahman", "Рахман"},
			{"Ismail", "Исмаил"},
			{"Kusuma", "Кусума"},
			{"Abdullah", "Абдулла"},
			{"Saputra", "Сапутра"},
		},
	},
	"filipino": {
		first: []biName{
			{"Gabriel", "Габриэль"},
			{"Bea", "Беа"},
			{"Rafael", "Рафаэль"},
			{"Camille", "Камилла"},
			{"Mateo", "Матео"},
			{"Marisol", "Марисоль"},
			{"Paolo", "Паоло"},
			{"Clarisse", "Кларисса"},
			{"Miguel", "Мигель"},
			{"Patricia", "Патрисия"},
			{"Lorenzo", "Лоренцо"},
			{"Andrea", "Андреа"},
			{"Carlo", "Карло"},
			{"Bianca", "Бьянка"},
			{"Joshua", "Джошуа"},
			{"Denise", "Дениз"},
		},
		last: []biName{
			{"Santos", "Сантос"},
			{"Reyes", "Рейес"},
			{"Cruz", "Крус"},
			{"Bautista", "Баутиста"},
			{"Ocampo", "Окампо"},
			{"Garcia", "Гарсия"},
			{"Mendoza", "Мендоса"},
			{"Aquino", "Акино"},
		},
	},
	"vietnamese": {
		first: []biName{
			{"Minh", "Минь"},
			{"Linh", "Линь"},
			{"Hoang", "Хоанг"},
			{"Thao", "Тхао"},
			{"Tuan", "Туан"},
			{"Ngoc", "Нгок"},
			{"Anh", "Ань"},
			{"Huong", "Хыонг"},
			{"Duc", "Дык"},
			{"Phuong", "Фыонг"},
			{"Huy", "Хюи"},
			{"Trang", "Чанг"},
			{"Khanh", "Кхань"},
			{"Mai", "Май"},
			{"Bao", "Бао"},
			{"Chi", "Ти"},
		},
		last: []biName{
			{"Nguyen", "Нгуен"},
			{"Tran", "Чан"},
			{"Le", "Ле"},
			{"Pham", "Фам"},
			{"Huynh", "Хюинь"},
			{"Hoang", "Хоанг"},
			{"Phan", "Фан"},
			{"Vo", "Во"},
		},
	},
	"thai_khmer_lao": {
		first: []biName{
			{"Somchai", "Сомчай"},
			{"Kanchana", "Канчана"},
			{"Kittisak", "Киттисак"},
			{"Pimchanok", "Пимчанок"},
			{"Arthit", "Артит"},
			{"Suda", "Суда"},
			{"Vannak", "Ваннак"},
			{"Sokha", "Сокха"},
			{"Chai", "Чай"},
			{"Mali", "Мали"},
			{"Khamla", "Кхамла"},
			{"Kanya", "Канья"},
			{"Thanakorn", "Тханакорн"},
			{"Siriporn", "Сирипорн"},
			{"Bounmy", "Бунми"},
			{"Nok", "Нок"},
		},
		last: []biName{
			{"Srisai", "Шрисай"},
			{"Chaiyaporn", "Чайяпорн"},
			{"Charoen", "Чароен"},
			{"Sok", "Сок"},
			{"Chanthavy", "Чантхави"},
			{"Rattanak", "Раттанак"},
			{"Saetang", "Сэтанг"},
			{"Phommasan", "Пхоммасан"},
		},
	},
	"west_slavic": {
		first: []biName{
			{"Jakub", "Якуб"},
			{"Zofia", "Зофия"},
			{"Piotr", "Пётр"},
			{"Anna", "Анна"},
			{"Tomas", "Томаш"},
			{"Eva", "Ева"},
			{"Kacper", "Кацпер"},
			{"Maja", "Майя"},
			{"Lukas", "Лукаш"},
			{"Tereza", "Тереза"},
			{"Mateusz", "Матеуш"},
			{"Julia", "Юлия"},
			{"Martin", "Мартин"},
			{"Katarina", "Катарина"},
			{"Jan", "Ян"},
			{"Hana", "Гана"},
		},
		last: []biName{
			{"Nowak", "Новак"},
			{"Kowalski", "Ковальский"},
			{"Wisniewski", "Вишневский"},
			{"Dvorak", "Дворжак"},
			{"Novotny", "Новотны"},
			{"Svoboda", "Свобода"},
			{"Kral", "Краль"},
			{"Horak", "Горак"},
		},
	},
	"dutch_flemish": {
		first: []biName{
			{"Daan", "Дан"},
			{"Emma", "Эмма"},
			{"Sem", "Сем"},
			{"Sophie", "Софи"},
			{"Bram", "Брам"},
			{"Julia", "Юлия"},
			{"Lucas", "Лукас"},
			{"Lotte", "Лотте"},
			{"Pieter", "Питер"},
			{"Fleur", "Флёр"},
			{"Thijs", "Тейс"},
			{"Eva", "Ева"},
			{"Stijn", "Стейн"},
			{"Noor", "Нор"},
			{"Joost", "Йост"},
			{"Anouk", "Анук"},
		},
		last: []biName{
			{"De Vries", "Де Врис"},
			{"Van Dijk", "Ван Дейк"},
			{"Bakker", "Баккер"},
			{"Janssen", "Янссен"},
			{"Van der Berg", "Ван дер Берг"},
			{"Visser", "Виссер"},
			{"Smit", "Смит"},
			{"De Groot", "Де Грот"},
		},
	},
	"romanian": {
		first: []biName{
			{"Andrei", "Андрей"},
			{"Elena", "Елена"},
			{"Alexandru", "Александру"},
			{"Maria", "Мария"},
			{"Stefan", "Штефан"},
			{"Ioana", "Иоана"},
			{"Mihai", "Михай"},
			{"Cristina", "Кристина"},
			{"Ionut", "Ионуц"},
			{"Ana", "Ана"},
			{"Vlad", "Влад"},
			{"Raluca", "Ралука"},
			{"Bogdan", "Богдан"},
			{"Simona", "Симона"},
			{"Radu", "Раду"},
			{"Diana", "Диана"},
		},
		last: []biName{
			{"Popescu", "Попеску"},
			{"Ionescu", "Ионеску"},
			{"Popa", "Попа"},
			{"Stan", "Стан"},
			{"Dumitrescu", "Думитреску"},
			{"Gheorghe", "Георге"},
			{"Radu", "Раду"},
			{"Stoica", "Стойка"},
		},
	},
	"albanian": {
		first: []biName{
			{"Arben", "Арбен"},
			{"Elira", "Элира"},
			{"Besnik", "Бесник"},
			{"Teuta", "Теута"},
			{"Dritan", "Дритан"},
			{"Blerta", "Блерта"},
			{"Ilir", "Илир"},
			{"Gentiana", "Гентиана"},
			{"Luan", "Луан"},
			{"Eriona", "Эриона"},
			{"Erion", "Эрион"},
			{"Valbona", "Вальбона"},
			{"Kreshnik", "Крешник"},
			{"Mirela", "Мирела"},
			{"Altin", "Алтин"},
			{"Arta", "Арта"},
		},
		last: []biName{
			{"Hoxha", "Ходжа"},
			{"Shehu", "Шеху"},
			{"Krasniqi", "Красники"},
			{"Berisha", "Бериша"},
			{"Dervishi", "Дервиши"},
			{"Basha", "Баша"},
			{"Gashi", "Гаши"},
			{"Leka", "Лека"},
		},
	},
	"caribbean": {
		first: []biName{
			{"Devon", "Девон"},
			{"Keisha", "Кейша"},
			{"Andre", "Андре"},
			{"Tasha", "Таша"},
			{"Kemar", "Кемар"},
			{"Shanice", "Шанис"},
			{"Jean", "Жан"},
			{"Nadine", "Надин"},
			{"Ricardo", "Рикардо"},
			{"Chantel", "Шантель"},
			{"Marlon", "Марлон"},
			{"Monique", "Моник"},
			{"Darnell", "Дарнелл"},
			{"Simone", "Симона"},
			{"Kieran", "Киран"},
			{"Latoya", "Латойя"},
		},
		last: []biName{
			{"Campbell", "Кэмпбелл"},
			{"Pierre", "Пьер"},
			{"Baptiste", "Батист"},
			{"Edwards", "Эдвардс"},
			{"Williams", "Уильямс"},
			{"Charles", "Чарльз"},
			{"Brown", "Браун"},
			{"Louis", "Луи"},
		},
	},
	"west_african_francophone": {
		first: []biName{
			{"Mamadou", "Мамаду"},
			{"Fatoumata", "Фатумата"},
			{"Ousmane", "Усман"},
			{"Aminata", "Амината"},
			{"Ibrahima", "Ибрагима"},
			{"Mariama", "Мариама"},
			{"Cheikh", "Шейх"},
			{"Aissatou", "Аиссату"},
			{"Moussa", "Мусса"},
			{"Kadiatou", "Кадиату"},
			{"Sekou", "Секу"},
			{"Bintou", "Бинту"},
			{"Kouame", "Куаме"},
			{"Awa", "Ава"},
			{"Modibo", "Модибо"},
			{"Ramatoulaye", "Раматулай"},
		},
		last: []biName{
			{"Diallo", "Диалло"},
			{"Ndiaye", "Ндиай"},
			{"Traore", "Траоре"},
			{"Diop", "Диоп"},
			{"Konate", "Конате"},
			{"Keita", "Кейта"},
			{"Coulibaly", "Кулибали"},
			{"Sow", "Соу"},
		},
	},
	"horn_of_africa": {
		first: []biName{
			{"Dawit", "Давит"},
			{"Selam", "Селам"},
			{"Yohannes", "Йоханнес"},
			{"Tigist", "Тигист"},
			{"Abebe", "Абебе"},
			{"Mekdes", "Мекдес"},
			{"Bekele", "Бекеле"},
			{"Hanna", "Ханна"},
			{"Farah", "Фарах"},
			{"Halima", "Халима"},
			{"Hassan", "Хассан"},
			{"Ayan", "Аян"},
			{"Birhanu", "Бирхану"},
			{"Rahel", "Рахель"},
			{"Tadesse", "Тадессе"},
			{"Faven", "Фавен"},
		},
		last: []biName{
			{"Tesfaye", "Тесфайе"},
			{"Haile", "Хайле"},
			{"Girma", "Гирма"},
			{"Tadesse", "Тадессе"},
			{"Abdi", "Абди"},
			{"Warsame", "Варсаме"},
			{"Kebede", "Кебеде"},
			{"Desta", "Деста"},
		},
	},
	"southern_african": {
		first: []biName{
			{"Thabo", "Табо"},
			{"Nomsa", "Номса"},
			{"Sipho", "Сипхо"},
			{"Lindiwe", "Линдиве"},
			{"Bongani", "Бонгани"},
			{"Zanele", "Занеле"},
			{"Kagiso", "Кагисо"},
			{"Palesa", "Палеса"},
			{"Mandla", "Мандла"},
			{"Thandiwe", "Тандиве"},
			{"Tendai", "Тендаи"},
			{"Rudo", "Рудо"},
			{"Tshepo", "Тшепо"},
			{"Mpho", "Мпхо"},
			{"Kudzanai", "Кудзанаи"},
			{"Naledi", "Наледи"},
		},
		last: []biName{
			{"Dlamini", "Дламини"},
			{"Ndlovu", "Ндлову"},
			{"Nkosi", "Нкоси"},
			{"Moyo", "Мойо"},
			{"Khumalo", "Кумало"},
			{"Mokoena", "Мокоена"},
			{"Sithole", "Ситоле"},
			{"Banda", "Банда"},
		},
	},
	"mongolian": {
		first: []biName{
			{"Batbayar", "Батбаяр"},
			{"Altantsetseg", "Алтанцэцэг"},
			{"Enkhbat", "Энхбат"},
			{"Oyungerel", "Оюунгэрэл"},
			{"Ganzorig", "Ганзориг"},
			{"Bolormaa", "Болормаа"},
			{"Temuulen", "Тэмуулэн"},
			{"Saruul", "Саруул"},
			{"Tuvshin", "Тувшин"},
			{"Anujin", "Анужин"},
			{"Batzorig", "Батзориг"},
			{"Narantuya", "Нарантуяа"},
			{"Erdenebat", "Эрдэнэбат"},
			{"Khulan", "Хулан"},
			{"Chinguun", "Чингуун"},
			{"Tsetseg", "Цэцэг"},
		},
		last: []biName{
			{"Dorj", "Дорж"},
			{"Baatar", "Баатар"},
			{"Gansukh", "Гансух"},
			{"Purev", "Пурэв"},
			{"Erdene", "Эрдэнэ"},
			{"Batzorig", "Батзориг"},
			{"Dash", "Даш"},
			{"Sukhbaatar", "Сухбаатар"},
		},
	},
	"chinese": {
		first: []biName{
			{"Wei", "Вэй"},
			{"Fang", "Фан"},
			{"Jun", "Цзюнь"},
			{"Min", "Минь"},
			{"Hao", "Хао"},
			{"Jing", "Цзин"},
			{"Lei", "Лэй"},
			{"Ting", "Тин"},
			{"Ming", "Мин"},
			{"Xin", "Синь"},
			{"Bo", "Бо"},
			{"Yan", "Янь"},
			{"Yu", "Юй"},
			{"Lin", "Линь"},
			{"Chen", "Чэнь"},
			{"Mei", "Мэй"},
		},
		last: []biName{
			{"Wang", "Ван"},
			{"Li", "Ли"},
			{"Zhang", "Чжан"},
			{"Liu", "Лю"},
			{"Chen", "Чэнь"},
			{"Yang", "Ян"},
			{"Zhao", "Чжао"},
			{"Zhou", "Чжоу"},
		},
	},
	"korean": {
		first: []biName{
			{"Min-jun", "Минджун"},
			{"Seo-yeon", "Соён"},
			{"Ji-hoon", "Джихун"},
			{"Ji-woo", "Джиу"},
			{"Hyun-woo", "Хёну"},
			{"Ha-eun", "Хаын"},
			{"Do-hyun", "Дохён"},
			{"Soo-jin", "Суджин"},
			{"Seung-ho", "Сынхо"},
			{"Yuna", "Юна"},
			{"Tae-hyun", "Тэхён"},
			{"Min-ji", "Минджи"},
			{"Jun-seo", "Джунсо"},
			{"Ye-jin", "Йеджин"},
			{"Dong-hyuk", "Донхёк"},
			{"Hye-jin", "Хеджин"},
		},
		last: []biName{
			{"Kim", "Ким"},
			{"Lee", "Ли"},
			{"Park", "Пак"},
			{"Choi", "Чхве"},
			{"Jung", "Чон"},
			{"Kang", "Кан"},
			{"Cho", "Чо"},
			{"Yoon", "Юн"},
		},
	},
	"baltic": {
		first: []biName{
			{"Lukas", "Лукас"},
			{"Austeja", "Аустея"},
			{"Janis", "Янис"},
			{"Ieva", "Иева"},
			{"Kaspar", "Каспар"},
			{"Kadri", "Кадри"},
			{"Matas", "Матас"},
			{"Emilija", "Эмилия"},
			{"Kristaps", "Кристапс"},
			{"Anna", "Анна"},
			{"Marek", "Марек"},
			{"Laura", "Лаура"},
			{"Tomas", "Томас"},
			{"Gabija", "Габия"},
			{"Rihards", "Рихардс"},
			{"Katrina", "Катрина"},
		},
		last: []biName{
			{"Kazlauskas", "Казлаускас"},
			{"Jankauskas", "Янкаускас"},
			{"Berzins", "Берзиньш"},
			{"Kalnins", "Калниньш"},
			{"Tamm", "Тамм"},
			{"Kask", "Каск"},
			{"Ozolins", "Озолиньш"},
			{"Petrauskas", "Петраускас"},
		},
	},
	"hungarian": {
		first: []biName{
			{"Bence", "Бенце"},
			{"Anna", "Анна"},
			{"Mate", "Мате"},
			{"Hanna", "Ханна"},
			{"Levente", "Левенте"},
			{"Luca", "Луца"},
			{"Dominik", "Доминик"},
			{"Zsofia", "Жофия"},
			{"Marcell", "Марцелль"},
			{"Boglarka", "Богларка"},
			{"Adam", "Адам"},
			{"Eszter", "Эстер"},
			{"Balazs", "Балаж"},
			{"Nora", "Нора"},
			{"Gergo", "Гергё"},
			{"Reka", "Река"},
		},
		last: []biName{
			{"Nagy", "Надь"},
			{"Kovacs", "Ковач"},
			{"Toth", "Тот"},
			{"Szabo", "Сабо"},
			{"Horvath", "Хорват"},
			{"Varga", "Варга"},
			{"Kiss", "Киш"},
			{"Molnar", "Мольнар"},
		},
	},
	"irish_celtic": {
		first: []biName{
			{"Conor", "Конор"},
			{"Aoife", "Ифа"},
			{"Liam", "Лиам"},
			{"Saoirse", "Сирша"},
			{"Sean", "Шон"},
			{"Ciara", "Кира"},
			{"Cian", "Киан"},
			{"Niamh", "Нив"},
			{"Oisin", "Ошин"},
			{"Roisin", "Рошин"},
			{"Fionn", "Финн"},
			{"Maeve", "Мейв"},
			{"Cormac", "Кормак"},
			{"Orla", "Орла"},
			{"Darragh", "Дарра"},
			{"Aisling", "Эшлинг"},
		},
		last: []biName{
			{"Murphy", "Мёрфи"},
			{"Kelly", "Келли"},
			{"O'Sullivan", "О'Салливан"},
			{"Walsh", "Уолш"},
			{"Byrne", "Бирн"},
			{"Ryan", "Райан"},
			{"O'Connor", "О'Коннор"},
			{"Doyle", "Дойл"},
		},
	},
}

// EthnicitySpec defines an ethno-cultural group mapped onto a NamingPoolID, HeritageLangID, and DeclensionClass.
type EthnicitySpec struct {
	ID              string `json:"id"`
	LabelEN         string `json:"label_en"`
	LabelRU         string `json:"label_ru"`
	NamingPoolID    string `json:"naming_pool_id"`
	HeritageLangID  string `json:"heritage_lang_id"`
	DeclensionClass string `json:"declension_class"`
}

// EthnicityWeight stores an integer basis-point share within a city/country table.
type EthnicityWeight struct {
	EthnicityID string
	WeightBPS   int
}

var ethnicityRegistry = map[string]EthnicitySpec{}

func regEth(id, en, ru, pool, lang, decl string) {
	ethnicityRegistry[id] = EthnicitySpec{
		ID: id, LabelEN: en, LabelRU: ru, NamingPoolID: pool, HeritageLangID: lang, DeclensionClass: decl,
	}
}

func init() {
	// USA / Americas / Anglosphere / Western Europe
	regEth("mixed_draw", "Multiracial / Mixed Heritage", "Смешанное происхождение", "anglo", "english", "consonant_foreign")
	regEth("anglo_euro_american", "Anglo / Euro-American", "Англо-/Евро-американец", "anglo", "english", "consonant_foreign")
	regEth("hispanic_latino", "Hispanic / Latino", "Латиноамериканец", "hispanic", "spanish", "vowel_a_declinable")
	regEth("african_american", "African American", "Афроамериканец", "african_american", "english", "consonant_foreign")
	regEth("east_asian_american", "East Asian American", "Восточноазиат", "chinese", "mandarin", "indeclinable_all")
	regEth("se_asian_american", "SE Asian American", "Юго-Восточноазиат", "filipino", "local_national:PHL", "consonant_foreign")
	regEth("south_asian_american", "South Asian American", "Южноазиат", "north_indian", "hindi_urdu", "vowel_a_declinable")
	regEth("native_pacific_american", "Indigenous / Pacific", "Коренное / Тихоок.", "pacific", "english", "consonant_foreign")
	regEth("anglo_euro_canadian", "Anglo-Canadian", "Англоканадец", "anglo", "english", "consonant_foreign")
	regEth("quebecois_french", "Québécois / French", "Франкоканадец", "french", "french", "indeclinable_all")
	regEth("south_asian_canadian", "South Asian Canadian", "Индоканадец", "north_indian", "hindi_urdu", "vowel_a_declinable")
	regEth("indigenous_canadian", "Indigenous Canadian", "Коренной канадец", "anglo", "english", "consonant_foreign")
	regEth("chinese_canadian", "Chinese Canadian", "Китайский канадец", "chinese", "mandarin", "indeclinable_all")
	regEth("black_canadian", "Black Canadian", "Афроканадец", "caribbean", "english", "consonant_foreign")
	regEth("filipino_canadian", "Filipino Canadian", "Филиппинский канадец", "filipino", "local_national:PHL", "consonant_foreign")
	regEth("arab_canadian", "Arab Canadian", "Арабоканадец", "mena", "arabic", "consonant_foreign")
	regEth("latam_canadian", "LatAm Canadian", "Латиноканадец", "hispanic", "spanish", "vowel_a_declinable")
	regEth("other_asian_global_can", "Other Asian Canadian", "Азиатско-канадский", "korean", "korean", "consonant_foreign")
	regEth("british_white", "White British", "Британец", "anglo", "english", "consonant_foreign")
	regEth("irish_other_european", "Irish / Euro-British", "Ирландец / Европеец", "anglo", "polish", "consonant_foreign")
	regEth("british_indian", "British Indian", "Британский индиец", "north_indian", "hindi_urdu", "vowel_a_declinable")
	regEth("british_pakistani", "British Pakistani", "Британский пакистанец", "south_asian_muslim", "hindi_urdu", "consonant_foreign")
	regEth("black_african_uk", "Black African (UK)", "Афро-британец", "nigerian_yoruba", "english", "consonant_foreign")
	regEth("british_bangladeshi", "British Bangladeshi", "Британский бенгалец", "south_asian_muslim", "local_national:BGD", "consonant_foreign")
	regEth("black_caribbean_uk", "Black Caribbean (UK)", "Карибский британец", "caribbean", "english", "consonant_foreign")
	regEth("chinese_arab_other_uk", "Chinese / Arab (UK)", "Китаец / Араб (UK)", "chinese", "mandarin", "indeclinable_all")
	regEth("anglo_celtic_australian", "Anglo-Australian", "Англо-австралиец", "anglo", "english", "consonant_foreign")
	regEth("continental_euro_aus", "Continental Euro-Aus", "Евро-австралиец", "italian", "italian", "indeclinable_all")
	regEth("chinese_australian", "Chinese Australian", "Китайский австралиец", "chinese", "mandarin", "indeclinable_all")
	regEth("indian_australian", "Indian Australian", "Индо-австралиец", "north_indian", "hindi_urdu", "vowel_a_declinable")
	regEth("indigenous_australian", "Indigenous Australian", "Коренной австралиец", "anglo", "english", "consonant_foreign")
	regEth("se_asian_australian", "SE Asian Australian", "ЮВА-австралиец", "vietnamese", "vietnamese", "consonant_foreign")
	regEth("maori_pasifika", "Māori / Pasifika", "Маори / Пасифика", "pacific", "english", "consonant_foreign")
	regEth("other_asia_global_aus", "Other Global-Aus", "Азиатско-австралийский", "korean", "english", "consonant_foreign")

	// Germany & Europe
	regEth("german", "German", "Немец", "germanic", "german", "consonant_foreign")
	regEth("eu_west_south_diaspora", "West/South EU Diaspora", "Европейская диаспора", "italian", "italian", "indeclinable_all")
	regEth("balkan_se_euro_diaspora", "Balkan Diaspora", "Балканская диаспора", "balkan_slavic", "local_national:SRB", "consonant_foreign")
	regEth("turkish", "Turkish", "Турок", "turkish", "turkish", "consonant_foreign")
	regEth("levantine_arab", "Levantine / Arab", "Араб (Левант)", "mena", "arabic", "consonant_foreign")
	regEth("polish", "Polish", "Поляк", "west_slavic", "polish", "slavic_adjectival")
	regEth("russian_aussiedler", "Russian-German", "Российский немец", "east_slavic", "russian", "slavic_possessive")
	regEth("ukrainian", "Ukrainian", "Украинец", "east_slavic", "local_national:UKR", "indeclinable_all")
	regEth("global_other_diaspora", "Global Diaspora", "Мировая диаспора", "south_asian", "english", "consonant_foreign")
	regEth("french_metropolitan", "French", "Француз", "french", "french", "indeclinable_all")
	regEth("euro_origin_france", "European-Origin (FR)", "Европеец (Франция)", "lusophone", "italian", "vowel_a_declinable")
	regEth("maghrebi_origin", "Maghrebi Origin", "Магрибинец", "mena", "arabic", "consonant_foreign")
	regEth("ssa_origin_france", "Sub-Saharan (FR)", "Африканск. корни (FR)", "west_african_francophone", "french", "indeclinable_all")
	regEth("turkish_mena_origin", "Turkish (FR)", "Турок (Франция)", "turkish", "turkish", "consonant_foreign")
	regEth("asian_overseas_other", "Asian / Overseas", "Азиатско-заморск.", "vietnamese", "french", "consonant_foreign")
	regEth("italian", "Italian", "Итальянец", "italian", "italian", "indeclinable_all")
	regEth("romanian", "Romanian", "Румын", "romanian", "local_national:ROU", "indeclinable_all")
	regEth("albanian", "Albanian", "Албанец", "albanian", "local_national:ALB", "vowel_a_declinable")
	regEth("global_diaspora_ita", "Global Diaspora (ITA)", "Диаспора (Италия)", "filipino", "spanish", "consonant_foreign")
	regEth("castilian_spanish", "Spanish", "Испанец", "hispanic", "spanish", "vowel_a_declinable")
	regEth("catalan_valencian", "Catalan / Valencian", "Каталонец", "hispanic", "spanish", "vowel_a_declinable")
	regEth("latam_origin_spain", "LatAm Origin (ESP)", "Латиноамериканец (ESP)", "hispanic", "spanish", "vowel_a_declinable")
	regEth("galician_basque", "Galician / Basque", "Галисиец / Баск", "hispanic", "spanish", "vowel_a_declinable")
	regEth("other_eu_global_esp", "Other EU / Global", "Европеец / Мировой", "anglo", "english", "consonant_foreign")
	regEth("silesian", "Silesian", "Силезец", "west_slavic", "polish", "slavic_adjectival")
	regEth("kashubian", "Kashubian", "Кашуб", "west_slavic", "polish", "slavic_adjectival")
	regEth("belarusian_other", "Belarusian", "Белорус", "east_slavic", "russian", "slavic_possessive")
	regEth("russian", "Russian", "Русский", "east_slavic", "russian", "slavic_possessive")
	regEth("belarusian", "Belarusian", "Белорус", "east_slavic", "russian", "slavic_possessive")
	regEth("crimean_tatar", "Crimean Tatar", "Крымский татарин", "volga_tatar", "turkish", "slavic_possessive")
	regEth("moldovan_romanian", "Moldovan / Romanian", "Молдаванин / Румын", "romanian", "local_national:ROU", "indeclinable_all")
	regEth("bulgarian_hungarian", "Bulgarian / Balkan", "Болгарин / Балканец", "balkan_slavic", "local_national:BGR", "consonant_foreign")
	regEth("polish_jewish_other", "Polish / Diaspora", "Поляк / Диаспора", "west_slavic", "local_national:UKR", "slavic_adjectival")
	regEth("volga_tatar", "Volga Tatar", "Татарин", "volga_tatar", "turkish", "slavic_possessive")
	regEth("chechen", "Chechen", "Чеченец", "north_caucasus", "local_national:RUS_NC", "slavic_possessive")
	regEth("bashkir", "Bashkir", "Башкир", "volga_tatar", "turkish", "slavic_possessive")
	regEth("chuvash", "Chuvash", "Чуваш", "volga_tatar", "russian", "slavic_possessive")
	regEth("avar_dagestani", "Dagestani", "Дагестанец", "north_caucasus", "local_national:RUS_NC", "slavic_possessive")
	regEth("armenian", "Armenian", "Армянин", "caucasus", "local_national:ARM", "consonant_foreign")
	regEth("other_peoples_russia", "Peoples of Russia", "Народы России", "central_asian_turkic", "russian", "slavic_possessive")
	regEth("flemish_belgian", "Flemish Belgian", "Фламандец", "dutch_flemish", "dutch", "consonant_foreign")
	regEth("walloon_belgian", "Walloon Belgian", "Валлонец", "french", "french", "indeclinable_all")
	regEth("eu_origin_belgium", "EU Origin (BEL)", "Европеец (BEL)", "italian", "italian", "indeclinable_all")
	regEth("congolese_ssa_origin", "Congolese / African", "Конголезец (BEL)", "central_african", "french", "consonant_foreign")
	regEth("other_non_eu_bel", "Other Diaspora (BEL)", "Диаспора (BEL)", "mena", "french", "consonant_foreign")
	regEth("swiss_german", "Swiss German", "Швейцарский немец", "germanic", "german", "consonant_foreign")
	regEth("eu_efta_resident_che", "EU / EFTA Resident", "Житель ЕС/ЕАСТ", "italian", "italian", "indeclinable_all")
	regEth("swiss_french", "Swiss French", "Франкошвейцарец", "french", "french", "indeclinable_all")
	regEth("swiss_italian", "Swiss Italian", "Италошвейцарец", "italian", "italian", "indeclinable_all")
	regEth("balkan_turkish_che", "Balkan / Turkish (CHE)", "Балканец / Турок (CHE)", "albanian", "turkish", "vowel_a_declinable")
	regEth("global_non_eu_che", "Global Resident (CHE)", "Мировой резидент", "anglo", "english", "consonant_foreign")
	regEth("romansh", "Romansh", "Ретороман", "germanic", "german", "consonant_foreign")

	// Asia / Turkey / Caucasus / MENA
	regEth("kurdish", "Kurdish", "Курд", "kurdish", "local_national:KUR", "consonant_foreign")
	regEth("caucasus_balkan_tur", "Caucasus / Balkan (TUR)", "Кавказ / Балканы", "caucasus", "turkish", "consonant_foreign")
	regEth("japanese", "Japanese", "Японец", "japanese", "japanese", "indeclinable_all")
	regEth("han_chinese", "Han Chinese", "Ханьский китаец", "chinese", "mandarin", "indeclinable_all")
	regEth("vietnamese_kinh", "Vietnamese (Kinh)", "Вьетнамец (Кинь)", "vietnamese", "vietnamese", "consonant_foreign")
	regEth("korean", "Korean", "Кореец", "korean", "korean", "consonant_foreign")
	regEth("filipino_tagalog", "Filipino (Tagalog)", "Филиппинец", "filipino", "local_national:PHL", "consonant_foreign")
	regEth("brazilian_nikkei", "Nikkei / Lusophone", "Бразильск. никкэй", "lusophone", "portuguese", "vowel_a_declinable")
	regEth("asian_global_other", "Asian / Global Resident", "Азиатский резидент", "south_asian", "english", "consonant_foreign")
	regEth("chinese_singaporean", "Chinese Singaporean", "Китаец (Сингапур)", "singaporean_chinese", "mandarin", "indeclinable_all")
	regEth("malay", "Malay", "Малаец", "malay_indonesian", "indonesian_malay", "consonant_foreign")
	regEth("tamil_south_indian", "Tamil / South Indian", "Тамил / Юж. индиец", "south_indian", "local_national:TAM", "consonant_foreign")
	regEth("eurasian_other_sgp", "Eurasian / Global", "Евразиец / Мировой", "anglo", "english", "consonant_foreign")
	regEth("malaysian_chinese", "Malaysian Chinese", "Китайск. малайзиец", "singaporean_chinese", "mandarin", "indeclinable_all")
	regEth("borneo_orang_asli_bumi", "Sabah / Sarawak Bumi", "Коренной бумипутра", "malay_indonesian", "indonesian_malay", "consonant_foreign")
	regEth("non_citizen_worker_mys", "Resident Expat (MYS)", "Резидент-экспат", "malay_indonesian", "english", "consonant_foreign")
	regEth("other_citizen_mys", "Other Citizen (MYS)", "Гражданин Малайзии", "malay_indonesian", "indonesian_malay", "consonant_foreign")
	regEth("hindi_north_indian", "North Indian", "Североиндиец", "north_indian", "hindi_urdu", "vowel_a_declinable")
	regEth("bengali_indian", "Bengali (IND)", "Бенгалец (Индия)", "north_indian", "local_national:BGD", "consonant_foreign")
	regEth("marathi", "Marathi", "Маратхи", "north_indian", "hindi_urdu", "vowel_a_declinable")
	regEth("telugu", "Telugu", "Телугу", "south_indian", "local_national:IND_DR", "consonant_foreign")
	regEth("gujarati", "Gujarati", "Гуджарати", "north_indian", "hindi_urdu", "vowel_a_declinable")
	regEth("urdu_indian_muslim", "Urdu / Indian Muslim", "Урду / Мусульм. (IND)", "south_asian_muslim", "hindi_urdu", "consonant_foreign")
	regEth("kannada", "Kannada", "Каннада", "south_indian", "local_national:IND_DR", "consonant_foreign")
	regEth("odia", "Odia", "Одиа", "north_indian", "hindi_urdu", "vowel_a_declinable")
	regEth("malayali", "Malayali", "Малаяли", "south_indian", "local_national:IND_DR", "consonant_foreign")
	regEth("punjabi_indian", "Punjabi (IND)", "Пенджабец (Индия)", "north_indian", "hindi_urdu", "vowel_a_declinable")
	regEth("other_indian_regional", "Regional Indian", "Региональный (IND)", "north_indian", "hindi_urdu", "vowel_a_declinable")
	regEth("zhuang", "Zhuang", "Чжуан", "chinese", "thai", "indeclinable_all")
	regEth("uyghur", "Uyghur", "Уйгур", "central_asian_turkic", "turkish", "slavic_possessive")
	regEth("hui", "Hui", "Хуэй", "chinese", "mandarin", "indeclinable_all")
	regEth("miao", "Miao", "Мяо", "chinese", "mandarin", "indeclinable_all")
	regEth("manchu", "Manchu", "Маньчжур", "chinese", "mandarin", "indeclinable_all")
	regEth("yi", "Yi", "И", "chinese", "mandarin", "indeclinable_all")
	regEth("tibetan", "Tibetan", "Тибетец", "mongolian", "local_national:TIB", "consonant_foreign")
	regEth("mongol", "Mongol", "Монгол", "mongolian", "local_national:MNG", "consonant_foreign")
	regEth("other_chinese_minorities", "Minority (CHN)", "Меньшинства Китая", "chinese", "mandarin", "indeclinable_all")
	regEth("javanese", "Javanese", "Яванец", "malay_indonesian", "indonesian_malay", "consonant_foreign")
	regEth("sundanese", "Sundanese", "Сундец", "malay_indonesian", "indonesian_malay", "consonant_foreign")
	regEth("batak", "Batak", "Батак", "malay_indonesian", "indonesian_malay", "consonant_foreign")
	regEth("madurese", "Madurese", "Мадурец", "malay_indonesian", "indonesian_malay", "consonant_foreign")
	regEth("betawi", "Betawi", "Бетави", "malay_indonesian", "indonesian_malay", "consonant_foreign")
	regEth("minangkabau", "Minangkabau", "Минангкабау", "malay_indonesian", "indonesian_malay", "consonant_foreign")
	regEth("buginese", "Buginese", "Бугис", "malay_indonesian", "indonesian_malay", "consonant_foreign")
	regEth("indonesian_chinese", "Indonesian Chinese", "Индонез. китаец", "chinese", "mandarin", "indeclinable_all")
	regEth("other_nusantara", "Nusantara Regional", "Народы Индонезии", "malay_indonesian", "indonesian_malay", "consonant_foreign")
	regEth("punjabi_pakistani", "Punjabi (PAK)", "Пенджабец (PAK)", "south_asian_muslim", "hindi_urdu", "consonant_foreign")
	regEth("pashtun", "Pashtun", "Пуштун", "persian", "persian", "consonant_foreign")
	regEth("sindhi", "Sindhi", "Синдхи", "south_asian_muslim", "hindi_urdu", "consonant_foreign")
	regEth("saraiki", "Saraiki", "Сараики", "south_asian_muslim", "hindi_urdu", "consonant_foreign")
	regEth("muhajir_urdu", "Muhajir (Urdu)", "Мухаджир (Урду)", "south_asian_muslim", "hindi_urdu", "consonant_foreign")
	regEth("baloch", "Baloch", "Белудж", "persian", "persian", "consonant_foreign")
	regEth("other_pakistani", "Other Pakistani", "Народы Пакистана", "south_asian_muslim", "hindi_urdu", "consonant_foreign")
	regEth("bengali", "Bengali", "Бенгалец", "south_asian_muslim", "local_national:BGD", "consonant_foreign")
	regEth("indigenous_cht_bgd", "Chittagong Hill", "Народы ЧХТ", "thai_khmer_lao", "local_national:BGD", "consonant_foreign")
	regEth("visayan_cebuano", "Visayan / Cebuano", "Висайя / Себуано", "filipino", "local_national:PHL", "consonant_foreign")
	regEth("ilocano", "Ilocano", "Илокано", "filipino", "local_national:PHL", "consonant_foreign")
	regEth("hiligaynon", "Hiligaynon", "Хилигайнон", "filipino", "local_national:PHL", "consonant_foreign")
	regEth("bikol", "Bikol", "Биколь", "filipino", "local_national:PHL", "consonant_foreign")
	regEth("moro_filipino", "Moro (PHL)", "Моро (Филиппины)", "malay_indonesian", "local_national:PHL", "consonant_foreign")
	regEth("waray", "Waray", "Варай", "filipino", "local_national:PHL", "consonant_foreign")
	regEth("other_filipino", "Other Filipino", "Народы Филиппин", "filipino", "local_national:PHL", "consonant_foreign")
	regEth("tay_thai_vnm", "Tày / Thai (VNM)", "Тай (Вьетнам)", "thai_khmer_lao", "thai", "consonant_foreign")
	regEth("muong", "Muong", "Мыонг", "vietnamese", "vietnamese", "consonant_foreign")
	regEth("hmong", "Hmong", "Хмонг", "thai_khmer_lao", "vietnamese", "consonant_foreign")
	regEth("khmer_vnm", "Khmer Krom", "Кхмер (Вьетнам)", "thai_khmer_lao", "local_national:KHM", "consonant_foreign")
	regEth("hoa_chinese", "Hoa Chinese", "Хоа (Китайский)", "chinese", "mandarin", "indeclinable_all")
	regEth("other_vnm_highland", "Highland Minority", "Горные народы VNM", "vietnamese", "vietnamese", "consonant_foreign")
	regEth("persian", "Persian", "Перс", "persian", "persian", "consonant_foreign")
	regEth("azerbaijani", "Azerbaijani", "Азербайджанец", "turkish", "turkish", "consonant_foreign")
	regEth("lur", "Lur", "Лур", "persian", "persian", "consonant_foreign")
	regEth("arab_iranian", "Iranian Arab", "Иранский араб", "mena", "arabic", "consonant_foreign")
	regEth("turkmen_turkic", "Turkmen", "Туркмен", "central_asian_turkic", "turkish", "consonant_foreign")
	regEth("caspian_armenian_other", "Caspian / Minorities", "Каспийские народы", "persian", "persian", "consonant_foreign")
	regEth("kazakh", "Kazakh", "Казах", "central_asian_turkic", "local_national:KAZ", "slavic_possessive")
	regEth("uzbek", "Uzbek", "Узбек", "central_asian_turkic", "local_national:UZB", "slavic_possessive")
	regEth("other_kaz", "Other Kazakhstan", "Народы Казахстана", "korean", "russian", "consonant_foreign")
	regEth("israeli_jewish", "Israeli Jewish", "Еврей (Израиль)", "hebrew_israeli", "local_national:ISR", "consonant_foreign")
	regEth("israeli_arab", "Arab Israeli", "Араб (Израиль)", "mena", "arabic", "consonant_foreign")
	regEth("non_arab_other_isr", "Russian-Speaking / Other", "Выходцы из СНГ/др.", "east_slavic", "local_national:ISR", "slavic_possessive")
	regEth("druze", "Druze", "Друз", "mena", "arabic", "consonant_foreign")

	// MENA / GCC
	regEth("egyptian_arab", "Egyptian Arab", "Египетский араб", "mena", "arabic", "consonant_foreign")
	regEth("coptic_egyptian", "Coptic Egyptian", "Копт", "mena", "arabic", "consonant_foreign")
	regEth("nubian_bedouin_amazigh", "Nubian / Amazigh", "Нубиец / Бербер", "mena", "arabic", "consonant_foreign")
	regEth("levant_sudan_resident", "Resident (EGY)", "Резидент (Египет)", "mena", "arabic", "consonant_foreign")
	regEth("emirati_arab", "Emirati Arab", "Эмиратский араб", "mena", "arabic", "consonant_foreign")
	regEth("saudi_arab", "Saudi Arab", "Саудовский араб", "mena", "arabic", "consonant_foreign")
	regEth("qatari_arab", "Qatari Arab", "Катарский араб", "mena", "arabic", "consonant_foreign")
	regEth("kuwaiti_arab", "Kuwaiti Arab", "Кувейтский араб", "mena", "arabic", "consonant_foreign")
	regEth("bahraini_arab", "Bahraini Arab", "Бахрейнский араб", "mena", "arabic", "consonant_foreign")
	regEth("omani_arab", "Omani Arab", "Оманский араб", "mena", "arabic", "consonant_foreign")
	regEth("indian_expat", "Indian Expat", "Индийский экспат", "south_indian", "hindi_urdu", "consonant_foreign")
	regEth("pakistani_expat", "Pakistani Expat", "Пакистанский экспат", "south_asian_muslim", "hindi_urdu", "consonant_foreign")
	regEth("other_western_iran_expat", "Western / Iranian Expat", "Западн./Иран. экспат", "anglo", "english", "consonant_foreign")
	regEth("egyptian_levant_arab", "Egyptian / Levant Arab", "Араб (Египет/Левант)", "mena", "arabic", "consonant_foreign")
	regEth("bangladeshi_expat", "Bangladeshi Expat", "Бангладешский экспат", "south_asian_muslim", "local_national:BGD", "consonant_foreign")
	regEth("filipino_expat", "Filipino Expat", "Филиппинский экспат", "filipino", "local_national:PHL", "consonant_foreign")
	regEth("non_saudi_arab", "Non-Saudi Arab", "Араб-резидент", "mena", "arabic", "consonant_foreign")
	regEth("south_asian_expat", "South Asian Expat", "Южноазиатский экспат", "south_asian_muslim", "hindi_urdu", "consonant_foreign")
	regEth("other_expat_sau", "Other Expat (SAU)", "Экспат (Сауд. Аравия)", "horn_of_africa", "english", "consonant_foreign")
	regEth("se_asian_expat", "SE Asian Expat", "ЮВА-экспат", "filipino", "indonesian_malay", "consonant_foreign")
	regEth("other_arab_global_qat", "Global / Arab Expat", "Араб./Миров. экспат", "mena", "arabic", "consonant_foreign")
	regEth("nepali_expat", "Nepali Expat", "Непальский экспат", "north_indian", "hindi_urdu", "vowel_a_declinable")

	// Latin America
	regEth("pardo_brazilian", "Pardo Brazilian", "Парду (Бразилия)", "lusophone", "portuguese", "vowel_a_declinable")
	regEth("euro_brazilian", "Euro-Brazilian", "Евро-бразилец", "lusophone", "portuguese", "vowel_a_declinable")
	regEth("afro_brazilian", "Afro-Brazilian", "Афро-бразилец", "lusophone", "portuguese", "vowel_a_declinable")
	regEth("indigenous_brazilian", "Indigenous Brazilian", "Коренной бразилец", "lusophone", "portuguese", "vowel_a_declinable")
	regEth("nikkei_asian_brazilian", "Nikkei Brazilian", "Никкэй (Бразилия)", "japanese", "portuguese", "indeclinable_all")
	regEth("mestizo_mexican", "Mestizo Mexican", "Метис (Мексика)", "hispanic", "spanish", "vowel_a_declinable")
	regEth("indigenous_mexican", "Indigenous Mexican", "Коренной (Мексика)", "mesoamerican_indigenous", "spanish", "consonant_foreign")
	regEth("euro_mexican", "Euro-Mexican", "Евро-мексиканец", "hispanic", "spanish", "vowel_a_declinable")
	regEth("afro_mexican", "Afro-Mexican", "Афро-мексиканец", "hispanic", "spanish", "vowel_a_declinable")
	regEth("mestizo_peruvian", "Mestizo Peruvian", "Метис (Перу)", "hispanic", "spanish", "vowel_a_declinable")
	regEth("quechua", "Quechua", "Кечуа", "andean_indigenous", "spanish", "consonant_foreign")
	regEth("euro_peruvian", "Euro-Peruvian", "Евро-перуанец", "hispanic", "spanish", "vowel_a_declinable")
	regEth("amazonian_nikkei_other", "Amazonian / Nikkei", "Амазонский / Никкэй", "andean_indigenous", "spanish", "consonant_foreign")
	regEth("afro_peruvian", "Afro-Peruvian", "Афро-перуанец", "hispanic", "spanish", "vowel_a_declinable")
	regEth("aymara", "Aymara", "Аймара", "andean_indigenous", "spanish", "consonant_foreign")
	regEth("mestizo_bolivian", "Mestizo Bolivian", "Метис (Боливия)", "hispanic", "spanish", "vowel_a_declinable")
	regEth("euro_bolivian", "Euro-Bolivian", "Евро-боливиец", "hispanic", "spanish", "vowel_a_declinable")
	regEth("lowland_indigenous_bol", "Lowland Indigenous", "Коренной (Боливия)", "andean_indigenous", "spanish", "consonant_foreign")
	regEth("afro_bolivian", "Afro-Bolivian", "Афро-боливиец", "hispanic", "spanish", "vowel_a_declinable")
	regEth("mestizo_colombian", "Mestizo Colombian", "Метис (Колумбия)", "hispanic", "spanish", "vowel_a_declinable")
	regEth("euro_colombian", "Euro-Colombian", "Евро-колумбиец", "hispanic", "spanish", "vowel_a_declinable")
	regEth("afro_colombian", "Afro-Colombian", "Афро-колумбиец", "hispanic", "spanish", "vowel_a_declinable")
	regEth("indigenous_colombian", "Indigenous Colombian", "Коренной (Колумбия)", "andean_indigenous", "spanish", "consonant_foreign")
	regEth("ladino_mestizo", "Ladino / Mestizo", "Ладино / Метис", "hispanic", "spanish", "vowel_a_declinable")
	regEth("maya", "Maya", "Майя", "mesoamerican_indigenous", "spanish", "consonant_foreign")
	regEth("xinka", "Xinka", "Шинка", "mesoamerican_indigenous", "spanish", "consonant_foreign")
	regEth("garifuna_other", "Garifuna / Caribbean", "Гарифуна / Карибск.", "caribbean", "spanish", "consonant_foreign")

	// Africa (Core + Curated)
	regEth("hausa_fulani", "Hausa-Fulani", "Хауса-Фулани", "nigerian_hausa", "local_national:HAU", "consonant_foreign")
	regEth("yoruba", "Yoruba", "Йоруба", "nigerian_yoruba", "local_national:YOR", "indeclinable_all")
	regEth("middle_belt_nigerian", "Middle Belt Nigerian", "Народы Среднего пояса", "nigerian_hausa", "english", "consonant_foreign")
	regEth("igbo", "Igbo", "Игбо", "nigerian_igbo", "local_national:IBO", "consonant_foreign")
	regEth("ijaw_niger_delta", "Niger Delta (Ijaw/Edo)", "Народы дельты Нигера", "nigerian_igbo", "english", "consonant_foreign")
	regEth("oromo", "Oromo", "Оромо", "horn_of_africa", "local_national:ETH", "indeclinable_all")
	regEth("amhara", "Amhara", "Амхара", "horn_of_africa", "local_national:ETH", "indeclinable_all")
	regEth("somali", "Somali", "Сомалиец", "horn_of_africa", "local_national:SOM", "indeclinable_all")
	regEth("tigray", "Tigray", "Тиграи", "horn_of_africa", "local_national:ETH", "indeclinable_all")
	regEth("sidama", "Sidama", "Сидама", "horn_of_africa", "local_national:ETH", "indeclinable_all")
	regEth("other_ethiopian", "Ethiopian Regional", "Народы Эфиопии", "horn_of_africa", "local_national:ETH", "indeclinable_all")
	regEth("luba", "Luba", "Луба", "central_african", "swahili", "consonant_foreign")
	regEth("mongo", "Mongo", "Монго", "central_african", "french", "consonant_foreign")
	regEth("kongo", "Kongo", "Конго", "central_african", "french", "consonant_foreign")
	regEth("mangbetu_azande", "Mangbetu / Azande", "Мангбету / Азанде", "central_african", "french", "consonant_foreign")
	regEth("other_congolese_bantu", "Congolese Bantu", "Банту (ДР Конго)", "central_african", "swahili", "consonant_foreign")
	regEth("other_black_zaf", "South African Bantu", "Южноафр. банту", "southern_african", "english", "indeclinable_all")
	regEth("zulu", "Zulu", "Зулу", "southern_african", "local_national:ZAF_ZU", "indeclinable_all")
	regEth("xhosa", "Xhosa", "Коса", "southern_african", "local_national:ZAF_XH", "indeclinable_all")
	regEth("coloured_zaf", "Coloured (ZAF)", "Цветные (ЮАР)", "dutch_flemish", "dutch", "consonant_foreign")
	regEth("afrikaner", "Afrikaner", "Африканер", "dutch_flemish", "dutch", "consonant_foreign")
	regEth("anglo_south_african", "Anglo-South African", "Англо-южноафриканец", "anglo", "english", "consonant_foreign")
	regEth("indian_south_african", "Indian South African", "Индо-южноафриканец", "south_indian", "english", "consonant_foreign")
	regEth("other_zaf", "Other (ZAF)", "Другие (ЮАР)", "southern_african", "english", "indeclinable_all")
	regEth("kikuyu", "Kikuyu", "Кикуйю", "east_south_african", "swahili", "consonant_foreign")
	regEth("luhya", "Luhya", "Лухья", "east_south_african", "swahili", "consonant_foreign")
	regEth("kalenjin", "Kalenjin", "Календжин", "east_south_african", "swahili", "consonant_foreign")
	regEth("luo", "Luo", "Луо", "east_south_african", "swahili", "consonant_foreign")
	regEth("kamba", "Kamba", "Камба", "east_south_african", "swahili", "consonant_foreign")
	regEth("kisii", "Kisii", "Кисии", "east_south_african", "swahili", "consonant_foreign")
	regEth("mijikenda", "Mijikenda", "Миджикенда", "east_south_african", "swahili", "consonant_foreign")
	regEth("meru", "Meru", "Меру", "east_south_african", "swahili", "consonant_foreign")
	regEth("other_kenyan", "Other Kenyan", "Народы Кении", "east_south_african", "swahili", "consonant_foreign")

	// Regional Macro-Typology Identities (cover remaining 144 sovereigns cleanly)
	regEth("nordic_majority", "Nordic Majority", "Скандинав / Североевроп.", "nordic", "nordic", "consonant_foreign")
	regEth("dutch_majority", "Dutch", "Голландец", "dutch_flemish", "dutch", "consonant_foreign")
	regEth("austrian_germanic", "Austrian / Germanic", "Австриец / Немец", "germanic", "german", "consonant_foreign")
	regEth("portuguese_lusophone", "Portuguese", "Португалец", "lusophone", "portuguese", "vowel_a_declinable")
	regEth("irish_celtic", "Irish", "Ирландец", "irish_celtic", "english", "consonant_foreign")
	regEth("west_slavic_majority", "West Slavic", "Западнославянский", "west_slavic", "polish", "slavic_adjectival")
	regEth("east_baltic_majority", "Baltic / Finno-Ugric", "Балтийский / Финно-угр.", "baltic", "local_national:EST", "consonant_foreign")
	regEth("romanian_moldovan", "Romanian / Moldovan", "Румын / Молдаванин", "romanian", "local_national:ROU", "indeclinable_all")
	regEth("hungarian_majority", "Hungarian", "Венгр", "hungarian", "local_national:HUN", "consonant_foreign")
	regEth("greek_majority", "Greek", "Грек", "greek", "local_national:GRC", "consonant_foreign")
	regEth("balkan_slavic_majority", "South Slavic", "Южнославянский", "balkan_slavic", "local_national:SRB", "consonant_foreign")
	regEth("georgian_caucasus", "Georgian / Caucasus", "Грузин / Кавказец", "caucasus", "local_national:GEO", "indeclinable_all")
	regEth("taiwanese_han", "Han Taiwanese", "Тайванец (Хань)", "chinese", "mandarin", "indeclinable_all")
	regEth("mongol_steppe", "Mongol", "Монгол", "mongolian", "local_national:MNG", "consonant_foreign")
	regEth("central_asian_majority", "Central Asian Turkic", "Тюркоязычный (ЦА)", "central_asian_turkic", "local_national:UZB", "slavic_possessive")
	regEth("tajik_persian", "Tajik / Persian", "Таджик / Перс", "persian", "persian", "consonant_foreign")
	regEth("thai_southeast", "Thai / Mainland SEA", "Таец / ЮВА", "thai_khmer_lao", "thai", "consonant_foreign")
	regEth("sinhalese_south", "South Asian Regional", "Южноазиат", "south_asian", "local_national:LKA", "consonant_foreign")
	regEth("afghan_pashtun_tajik", "Afghan", "Афганец", "persian", "persian", "consonant_foreign")
	regEth("arab_majority", "Arab", "Араб", "mena", "arabic", "consonant_foreign")
	regEth("amazigh_maghreb", "Amazigh / Berber", "Амазиг / Бербер", "mena", "arabic", "consonant_foreign")
	regEth("latam_southern_euro", "Southern Cone Euro", "Южноамер. европ.", "hispanic", "spanish", "vowel_a_declinable")
	regEth("latam_mestizo_majority", "Latin American Mestizo", "Латиноамер. метис", "hispanic", "spanish", "vowel_a_declinable")
	regEth("afro_caribbean", "Afro-Caribbean", "Афро-карибец", "caribbean", "english", "consonant_foreign")
	regEth("franco_caribbean", "Franco-Creole Caribbean", "Франко-креол", "french", "french", "indeclinable_all")
	regEth("indo_caribbean", "Indo-Caribbean", "Индо-карибец", "north_indian", "hindi_urdu", "vowel_a_declinable")
	regEth("melanesian_polynesian", "Pacific Islander", "Океаниец / Полинезиец", "pacific", "english", "consonant_foreign")
	regEth("west_franco_africa", "West African", "Западноафриканец", "west_african_francophone", "french", "consonant_foreign")
	regEth("west_anglo_africa", "West African (Anglo)", "Западноафриканец", "west_african", "english", "consonant_foreign")
	regEth("east_swahili_africa", "East African", "Восточноафриканец", "east_south_african", "swahili", "consonant_foreign")
	regEth("horn_africa_majority", "Horn of Africa", "Народы Афр. Рога", "horn_of_africa", "local_national:ETH", "indeclinable_all")
	regEth("southern_africa_majority", "Southern African", "Южноафриканец", "southern_african", "english", "indeclinable_all")
	regEth("lusophone_africa", "Lusophone African", "Лузоафриканец", "lusophone", "portuguese", "vowel_a_declinable")
	regEth("central_bantu_africa", "Central African", "Центральноафриканец", "central_african", "french", "consonant_foreign")
	regEth("andean_indigenous", "Andean Indigenous", "Коренной (Анды)", "andean_indigenous", "spanish", "consonant_foreign")
	regEth("north_caucasus", "North Caucasus Peoples", "Народы Сев. Кавказа", "north_caucasus", "local_national:RUS_NC", "slavic_possessive")
	regEth("south_indian", "South Indian Diaspora", "Южноиндиец", "south_indian", "english", "consonant_foreign")
	// Explicit v0.19.2 regional & national parity groups (eliminates cross-country ID leakage)
	regEth("bosniak", "Bosniak", "Босняк", "balkan_slavic", "local_national:BIH", "consonant_foreign")
	regEth("serb", "Serb", "Серб", "balkan_slavic", "local_national:SRB", "consonant_foreign")
	regEth("croat", "Croat", "Хорват", "balkan_slavic", "local_national:HRV", "consonant_foreign")
	regEth("slovenian", "Slovenian", "Словенец", "balkan_slavic", "local_national:SVN", "consonant_foreign")
	regEth("macedonian", "Macedonian", "Македонец", "balkan_slavic", "local_national:MKD", "consonant_foreign")
	regEth("montenegrin", "Montenegrin", "Черногорец", "balkan_slavic", "local_national:MNE", "consonant_foreign")
	regEth("luxembourgish", "Luxembourgish", "Люксембуржец", "germanic", "german", "consonant_foreign")
	regEth("maltese", "Maltese", "Мальтиец", "italian", "local_national:MLT", "indeclinable_all")
	regEth("new_zealander_euro", "NZ European (Pākehā)", "Новозеландец (европ.)", "anglo", "english", "consonant_foreign")
	regEth("asian_new_zealander", "Asian New Zealander", "Азиат (Нов. Зеландия)", "chinese", "mandarin", "indeclinable_all")
	regEth("pacific_asian_diaspora", "Pacific Asian Diaspora", "Азиатск. диаспора (Океания)", "chinese", "english", "indeclinable_all")
	regEth("south_asian_fijian", "Indo-Fijian", "Индо-фиджиец", "north_indian", "hindi_urdu", "vowel_a_declinable")
	regEth("south_asian_mauritian", "Indo-Mauritian", "Индо-маврикиец", "north_indian", "hindi_urdu", "vowel_a_declinable")
	regEth("creole_mauritian", "Mauritian Creole", "Маврикийский креол", "french", "french", "indeclinable_all")
	regEth("latin_american_euro", "Euro-Latin American", "Евро-латиноамериканец", "hispanic", "spanish", "vowel_a_declinable")
	regEth("latin_american_afro", "Afro-Latin American", "Афро-латиноамериканец", "hispanic", "spanish", "vowel_a_declinable")
	regEth("caribbean_euro", "Euro-Caribbean", "Евро-карибец", "anglo", "english", "consonant_foreign")
	regEth("maghrebi_resident", "Maghreb / Med Resident", "Резидент Магриба", "mena", "arabic", "consonant_foreign")
	regEth("arab_resident_gcc", "Arab Resident (GCC)", "Араб-резидент (ССАГПЗ)", "mena", "arabic", "consonant_foreign")
	regEth("mainland_sea_highland", "Mainland SEA Highland", "Горные народы ЮВА", "thai_khmer_lao", "thai", "consonant_foreign")
	regEth("burmese_bamar", "Bamar (Myanmar)", "Бирманец (Бамар)", "thai_khmer_lao", "local_national:MMR", "consonant_foreign")
	regEth("khmer", "Khmer", "Кхмер", "thai_khmer_lao", "local_national:KHM", "consonant_foreign")
	regEth("lao_loum", "Lao Loum", "Лао", "thai_khmer_lao", "local_national:LAO", "consonant_foreign")
	regEth("timorese_tetum", "Tetum (Timor-Leste)", "Тетум (Вост. Тимор)", "lusophone", "portuguese", "vowel_a_declinable")
	regEth("timorese_highland", "Timorese Regional", "Народы Вост. Тимора", "malay_indonesian", "local_national:TLS", "consonant_foreign")
	regEth("nepali_pahari", "Nepali / Pahari", "Непалец (Пахари)", "north_indian", "local_national:NPL", "vowel_a_declinable")
	regEth("bhutanese_ngalop", "Ngalop / Bhutanese", "Нгалоп (Бутан)", "mongolian", "local_national:BTN", "consonant_foreign")
	regEth("maldivian_dhivehi", "Maldivian (Dhivehi)", "Мальдивец (Дивехи)", "south_asian_muslim", "local_national:MDV", "consonant_foreign")
	regEth("sri_lankan_moor", "Sri Lankan Moor", "Ланкийский мавр", "south_asian_muslim", "local_national:LKA", "consonant_foreign")
	regEth("maronite_lebanese", "Maronite Christian (LBN)", "Маронит (Ливан)", "mena", "arabic", "consonant_foreign")
	regEth("sunni_lebanese", "Sunni Arab (LBN)", "Суннит (Ливан)", "mena", "arabic", "consonant_foreign")
	regEth("shia_lebanese", "Shia Arab (LBN)", "Шиит (Ливан)", "mena", "arabic", "consonant_foreign")
}

// LookupEthnicity retrieves the EthnicitySpec for id.
func LookupEthnicity(id string) (EthnicitySpec, bool) {
	spec, ok := ethnicityRegistry[strings.TrimSpace(id)]
	return spec, ok
}

// LookupEthnicityDeclension returns DeclensionClass for Heritage[0].EthnicityID or falls back cleanly.
func LookupEthnicityDeclension(ethID string) string {
	if spec, ok := ethnicityRegistry[strings.TrimSpace(ethID)]; ok {
		return spec.DeclensionClass
	}
	return "consonant_foreign"
}

func ew(pairs ...any) []EthnicityWeight {
	out := make([]EthnicityWeight, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		out = append(out, EthnicityWeight{
			EthnicityID: pairs[i].(string),
			WeightBPS:   pairs[i+1].(int),
		})
	}
	return out
}

// 42 Curated census tables (6 Core + 36 Flagship), every slice summing strictly to 10_000 BPS.
var countryEthnicityTables = map[string][]EthnicityWeight{
	// Core 6
	"USA": ew("anglo_euro_american", 5780, "hispanic_latino", 1870, "african_american", 1210, "mixed_draw", 410, "east_asian_american", 220, "se_asian_american", 220, "south_asian_american", 160, "native_pacific_american", 130),
	"DEU": ew("german", 6960, "eu_west_south_diaspora", 520, "balkan_se_euro_diaspora", 460, "turkish", 360, "levantine_arab", 320, "polish", 280, "russian_aussiedler", 240, "ukrainian", 180, "global_other_diaspora", 680),
	"JPN": ew("japanese", 9690, "han_chinese", 70, "vietnamese_kinh", 50, "korean", 40, "filipino_tagalog", 30, "brazilian_nikkei", 20, "asian_global_other", 100),
	"SGP": ew("chinese_singaporean", 7400, "malay", 1350, "tamil_south_indian", 900, "eurasian_other_sgp", 350),
	"TUR": ew("turkish", 7400, "kurdish", 1900, "levantine_arab", 400, "caucasus_balkan_tur", 300),
	"NGA": ew("hausa_fulani", 3000, "yoruba", 2100, "middle_belt_nigerian", 1900, "igbo", 1800, "ijaw_niger_delta", 1200),

	// Top 36 Flagship
	"RUS": ew("russian", 8090, "volga_tatar", 360, "chechen", 130, "bashkir", 120, "chuvash", 80, "avar_dagestani", 80, "armenian", 70, "ukrainian", 70, "other_peoples_russia", 1000),
	"IND": ew("hindi_north_indian", 4360, "bengali_indian", 800, "marathi", 690, "telugu", 670, "tamil_south_indian", 570, "gujarati", 460, "urdu_indian_muslim", 420, "kannada", 360, "odia", 310, "malayali", 290, "punjabi_indian", 270, "other_indian_regional", 800),
	"CHN": ew("han_chinese", 9110, "zhuang", 140, "uyghur", 80, "hui", 80, "miao", 80, "manchu", 70, "yi", 70, "tibetan", 50, "mongol", 50, "other_chinese_minorities", 270),
	"IDN": ew("javanese", 4020, "sundanese", 1550, "batak", 360, "madurese", 300, "betawi", 290, "minangkabau", 270, "buginese", 270, "malay", 230, "indonesian_chinese", 120, "other_nusantara", 2590),
	"BRA": ew("pardo_brazilian", 4530, "euro_brazilian", 4350, "afro_brazilian", 1020, "indigenous_brazilian", 60, "nikkei_asian_brazilian", 40),
	"PAK": ew("punjabi_pakistani", 3700, "pashtun", 1820, "sindhi", 1430, "saraiki", 1200, "muhajir_urdu", 930, "baloch", 340, "other_pakistani", 580),
	"BGD": ew("bengali", 9900, "indigenous_cht_bgd", 100),
	"ETH": ew("oromo", 3580, "amhara", 2410, "somali", 720, "tigray", 570, "sidama", 410, "other_ethiopian", 2310),
	"COD": ew("luba", 1800, "mongo", 1700, "kongo", 1200, "mangbetu_azande", 1000, "other_congolese_bantu", 4300),
	"MEX": ew("mestizo_mexican", 6200, "indigenous_mexican", 2150, "euro_mexican", 1450, "afro_mexican", 200),
	"PHL": ew("filipino_tagalog", 2600, "visayan_cebuano", 2230, "ilocano", 800, "hiligaynon", 790, "bikol", 650, "moro_filipino", 550, "waray", 380, "other_filipino", 2000),
	"VNM": ew("vietnamese_kinh", 8530, "tay_thai_vnm", 380, "muong", 150, "hmong", 150, "khmer_vnm", 130, "hoa_chinese", 80, "other_vnm_highland", 580),
	"EGY": ew("egyptian_arab", 8950, "coptic_egyptian", 950, "nubian_bedouin_amazigh", 60, "levant_sudan_resident", 40),
	"IRN": ew("persian", 6100, "azerbaijani", 1600, "kurdish", 1000, "lur", 600, "baloch", 200, "arab_iranian", 200, "turkmen_turkic", 200, "caspian_armenian_other", 100),
	"GBR": ew("british_white", 7440, "irish_other_european", 730, "british_indian", 310, "mixed_draw", 290, "british_pakistani", 270, "black_african_uk", 250, "british_bangladeshi", 110, "black_caribbean_uk", 100, "chinese_arab_other_uk", 500),
	"FRA": ew("french_metropolitan", 7300, "euro_origin_france", 950, "maghrebi_origin", 750, "ssa_origin_france", 450, "turkish_mena_origin", 250, "asian_overseas_other", 300),
	"ITA": ew("italian", 9090, "romanian", 180, "albanian", 70, "maghrebi_origin", 70, "han_chinese", 50, "ukrainian", 50, "global_diaspora_ita", 490),
	"ESP": ew("castilian_spanish", 6680, "catalan_valencian", 1050, "latam_origin_spain", 820, "galician_basque", 450, "maghrebi_origin", 240, "romanian", 120, "other_eu_global_esp", 640),
	"POL": ew("polish", 9350, "ukrainian", 350, "silesian", 150, "kashubian", 50, "german", 40, "belarusian_other", 60),
	"UKR": ew("ukrainian", 7780, "russian", 1730, "belarusian", 60, "crimean_tatar", 50, "moldovan_romanian", 50, "bulgarian_hungarian", 40, "polish_jewish_other", 290),
	"CAN": ew("anglo_euro_canadian", 5300, "quebecois_french", 1680, "south_asian_canadian", 710, "indigenous_canadian", 500, "chinese_canadian", 470, "black_canadian", 430, "filipino_canadian", 260, "arab_canadian", 190, "latam_canadian", 160, "other_asian_global_can", 300),
	"AUS": ew("anglo_celtic_australian", 5720, "continental_euro_aus", 1580, "chinese_australian", 550, "indian_australian", 380, "indigenous_australian", 380, "se_asian_australian", 200, "levantine_arab", 180, "maori_pasifika", 150, "other_asia_global_aus", 860),
	"ZAF": ew("other_black_zaf", 4070, "zulu", 2440, "xhosa", 1630, "coloured_zaf", 820, "afrikaner", 440, "anglo_south_african", 290, "indian_south_african", 270, "other_zaf", 40),
	"KEN": ew("kikuyu", 1710, "luhya", 1440, "kalenjin", 1340, "luo", 1070, "kamba", 980, "somali", 580, "kisii", 570, "mijikenda", 520, "meru", 420, "other_kenyan", 1370),
	"MYS": ew("malay", 5230, "malaysian_chinese", 2020, "borneo_orang_asli_bumi", 1110, "non_citizen_worker_mys", 1000, "tamil_south_indian", 580, "other_citizen_mys", 60),
	"KAZ": ew("kazakh", 7100, "russian", 1490, "uzbek", 330, "ukrainian", 190, "uyghur", 150, "german", 110, "volga_tatar", 110, "other_kaz", 520),
	"BEL": ew("flemish_belgian", 3650, "walloon_belgian", 2700, "eu_origin_belgium", 1550, "maghrebi_origin", 650, "congolese_ssa_origin", 450, "turkish", 300, "other_non_eu_bel", 700),
	"CHE": ew("swiss_german", 4750, "eu_efta_resident_che", 1850, "swiss_french", 1750, "swiss_italian", 600, "balkan_turkish_che", 550, "global_non_eu_che", 450, "romansh", 50),
	"ISR": ew("israeli_jewish", 7320, "israeli_arab", 2110, "non_arab_other_isr", 410, "druze", 160),
	"ARE": ew("indian_expat", 3800, "pakistani_expat", 1650, "emirati_arab", 1150, "other_western_iran_expat", 1080, "egyptian_levant_arab", 1000, "bangladeshi_expat", 720, "filipino_expat", 600),
	"SAU": ew("saudi_arab", 5840, "non_saudi_arab", 1580, "south_asian_expat", 1450, "other_expat_sau", 580, "se_asian_expat", 550),
	"QAT": ew("indian_expat", 2180, "other_arab_global_qat", 2120, "bangladeshi_expat", 1250, "nepali_expat", 1250, "qatari_arab", 1050, "egyptian_arab", 940, "filipino_expat", 740, "pakistani_expat", 470),
	"PER": ew("mestizo_peruvian", 6020, "quechua", 2230, "euro_peruvian", 590, "amazonian_nikkei_other", 560, "afro_peruvian", 360, "aymara", 240),
	"BOL": ew("mestizo_bolivian", 5400, "quechua", 2100, "aymara", 1600, "euro_bolivian", 480, "lowland_indigenous_bol", 400, "afro_bolivian", 20),
	"COL": ew("mestizo_colombian", 5000, "euro_colombian", 3630, "afro_colombian", 930, "indigenous_colombian", 440),
	"GTM": ew("ladino_mestizo", 5600, "maya", 4170, "xinka", 180, "garifuna_other", 50),
}

// 18 City-level demographic overrides (§3.1).
var cityEthnicityOverrides = map[string][]EthnicityWeight{
	"modern:city:lagos":            ew("yoruba", 5800, "igbo", 2000, "ijaw_niger_delta", 1100, "hausa_fulani", 700, "middle_belt_nigerian", 400),
	"world:city:nga_kano":          ew("hausa_fulani", 8200, "middle_belt_nigerian", 1000, "yoruba", 400, "igbo", 300, "ijaw_niger_delta", 100),
	"world:city:nga_enugu":         ew("igbo", 8800, "ijaw_niger_delta", 600, "middle_belt_nigerian", 300, "yoruba", 200, "hausa_fulani", 100),
	"modern:city:nyc":              ew("anglo_euro_american", 3090, "hispanic_latino", 2830, "african_american", 2020, "east_asian_american", 850, "south_asian_american", 480, "se_asian_american", 230, "mixed_draw", 400, "native_pacific_american", 100),
	"world:city:usa_san_francisco": ew("anglo_euro_american", 3810, "east_asian_american", 2150, "hispanic_latino", 1560, "se_asian_american", 800, "south_asian_american", 450, "mixed_draw", 620, "african_american", 510, "native_pacific_american", 100),
	"world:city:usa_miami":         ew("hispanic_latino", 7020, "anglo_euro_american", 1400, "african_american", 1190, "mixed_draw", 220, "east_asian_american", 80, "south_asian_american", 50, "native_pacific_american", 40),
	"modern:city:austin":           ew("anglo_euro_american", 4700, "hispanic_latino", 3240, "african_american", 690, "south_asian_american", 450, "east_asian_american", 350, "se_asian_american", 120, "mixed_draw", 380, "native_pacific_american", 70),
	"modern:city:berlin":           ew("german", 6100, "turkish", 750, "polish", 480, "levantine_arab", 520, "russian_aussiedler", 380, "ukrainian", 270, "balkan_se_euro_diaspora", 420, "eu_west_south_diaspora", 480, "global_other_diaspora", 600),
	"modern:city:frankfurt":        ew("german", 4300, "turkish", 850, "balkan_se_euro_diaspora", 1050, "eu_west_south_diaspora", 1100, "levantine_arab", 650, "polish", 450, "russian_aussiedler", 300, "ukrainian", 250, "global_other_diaspora", 1050),
	"world:city:deu_munich":        ew("german", 5000, "balkan_se_euro_diaspora", 1150, "eu_west_south_diaspora", 1100, "turkish", 650, "levantine_arab", 450, "polish", 350, "ukrainian", 250, "russian_aussiedler", 250, "global_other_diaspora", 800),
	"world:city:rus_kazan":         ew("volga_tatar", 4850, "russian", 4650, "chuvash", 120, "bashkir", 80, "other_peoples_russia", 300),
	"world:city:rus_moscow":        ew("russian", 8650, "volga_tatar", 200, "armenian", 140, "ukrainian", 110, "chechen", 60, "avar_dagestani", 60, "other_peoples_russia", 780),
	"world:city:can_montreal":      ew("quebecois_french", 5400, "anglo_euro_canadian", 1600, "arab_canadian", 750, "black_canadian", 750, "latam_canadian", 450, "chinese_canadian", 350, "south_asian_canadian", 300, "filipino_canadian", 150, "indigenous_canadian", 100, "other_asian_global_can", 150),
	"world:city:bel_brussels":      ew("walloon_belgian", 1900, "flemish_belgian", 600, "eu_origin_belgium", 2900, "maghrebi_origin", 1850, "congolese_ssa_origin", 950, "turkish", 650, "other_non_eu_bel", 1150),
	"world:city:che_geneva":        ew("swiss_french", 4800, "eu_efta_resident_che", 3100, "swiss_german", 550, "swiss_italian", 250, "balkan_turkish_che", 450, "global_non_eu_che", 850),
	"world:city:zaf_cape_town":     ew("coloured_zaf", 4200, "xhosa", 3750, "afrikaner", 850, "anglo_south_african", 750, "other_black_zaf", 250, "indian_south_african", 150, "other_zaf", 50),
	"world:city:gbr_london":        ew("british_white", 3680, "irish_other_european", 1700, "black_african_uk", 790, "british_indian", 750, "mixed_draw", 570, "british_bangladeshi", 370, "black_caribbean_uk", 390, "british_pakistani", 330, "chinese_arab_other_uk", 1420),
	"modern:city:istanbul":         ew("turkish", 7200, "kurdish", 1850, "levantine_arab", 550, "caucasus_balkan_tur", 400),
}

// 12 Regional macro-typology assignments for remaining 144 sovereigns (§2.4).
var countryTypologyMap = map[string]string{
	// 1. euro_nordic_west (15)
	"AUT": "euro_nordic_west", "NLD": "euro_nordic_west", "SWE": "euro_nordic_west", "NOR": "euro_nordic_west", "FIN": "euro_nordic_west",
	"DNK": "euro_nordic_west", "ISL": "euro_nordic_west", "IRL": "euro_nordic_west", "PRT": "euro_nordic_west", "LUX": "euro_nordic_west",
	"AND": "euro_nordic_west", "LIE": "euro_nordic_west", "MCO": "euro_nordic_west", "SMR": "euro_nordic_west", "MLT": "euro_nordic_west",
	// 2. euro_central_east_baltic (10)
	"CZE": "euro_central_east_baltic", "SVK": "euro_central_east_baltic", "HUN": "euro_central_east_baltic", "ROU": "euro_central_east_baltic", "MDA": "euro_central_east_baltic",
	"BGR": "euro_central_east_baltic", "EST": "euro_central_east_baltic", "LVA": "euro_central_east_baltic", "LTU": "euro_central_east_baltic", "BLR": "euro_central_east_baltic",
	// 3. euro_balkan_caucasus (12)
	"GRC": "euro_balkan_caucasus", "CYP": "euro_balkan_caucasus", "SRB": "euro_balkan_caucasus", "HRV": "euro_balkan_caucasus", "SVN": "euro_balkan_caucasus",
	"BIH": "euro_balkan_caucasus", "MNE": "euro_balkan_caucasus", "MKD": "euro_balkan_caucasus", "ALB": "euro_balkan_caucasus", "GEO": "euro_balkan_caucasus",
	"ARM": "euro_balkan_caucasus", "AZE": "euro_balkan_caucasus",
	// 4. east_central_asia (10)
	"KOR": "east_central_asia", "PRK": "east_central_asia", "TWN": "east_central_asia", "HKG": "east_central_asia", "MAC": "east_central_asia",
	"MNG": "east_central_asia", "UZB": "east_central_asia", "KGZ": "east_central_asia", "TJK": "east_central_asia", "TKM": "east_central_asia",
	// 5. south_se_asia_multi (11)
	"THA": "south_se_asia_multi", "MMR": "south_se_asia_multi", "KHM": "south_se_asia_multi", "LAO": "south_se_asia_multi", "BRN": "south_se_asia_multi",
	"TLS": "south_se_asia_multi", "LKA": "south_se_asia_multi", "NPL": "south_se_asia_multi", "BTN": "south_se_asia_multi", "MDV": "south_se_asia_multi", "AFG": "south_se_asia_multi",
	// 6. gcc_monarchy_expat (3)
	"KWT": "gcc_monarchy_expat", "OMN": "gcc_monarchy_expat", "BHR": "gcc_monarchy_expat",
	// 7. mena_levant_maghreb (12)
	"JOR": "mena_levant_maghreb", "LBN": "mena_levant_maghreb", "IRQ": "mena_levant_maghreb", "SYR": "mena_levant_maghreb",
	"YEM": "mena_levant_maghreb", "PSE": "mena_levant_maghreb", "MAR": "mena_levant_maghreb", "DZA": "mena_levant_maghreb",
	"TUN": "mena_levant_maghreb", "LBY": "mena_levant_maghreb", "SDN": "mena_levant_maghreb", "MRT": "mena_levant_maghreb",
	// 8. latam_southern_cone (4)
	"ARG": "latam_southern_cone", "URY": "latam_southern_cone", "CHL": "latam_southern_cone", "CRI": "latam_southern_cone",
	// 9. latam_mestizo_multi (10)
	"VEN": "latam_mestizo_multi", "ECU": "latam_mestizo_multi", "PRY": "latam_mestizo_multi", "PAN": "latam_mestizo_multi", "HND": "latam_mestizo_multi",
	"SLV": "latam_mestizo_multi", "NIC": "latam_mestizo_multi", "DOM": "latam_mestizo_multi", "CUB": "latam_mestizo_multi", "PRI": "latam_mestizo_multi",
	// 10. caribbean_guianas (14)
	"HTI": "caribbean_guianas", "JAM": "caribbean_guianas", "TTO": "caribbean_guianas", "BHS": "caribbean_guianas", "BRB": "caribbean_guianas",
	"BLZ": "caribbean_guianas", "GUY": "caribbean_guianas", "SUR": "caribbean_guianas", "LCA": "caribbean_guianas", "GRD": "caribbean_guianas",
	"ATG": "caribbean_guianas", "VCT": "caribbean_guianas", "DMA": "caribbean_guianas", "KNA": "caribbean_guianas",
	// 11. oceania_pacific (7)
	"NZL": "oceania_pacific", "PNG": "oceania_pacific", "FJI": "oceania_pacific", "SLB": "oceania_pacific",
	"VUT": "oceania_pacific", "WSM": "oceania_pacific", "TON": "oceania_pacific",
	// 12. ssa_multi_ethnic (36)
	"GHA": "ssa_multi_ethnic", "SEN": "ssa_multi_ethnic", "CIV": "ssa_multi_ethnic", "CMR": "ssa_multi_ethnic", "BEN": "ssa_multi_ethnic",
	"TGO": "ssa_multi_ethnic", "MLI": "ssa_multi_ethnic", "BFA": "ssa_multi_ethnic", "NER": "ssa_multi_ethnic", "TCD": "ssa_multi_ethnic",
	"GIN": "ssa_multi_ethnic", "SLE": "ssa_multi_ethnic", "LBR": "ssa_multi_ethnic", "GMB": "ssa_multi_ethnic", "CPV": "ssa_multi_ethnic",
	"COG": "ssa_multi_ethnic", "GAB": "ssa_multi_ethnic", "AGO": "ssa_multi_ethnic", "TZA": "ssa_multi_ethnic", "UGA": "ssa_multi_ethnic",
	"RWA": "ssa_multi_ethnic", "BDI": "ssa_multi_ethnic", "SSD": "ssa_multi_ethnic", "SOM": "ssa_multi_ethnic", "DJI": "ssa_multi_ethnic",
	"ZMB": "ssa_multi_ethnic", "ZWE": "ssa_multi_ethnic", "MOZ": "ssa_multi_ethnic", "MWI": "ssa_multi_ethnic", "BWA": "ssa_multi_ethnic",
	"NAM": "ssa_multi_ethnic", "SWZ": "ssa_multi_ethnic", "LSO": "ssa_multi_ethnic", "MDG": "ssa_multi_ethnic", "MUS": "ssa_multi_ethnic", "SYC": "ssa_multi_ethnic",
}

func typologyWeightsFor(iso3 string) ([]EthnicityWeight, bool) {
	typ, ok := countryTypologyMap[iso3]
	if !ok {
		return nil, false
	}
	switch typ {
	case "euro_nordic_west":
		maj := "nordic_majority"
		switch iso3 {
		case "NLD":
			maj = "dutch_majority"
		case "AUT", "LIE":
			maj = "austrian_germanic"
		case "PRT":
			maj = "portuguese_lusophone"
		case "IRL":
			maj = "irish_celtic"
		case "AND":
			maj = "castilian_spanish"
		case "MCO":
			maj = "french_metropolitan"
		case "SMR":
			maj = "italian"
		case "MLT":
			maj = "maltese"
		case "LUX":
			return ew("luxembourgish", 5300, "portuguese_lusophone", 1400, "french_metropolitan", 1500, "eu_west_south_diaspora", 1800), true
		}
		return ew(maj, 8200, "eu_west_south_diaspora", 800, "global_other_diaspora", 1000), true
	case "euro_central_east_baltic":
		maj := "west_slavic_majority"
		switch iso3 {
		case "ROU", "MDA":
			maj = "romanian_moldovan"
		case "HUN":
			maj = "hungarian_majority"
		case "BGR":
			maj = "balkan_slavic_majority"
		case "EST", "LVA", "LTU":
			maj = "east_baltic_majority"
		case "BLR":
			maj = "belarusian"
		}
		return ew(maj, 8600, "russian", 1000, "balkan_se_euro_diaspora", 400), true
	case "euro_balkan_caucasus":
		switch iso3 {
		case "GRC", "CYP":
			return ew("greek_majority", 8200, "turkish", 1000, "balkan_slavic_majority", 800), true
		case "ALB":
			return ew("albanian", 8600, "greek_majority", 700, "balkan_slavic_majority", 700), true
		case "GEO":
			return ew("georgian_caucasus", 8680, "azerbaijani", 630, "armenian", 450, "russian", 240), true
		case "ARM":
			return ew("armenian", 9810, "kurdish", 190), true
		case "AZE":
			return ew("azerbaijani", 9160, "north_caucasus", 340, "russian", 500), true
		case "BIH":
			return ew("bosniak", 5010, "serb", 3080, "croat", 1540, "balkan_slavic_majority", 370), true
		case "SRB":
			return ew("serb", 8060, "hungarian_majority", 280, "bosniak", 230, "balkan_slavic_majority", 1430), true
		case "HRV":
			return ew("croat", 9160, "serb", 320, "balkan_slavic_majority", 520), true
		case "SVN":
			return ew("slovenian", 8310, "serb", 390, "croat", 360, "balkan_slavic_majority", 940), true
		case "MNE":
			return ew("montenegrin", 4500, "serb", 3290, "bosniak", 950, "albanian", 490, "croat", 770), true
		case "MKD":
			return ew("macedonian", 5840, "albanian", 2430, "turkish", 390, "balkan_slavic_majority", 1340), true
		default:
			return ew("balkan_slavic_majority", 8200, "albanian", 1000, "turkish", 800), true
		}
	case "east_central_asia":
		switch iso3 {
		case "KOR", "PRK":
			return ew("korean", 9600, "han_chinese", 400), true
		case "TWN", "HKG", "MAC":
			return ew("taiwanese_han", 9200, "filipino_tagalog", 400, "asian_global_other", 400), true
		case "MNG":
			return ew("mongol_steppe", 9500, "kazakh", 500), true
		case "TJK":
			return ew("tajik_persian", 8600, "central_asian_majority", 1400), true
		default:
			return ew("central_asian_majority", 8500, "tajik_persian", 900, "russian", 600), true
		}
	case "south_se_asia_multi":
		switch iso3 {
		case "AFG":
			return ew("afghan_pashtun_tajik", 7800, "central_asian_majority", 2200), true
		case "LKA":
			return ew("sinhalese_south", 7490, "tamil_south_indian", 1530, "sri_lankan_moor", 980), true
		case "NPL":
			return ew("nepali_pahari", 6800, "tibetan", 2200, "hindi_north_indian", 1000), true
		case "BTN":
			return ew("bhutanese_ngalop", 7200, "nepali_pahari", 2500, "tibetan", 300), true
		case "MDV":
			return ew("maldivian_dhivehi", 8900, "south_indian", 700, "bengali", 400), true
		case "BRN":
			return ew("malay", 6700, "han_chinese", 1000, "asian_global_other", 2300), true
		case "MMR":
			return ew("burmese_bamar", 6800, "mainland_sea_highland", 2700, "han_chinese", 500), true
		case "KHM":
			return ew("khmer", 9540, "mainland_sea_highland", 300, "han_chinese", 160), true
		case "LAO":
			return ew("lao_loum", 5320, "mainland_sea_highland", 4500, "han_chinese", 180), true
		case "TLS":
			return ew("timorese_tetum", 7600, "timorese_highland", 2200, "han_chinese", 200), true
		default:
			return ew("thai_southeast", 7800, "han_chinese", 1200, "mainland_sea_highland", 1000), true
		}
	case "gcc_monarchy_expat":
		switch iso3 {
		case "KWT":
			return ew("kuwaiti_arab", 3000, "arab_resident_gcc", 2800, "indian_expat", 2200, "filipino_expat", 1000, "bangladeshi_expat", 1000), true
		case "BHR":
			return ew("bahraini_arab", 4700, "indian_expat", 2500, "arab_resident_gcc", 1300, "pakistani_expat", 800, "filipino_expat", 700), true
		default: // OMN
			return ew("omani_arab", 5600, "indian_expat", 1900, "bangladeshi_expat", 1200, "arab_resident_gcc", 700, "pakistani_expat", 600), true
		}
	case "mena_levant_maghreb":
		switch iso3 {
		case "MAR":
			return ew("arab_majority", 6000, "amazigh_maghreb", 3800, "maghrebi_resident", 200), true
		case "DZA":
			return ew("arab_majority", 7300, "amazigh_maghreb", 2500, "maghrebi_resident", 200), true
		case "TUN", "LBY":
			return ew("arab_majority", 8500, "amazigh_maghreb", 1300, "maghrebi_resident", 200), true
		case "LBN":
			return ew("maronite_lebanese", 2100, "sunni_lebanese", 3100, "shia_lebanese", 3100, "levantine_arab", 1100, "druze", 600), true
		case "IRQ", "SYR":
			return ew("arab_majority", 7500, "kurdish", 1700, "turkmen_turkic", 800), true
		default:
			return ew("arab_majority", 8800, "horn_africa_majority", 1200), true
		}
	case "latam_southern_cone":
		return ew("latam_southern_euro", 7200, "latam_mestizo_majority", 2400, "andean_indigenous", 400), true
	case "latam_mestizo_multi":
		return ew("latam_mestizo_majority", 6800, "latin_american_euro", 1400, "andean_indigenous", 1000, "latin_american_afro", 800), true
	case "caribbean_guianas":
		switch iso3 {
		case "GUY", "TTO", "SUR":
			return ew("indo_caribbean", 3800, "afro_caribbean", 3400, "latam_mestizo_majority", 2800), true
		case "HTI":
			return ew("franco_caribbean", 9500, "latam_mestizo_majority", 500), true
		default:
			return ew("afro_caribbean", 8200, "latam_mestizo_majority", 1500, "caribbean_euro", 300), true
		}
	case "oceania_pacific":
		switch iso3 {
		case "NZL":
			return ew("new_zealander_euro", 6050, "maori_pasifika", 2400, "asian_new_zealander", 1550), true
		case "FJI":
			return ew("melanesian_polynesian", 6250, "south_asian_fijian", 3750), true
		default:
			return ew("melanesian_polynesian", 8500, "pacific_asian_diaspora", 1500), true
		}
	case "ssa_multi_ethnic":
		switch iso3 {
		case "SOM", "DJI":
			return ew("horn_africa_majority", 9500, "arab_majority", 500), true
		case "AGO", "MOZ", "CPV":
			return ew("lusophone_africa", 9200, "southern_africa_majority", 800), true
		case "SEN", "CIV", "CMR", "BEN", "TGO", "MLI", "BFA", "NER", "TCD", "GIN":
			return ew("west_franco_africa", 9200, "levantine_arab", 800), true
		case "GHA", "SLE", "LBR", "GMB":
			return ew("west_anglo_africa", 9500, "levantine_arab", 500), true
		case "COG", "GAB":
			return ew("central_bantu_africa", 9400, "west_franco_africa", 600), true
		case "ZMB", "ZWE", "MWI", "BWA", "NAM", "SWZ", "LSO":
			return ew("southern_africa_majority", 9500, "anglo_south_african", 500), true
		case "MUS":
			return ew("south_asian_mauritian", 6700, "creole_mauritian", 2800, "han_chinese", 500), true
		default:
			return ew("east_swahili_africa", 9500, "south_indian", 500), true
		}
	}
	return nil, false
}

func gccCitizenEthnicity(iso3 string) string {
	switch iso3 {
	case "ARE":
		return "emirati_arab"
	case "QAT":
		return "qatari_arab"
	case "SAU":
		return "saudi_arab"
	case "KWT":
		return "kuwaiti_arab"
	case "BHR":
		return "bahraini_arab"
	case "OMN":
		return "omani_arab"
	default:
		return ""
	}
}

// AllCountryEthnicityISO3s returns all 186 ISO3 codes covered by countryEthnicityTables + countryTypologyMap in sorted order.
func AllCountryEthnicityISO3s() []string {
	seen := make(map[string]struct{}, 186)
	for k := range countryEthnicityTables {
		seen[k] = struct{}{}
	}
	for k := range countryTypologyMap {
		seen[k] = struct{}{}
	}
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// CountryEthnicityWeights returns exact 10_000-BPS census or typology weights for iso3.
func CountryEthnicityWeights(iso3 string) ([]EthnicityWeight, bool) {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	if tbl, ok := countryEthnicityTables[code]; ok {
		return tbl, true
	}
	return typologyWeightsFor(code)
}

// CityEthnicityWeights returns exact 10_000-BPS city sub-distribution overrides if present.
func CityEthnicityWeights(cityDefID string) ([]EthnicityWeight, bool) {
	w, ok := cityEthnicityOverrides[strings.TrimSpace(cityDefID)]
	return w, ok
}

// AllCityEthnicityOverrideIDs returns all city DefIDs in cityEthnicityOverrides in sorted order.
func AllCityEthnicityOverrideIDs() []string {
	out := make([]string, 0, len(cityEthnicityOverrides))
	for id := range cityEthnicityOverrides {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

func drawWeightAlias(rng *kernel.RNG, table []EthnicityWeight) string {
	if len(table) == 0 {
		return ""
	}
	weights := make([]uint64, len(table))
	for i, row := range table {
		w := row.WeightBPS
		if w <= 0 {
			w = 1
		}
		weights[i] = uint64(w)
	}
	at, err := NewAliasTable(weights)
	if err != nil {
		return table[0].EthnicityID
	}
	idx := at.Sample(rng)
	if idx < 0 || idx >= len(table) {
		return table[0].EthnicityID
	}
	return table[idx].EthnicityID
}

// SampleBirthEthnicity deterministically samples an EthnicityID using O(1) Vose Alias city/country census weights.
func SampleBirthEthnicity(countryISO3, cityDefID string, citizenOnly bool, rng *kernel.RNG) string {
	code := strings.ToUpper(strings.TrimSpace(countryISO3))
	if citizenOnly {
		if gccID := gccCitizenEthnicity(code); gccID != "" {
			return gccID
		}
	}
	if cityDefID != "" {
		if cTbl, ok := CityEthnicityWeights(cityDefID); ok && len(cTbl) > 0 {
			return drawWeightAlias(rng, cTbl)
		}
	}
	if tbl, ok := CountryEthnicityWeights(code); ok && len(tbl) > 0 {
		return drawWeightAlias(rng, tbl)
	}
	return "anglo_euro_american"
}

// SampleNonMixedBirthEthnicity samples a concrete non-"mixed_draw" EthnicityID, optionally excluding one ID for mixed pairs.
func SampleNonMixedBirthEthnicity(countryISO3, cityDefID string, excludeID string, rng *kernel.RNG) string {
	code := strings.ToUpper(strings.TrimSpace(countryISO3))
	tbl, ok := CityEthnicityWeights(cityDefID)
	if !ok || len(tbl) == 0 {
		tbl, _ = CountryEthnicityWeights(code)
	}
	filtered := make([]EthnicityWeight, 0, len(tbl))
	for _, w := range tbl {
		if w.EthnicityID == "mixed_draw" || (excludeID != "" && w.EthnicityID == excludeID) {
			continue
		}
		filtered = append(filtered, w)
	}
	if len(filtered) == 0 {
		if excludeID != "" {
			return excludeID
		}
		return SampleBirthEthnicity(code, cityDefID, false, rng)
	}
	return drawWeightAlias(rng, filtered)
}

// TopCountryEthnicities returns up to limit distinct non-mixed EthnicitySpecs sorted by national census weight for UI pickers.
func TopCountryEthnicities(iso3 string, limit int) []EthnicitySpec {
	tbl, ok := CountryEthnicityWeights(iso3)
	if !ok || len(tbl) == 0 {
		return nil
	}
	var out []EthnicitySpec
	for _, w := range tbl {
		if w.EthnicityID == "mixed_draw" {
			continue
		}
		if spec, has := LookupEthnicity(w.EthnicityID); has {
			out = append(out, spec)
			if limit > 0 && len(out) >= limit {
				break
			}
		}
	}
	return out
}
