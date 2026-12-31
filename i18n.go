package main

// The interface speaks every language the app translates. Arabic and English texts
// sit in the code (see tr); eight more are here, keyed by the English text,
// and the five added in 1.1 are in i18n_more.go.

var i18nOrder = map[string]int{"fr": 0, "es": 1, "ru": 2, "ja": 3, "tr": 4, "zh": 5, "hi": 6, "ur": 7}

func text(lang, ar, en string) string {
	switch lang {
	case "ar":
		return ar
	case "en":
		return en
	}
	if t, ok := i18n[en]; ok {
		if i, ok := i18nOrder[lang]; ok {
			return t[i]
		}
	}
	if i, ok := moreOrder[lang]; ok && i18nMore[en][i] != "" {
		return i18nMore[en][i]
	}
	return en
}

// langFromID maps a Windows language ID to one of the app's languages, or English.
func langFromID(id uint16) string {
	switch id & 0x3FF {
	case 0x01:
		return "ar"
	case 0x0C:
		return "fr"
	case 0x0A:
		return "es"
	case 0x19:
		return "ru"
	case 0x11:
		return "ja"
	case 0x1F:
		return "tr"
	case 0x04:
		return "zh"
	case 0x39:
		return "hi"
	case 0x20:
		return "ur"
	case 0x12:
		return "ko"
	case 0x07:
		return "de"
	case 0x16:
		return "pt"
	case 0x21:
		return "id"
	case 0x29:
		return "fa"
	}
	return "en"
}

// brand is the app's own name: Saudi Arabic for "what does it mean?".
func brand(lang string) string {
	if lang == "ar" {
		return "وش يعني؟"
	}
	return "Wesh Yani"
}

func tagline(lang string) string { return text(lang, "ظلل وترجم", "Highlight and Translate") }

// appTitle is the full name in the Windows display language; English for any other language.
func appTitle(id uint16) string {
	l := langFromID(id)
	if l == "ar" {
		return brand(l) + " " + tagline(l) // the question mark already separates them
	}
	return brand(l) + ": " + tagline(l)
}

var i18n = map[string][8]string{
	"Highlight and Translate": {"Sélectionnez et traduisez", "Selecciona y traduce", "Выдели и переведи", "選択して翻訳", "Seç ve çevir", "选中即译", "चुनें और अनुवाद करें", "منتخب کریں اور ترجمہ کریں"},
	"Choose your language":    {"Choisissez votre langue", "Elige tu idioma", "Выберите язык", "言語を選んでください", "Dilinizi seçin", "请选择语言", "अपनी भाषा चुनें", "اپنی زبان منتخب کریں"},

	"Before you start": {"Avant de commencer", "Antes de empezar", "Прежде чем начать", "ご利用の前に", "Başlamadan önce", "使用前须知", "शुरू करने से पहले", "شروع کرنے سے پہلے"},
	"Translations are automatic and can be wrong.":                                                                                              {"Les traductions sont automatiques et peuvent être erronées.", "Las traducciones son automáticas y pueden contener errores.", "Перевод выполняется автоматически и может содержать ошибки.", "翻訳は自動で行われ、誤りが含まれる場合があります。", "Çeviriler otomatiktir ve hatalı olabilir.", "翻译由机器自动完成，可能有误。", "अनुवाद अपने आप होता है और ग़लत हो सकता है।", "ترجمہ خودکار ہے اور غلط ہو سکتا ہے۔"},
	"Exchange rates are approximate and may differ from your bank's.":                                                                           {"Les taux de change sont approximatifs et peuvent différer de ceux de votre banque.", "Los tipos de cambio son aproximados y pueden diferir de los de tu banco.", "Курсы валют приблизительные и могут отличаться от курса вашего банка.", "為替レートは目安であり、銀行のレートと異なる場合があります。", "Döviz kurları yaklaşıktır ve bankanızınkinden farklı olabilir.", "汇率仅供参考，可能与银行汇率不同。", "मुद्रा दरें अनुमानित हैं और आपके बैंक की दरों से अलग हो सकती हैं।", "کرنسی کے نرخ تخمینی ہیں اور آپ کے بینک کے نرخ سے مختلف ہو سکتے ہیں۔"},
	"Do not rely on the app for important decisions, such as legal, medical or financial ones.":                                                 {"Ne vous fiez pas à l'application pour des décisions importantes, par exemple juridiques, médicales ou financières.", "No confíes en la aplicación para decisiones importantes, como las legales, médicas o financieras.", "Не полагайтесь на приложение при принятии важных решений, например юридических, медицинских или финансовых.", "法律、医療、金銭に関わるような重要な判断では、このアプリに頼らないでください。", "Hukuki, tıbbi veya mali kararlar gibi önemli kararlarda uygulamaya güvenmeyin.", "请勿依赖本应用作出重要决定，例如法律、医疗或财务方面的决定。", "क़ानूनी, चिकित्सा या वित्तीय जैसे अहम फ़ैसलों के लिए इस ऐप पर निर्भर न रहें।", "قانونی، طبی یا مالی جیسے اہم فیصلوں کے لیے اس ایپ پر انحصار نہ کریں۔"},
	"The app is free and provided as is, without any warranty. We accept no responsibility for any error or damage that results from using it.": {"L'application est gratuite et fournie telle quelle, sans aucune garantie. Nous déclinons toute responsabilité en cas d'erreur ou de dommage résultant de son utilisation.", "La aplicación es gratuita y se ofrece tal cual, sin ninguna garantía. No asumimos ninguna responsabilidad por errores o daños derivados de su uso.", "Приложение бесплатное и предоставляется «как есть», без каких-либо гарантий. Мы не несём ответственности за ошибки или ущерб, возникшие в результате его использования.", "本アプリは無料で、いかなる保証もなく現状のまま提供されます。使用によって生じた誤りや損害について、当方は一切責任を負いません。", "Uygulama ücretsizdir ve hiçbir garanti olmadan olduğu gibi sunulur. Kullanımından doğan hata veya zararlardan sorumluluk kabul etmiyoruz.", "本应用免费，按现状提供，不附带任何保证。对于因使用本应用而产生的任何错误或损失，我们概不负责。", "यह ऐप मुफ़्त है और जैसा है वैसा ही, बिना किसी वारंटी के दिया जाता है। इसके इस्तेमाल से हुई किसी भी ग़लती या नुक़सान की ज़िम्मेदारी हम नहीं लेते।", "یہ ایپ مفت ہے اور جیسی ہے ویسی ہی، بغیر کسی ضمانت کے فراہم کی جاتی ہے۔ اس کے استعمال سے ہونے والی کسی بھی غلطی یا نقصان کی ذمہ داری ہم قبول نہیں کرتے۔"},
	"I have read this and I agree": {"J'ai lu et j'accepte", "He leído esto y estoy de acuerdo", "Я прочитал(а) это и согласен(на)", "上記を読み、同意します", "Bunu okudum ve kabul ediyorum", "我已阅读并同意", "मैंने इसे पढ़ लिया है और मैं सहमत हूँ", "میں نے یہ پڑھ لیا ہے اور میں متفق ہوں"},
	"Back":                         {"Retour", "Atrás", "Назад", "戻る", "Geri", "返回", "पीछे", "واپس"},
	"Continue":                     {"Continuer", "Continuar", "Продолжить", "続ける", "Devam", "继续", "जारी रखें", "جاری رکھیں"},

	"Report an inappropriate translation": {"Signaler une traduction inappropriée", "Denunciar una traducción inapropiada", "Сообщить о недопустимом переводе", "不適切な翻訳を報告", "Uygunsuz çeviriyi bildir", "举报不当翻译", "अनुचित अनुवाद की शिकायत करें", "نامناسب ترجمے کی اطلاع دیں"},
	"Settings":                            {"Paramètres", "Ajustes", "Настройки", "設定", "Ayarlar", "设置", "सेटिंग्स", "ترتیبات"},
	"Translate into":                      {"Traduire en", "Traducir al", "Переводить на", "翻訳先", "Çeviri dili", "翻译成", "इसमें अनुवाद करें", "ترجمے کی زبان"},
	"Convert money to":                    {"Convertir en", "Convertir a", "Валюта", "通貨の換算先", "Para birimi", "货币换算成", "मुद्रा बदलें", "کرنسی بدلیں"},
	"Translation version":                 {"Version", "Versión", "Версия перевода", "翻訳モデル", "Çeviri sürümü", "翻译版本", "अनुवाद संस्करण", "ترجمے کا ورژن"},
	"Standard, 2.5 GB":                    {"Standard, 2,5 Go", "Estándar, 2,5 GB", "Обычная, 2,5 ГБ", "標準、2.5 GB", "Standart, 2,5 GB", "标准版，2.5 GB", "सामान्य, 2.5 GB", "عام، 2.5 GB"},
	"Show the translation as soon as I highlight text": {"Traduire dès que je sélectionne un texte", "Traducir en cuanto selecciono un texto", "Переводить сразу при выделении текста", "テキストを選択したらすぐ翻訳を表示", "Metni seçer seçmez çeviriyi göster", "选中文字后立即显示翻译", "टेक्स्ट चुनते ही अनुवाद दिखाएँ", "متن منتخب کرتے ہی ترجمہ دکھائیں"},
	"Start with Windows":                         {"Démarrer avec Windows", "Iniciar con Windows", "Запускать вместе с Windows", "Windows と同時に起動", "Windows ile başlat", "随 Windows 启动", "Windows के साथ शुरू करें", "ونڈوز کے ساتھ شروع کریں"},
	"Ctrl+Alt+T translates any highlighted text": {"Ctrl+Alt+T traduit tout texte sélectionné", "Ctrl+Alt+T traduce cualquier texto seleccionado", "Ctrl+Alt+T переводит выделенный текст", "Ctrl+Alt+T で選択テキストを翻訳", "Ctrl+Alt+T seçili metni çevirir", "按 Ctrl+Alt+T 翻译选中的文字", "Ctrl+Alt+T चुने हुए टेक्स्ट का अनुवाद करता है", "منتخب متن کے ترجمے کے لیے Ctrl+Alt+T دبائیں"},
	"Ctrl+Alt+T is taken by another program":     {"Ctrl+Alt+T est utilisé par un autre programme", "Otro programa ya usa Ctrl+Alt+T", "Ctrl+Alt+T занято другой программой", "Ctrl+Alt+T は他のアプリが使用中です", "Ctrl+Alt+T başka bir programda kullanılıyor", "Ctrl+Alt+T 已被其他程序占用", "Ctrl+Alt+T कोई दूसरा प्रोग्राम इस्तेमाल कर रहा है", "Ctrl+Alt+T کوئی دوسرا پروگرام استعمال کر رہا ہے"},
	"Font size":                                  {"Taille du texte", "Tamaño de letra", "Размер шрифта", "文字サイズ", "Yazı boyutu", "字号", "फ़ॉन्ट आकार", "فونٹ کا سائز"},
	"Background…":                                {"Fond…", "Fondo…", "Фон…", "背景色…", "Arka plan…", "背景颜色…", "पृष्ठभूमि…", "پس منظر…"},
	"About and contact":                          {"À propos et contact", "Info y contacto", "Инфо и контакты", "情報・お問い合わせ", "Hakkında ve iletişim", "关于与联系", "परिचय और संपर्क", "تعارف اور رابطہ"},
	"Your opinion matters to us":                 {"Votre avis compte pour nous", "Tu opinión nos importa", "Нам важно ваше мнение", "ご意見をお聞かせください", "Görüşünüz bizim için önemli", "您的意见对我们很重要", "आपकी राय हमारे लिए अहम है", "آپ کی رائے ہمارے لیے اہم ہے"},
	"Thank you for updating to version %s.":      {"Merci d'avoir installé la version %s.", "Gracias por actualizar a la versión %s.", "Спасибо, что обновились до версии %s.", "バージョン %s に更新していただき、ありがとうございます。", "%s sürümüne güncellediğiniz için teşekkür ederiz.", "感谢您更新到 %s 版本。", "संस्करण %s में अपडेट करने के लिए धन्यवाद।", "ورژن %s پر اپ ڈیٹ کرنے کا شکریہ۔"},
	"Contact us":                                 {"Nous contacter", "Contacto", "Связаться с нами", "お問い合わせ", "Bize ulaşın", "联系我们", "संपर्क करें", "رابطہ کریں"},
	"Close":                                      {"Fermer", "Cerrar", "Закрыть", "閉じる", "Kapat", "关闭", "बंद करें", "بند کریں"},
	"Check for updates":                          {"Mises à jour", "Actualizar", "Обновления", "更新を確認", "Güncelleme", "检查更新", "अपडेट जाँचें", "اپ ڈیٹ دیکھیں"},
	"Save":                                       {"Enregistrer", "Guardar", "Сохранить", "保存", "Kaydet", "保存", "सहेजें", "محفوظ کریں"},

	"\r\nRunning %d%% on the graphics card": {"\r\nCarte graphique : %d%%", "\r\nTarjeta gráfica: %d%%", "\r\nНа видеокарте: %d%%", "\r\nグラフィックカード使用率 %d%%", "\r\nEkran kartında: %d%%", "\r\n在显卡上运行：%d%%", "\r\nग्राफ़िक्स कार्ड पर: %d%%", "\r\nگرافکس کارڈ پر: %d%%"},
	"Downloading…":                          {"Téléchargement…", "Descargando…", "Загрузка…", "ダウンロード中…", "İndiriliyor…", "正在下载…", "डाउनलोड हो रहा है…", "ڈاؤن لوڈ ہو رہا ہے…"},
	"The translation still has to be downloaded to this PC. Only once, then it works offline.": {
		"Il reste à télécharger la traduction. Une seule fois, puis tout marche hors ligne.", "Falta descargar la traducción. Solo una vez; después funciona sin internet.", "Осталось скачать перевод. Только один раз, потом работает без интернета.", "翻訳データのダウンロードが必要です。一度だけで、その後はオフラインで使えます。", "Çevirinin indirilmesi gerekiyor. Yalnızca bir kez, sonra internetsiz çalışır.", "还需要下载翻译模型。只需一次，之后可离线使用。", "अनुवाद डाउनलोड करना बाकी है। सिर्फ़ एक बार, फिर यह बिना इंटरनेट चलेगा।", "ترجمہ ڈاؤن لوڈ کرنا باقی ہے۔ صرف ایک بار، پھر یہ انٹرنیٹ کے بغیر چلے گا۔"},
	"Download (%s GB)":                       {"Télécharger (%s Go)", "Descargar (%s GB)", "Скачать (%s ГБ)", "ダウンロード (%s GB)", "İndir (%s GB)", "下载（%s GB）", "डाउनलोड करें (%s GB)", "ڈاؤن لوڈ کریں (%s GB)"},
	"The engine is starting, a few seconds…": {"Le moteur démarre, quelques secondes…", "El motor se está iniciando, unos segundos…", "Движок запускается, пара секунд…", "エンジンを起動中です。数秒お待ちください…", "Motor başlatılıyor, birkaç saniye…", "引擎正在启动，请稍候几秒…", "इंजन शुरू हो रहा है, कुछ सेकंड…", "انجن شروع ہو رہا ہے، چند سیکنڈ…"},
	"One moment…":                            {"Un instant…", "Un momento…", "Минутку…", "少々お待ちください…", "Bir dakika…", "请稍候…", "एक पल…", "ایک لمحہ…"},
	"Ready. There is a better version for your PC: more accurate, and totally free.": {"Prêt. Une meilleure version existe pour votre PC : plus précise et entièrement gratuite.", "Listo. Hay una versión mejor para tu PC: más precisa y totalmente gratis.", "Готово. Для вашего ПК есть версия лучше: точнее и совершенно бесплатно.", "準備完了。このPCではより高精度なバージョンが使えます。完全無料です。", "Hazır. Bilgisayarınız için daha iyi bir sürüm var: daha doğru ve tamamen ücretsiz.", "已就绪。您的电脑可使用更好的版本：更准确，完全免费。", "तैयार। आपके PC के लिए बेहतर संस्करण है: ज़्यादा सटीक और पूरी तरह मुफ़्त।", "تیار۔ آپ کے پی سی کے لیے بہتر ورژن موجود ہے: زیادہ درست اور بالکل مفت۔"},
	"Free upgrade (7.3 GB)":                                  {"Mise à niveau gratuite (7,3 Go)", "Mejora gratis (7,3 GB)", "Улучшить бесплатно (7,3 ГБ)", "無料アップグレード (7.3 GB)", "Ücretsiz yükselt (7,3 GB)", "免费升级（7.3 GB）", "मुफ़्त अपग्रेड (7.3 GB)", "مفت اپ گریڈ (7.3 GB)"},
	"Starting the download…":                                 {"Début du téléchargement…", "Iniciando la descarga…", "Начинаем загрузку…", "ダウンロードを開始しています…", "İndirme başlıyor…", "开始下载…", "डाउनलोड शुरू हो रहा है…", "ڈاؤن لوڈ شروع ہو رہا ہے…"},
	"%s: %.2f of %.2f GB (%d%%). You can close this window.": {"%s : %.2f sur %.2f Go (%d%%). Vous pouvez fermer cette fenêtre.", "%s: %.2f de %.2f GB (%d%%). Puedes cerrar esta ventana.", "%s: %.2f из %.2f ГБ (%d%%). Это окно можно закрыть.", "%s: %.2f / %.2f GB (%d%%)。この画面は閉じてもかまいません。", "%s: %.2f / %.2f GB (%d%%). Bu pencereyi kapatabilirsiniz.", "%s：%.2f / %.2f GB（%d%%）。可以关闭此窗口。", "%s: %.2f / %.2f GB (%d%%)। आप यह विंडो बंद कर सकते हैं।", "%s: %.2f / %.2f GB (%d%%)۔ آپ یہ ونڈو بند کر سکتے ہیں۔"},
	"Engine":           {"Moteur", "Motor", "Движок", "エンジン", "Motor", "引擎", "इंजन", "انجن"},
	"Translation data": {"Traduction", "Traducción", "Перевод", "翻訳データ", "Çeviri", "翻译模型", "अनुवाद", "ترجمہ"},
	"The download stopped. Press the button again and it continues from there.": {"Le téléchargement s'est arrêté. Appuyez à nouveau sur le bouton pour reprendre.", "La descarga se detuvo. Pulsa otra vez el botón y seguirá desde ahí.", "Загрузка остановилась. Нажмите кнопку ещё раз, и она продолжится.", "ダウンロードが止まりました。もう一度ボタンを押すと続きから再開します。", "İndirme durdu. Düğmeye tekrar basın, kaldığı yerden devam eder.", "下载已中断。再次点击按钮即可继续。", "डाउनलोड रुक गया। बटन फिर दबाएँ, यह वहीं से जारी रहेगा।", "ڈاؤن لوڈ رک گیا۔ بٹن دوبارہ دبائیں، یہ وہیں سے جاری رہے گا۔"},
	"\n\nShow the full licence texts?":                                          {"\n\nAfficher les licences complètes ?", "\n\n¿Mostrar las licencias completas?", "\n\nПоказать полные тексты лицензий?", "\n\nライセンス全文を表示しますか？", "\n\nLisans metinlerinin tamamı gösterilsin mi?", "\n\n要查看完整的许可文本吗？", "\n\nक्या पूरे लाइसेंस दिखाएँ?", "\n\nکیا مکمل لائسنس دکھائیں؟"},
	"All translation happens on this PC. Your text never leaves it.":            {"Toute la traduction se fait sur ce PC. Votre texte n'en sort jamais.", "Toda la traducción se hace en este PC. Tu texto nunca sale de él.", "Весь перевод выполняется на этом ПК. Ваш текст его не покидает.", "翻訳はすべてこのPC上で行われ、テキストが外部に送られることはありません。", "Tüm çeviri bu bilgisayarda yapılır. Metniniz dışarı çıkmaz.", "所有翻译都在本机完成，您的文字不会外传。", "सारा अनुवाद इसी PC पर होता है। आपका टेक्स्ट बाहर नहीं जाता।", "سارا ترجمہ اسی پی سی پر ہوتا ہے۔ آپ کا متن باہر نہیں جاتا۔"},
	"Strong PC (%s): it can run the better version":                             {"PC puissant (%s) : la meilleure version convient", "PC potente (%s): puede con la versión mejor", "Мощный ПК (%s): подойдёт лучшая версия", "高性能PC (%s)：高精度版が使えます", "Güçlü PC (%s): daha iyi sürüm çalışır", "性能强（%s）：可使用增强版", "दमदार PC (%s): बेहतर संस्करण चलेगा", "طاقتور پی سی (%s)، بہتر ورژن چلے گا"},
	"Weak PC (%s): use Standard, it will be slow":                               {"PC modeste (%s) : Standard, ce sera lent", "PC modesto (%s): Estándar, irá lento", "Слабый ПК (%s): обычная, будет медленно", "低性能PC (%s)：標準版、動作は遅めです", "Zayıf PC (%s): Standart, yavaş çalışır", "性能较弱（%s）：请用标准版，会较慢", "कमज़ोर PC (%s): सामान्य चुनें, धीमा चलेगा", "کمزور پی سی (%s)، عام ورژن، سست چلے گا"},
	"Your PC (%s): Standard is recommended":                                     {"Votre PC (%s) : Standard conseillée", "Tu PC (%s): se recomienda Estándar", "Ваш ПК (%s): советуем обычную", "このPC (%s)：標準版がおすすめ", "Bilgisayarınız (%s): Standart önerilir", "您的电脑（%s）：推荐标准版", "आपका PC (%s): सामान्य सही रहेगा", "آپ کا پی سی (%s)، عام ورژن مناسب ہے"},

	"Nothing to translate here":                                           {"Rien à traduire ici", "No hay nada que traducir", "Здесь нечего переводить", "翻訳する内容がありません", "Çevrilecek bir şey yok", "没有需要翻译的内容", "यहाँ अनुवाद के लिए कुछ नहीं है", "یہاں ترجمے کے لیے کچھ نہیں"},
	"Long text: only the first 2,000 characters are translated":           {"Texte long : seuls les 2 000 premiers caractères sont traduits", "Texto largo: solo se traducen los primeros 2000 caracteres", "Длинный текст: переведены только первые 2000 знаков", "長文のため、最初の2,000文字だけを翻訳しました", "Uzun metin: yalnızca ilk 2.000 karakter çevrildi", "文字较长，仅翻译前 2000 个字符", "लंबा टेक्स्ट: सिर्फ़ पहले 2,000 अक्षरों का अनुवाद हुआ", "طویل متن: صرف پہلے 2,000 حروف کا ترجمہ ہوا"},
	"The translation is not downloaded yet. Open Settings":                {"La traduction n'est pas encore téléchargée. Ouvrez les paramètres", "La traducción aún no está descargada. Abre Ajustes", "Перевод ещё не скачан. Откройте настройки", "翻訳データが未ダウンロードです。設定を開いてください", "Çeviri henüz indirilmedi. Ayarlar'ı açın", "翻译模型尚未下载，请打开设置", "अनुवाद अभी डाउनलोड नहीं हुआ। सेटिंग्स खोलें", "ترجمہ ابھی ڈاؤن لوڈ نہیں ہوا۔ ترتیبات کھولیں"},
	"The translation took too long. Try a shorter text":                   {"La traduction a pris trop de temps. Essayez un texte plus court", "La traducción tardó demasiado. Prueba con un texto más corto", "Перевод занял слишком много времени. Попробуйте текст короче", "時間がかかりすぎました。短いテキストで試してください", "Çeviri çok uzun sürdü. Daha kısa bir metin deneyin", "翻译耗时过长，请尝试较短的文字", "अनुवाद में बहुत समय लगा। छोटा टेक्स्ट आज़माएँ", "ترجمے میں بہت وقت لگا۔ چھوٹا متن آزمائیں"},
	"No answer from the translation engine. Check its status in Settings": {"Le moteur de traduction ne répond pas. Vérifiez son état dans les paramètres", "El motor de traducción no responde. Mira su estado en Ajustes", "Движок перевода не отвечает. Проверьте его состояние в настройках", "翻訳エンジンが応答しません。設定で状態を確認してください", "Çeviri motoru yanıt vermiyor. Durumunu Ayarlar'dan kontrol edin", "翻译引擎没有响应，请在设置中查看状态", "अनुवाद इंजन जवाब नहीं दे रहा। सेटिंग्स में उसकी स्थिति देखें", "ترجمے کا انجن جواب نہیں دے رہا۔ ترتیبات میں اس کی حالت دیکھیں"},
	"rate of ":                              {"taux du ", "tipo del ", "курс от ", "レート ", "kur tarihi ", "汇率日期 ", "दर: ", "شرح "},
	"No exchange rates yet: go online once": {"Pas encore de taux : connectez-vous une fois", "Aún no hay tipos de cambio: conéctate una vez", "Курсов пока нет: один раз подключитесь к интернету", "為替レート未取得です。一度ネットに接続してください", "Henüz kur yok: bir kez internete bağlanın", "尚无汇率，请联网一次", "अभी विनिमय दर नहीं है: एक बार इंटरनेट से जुड़ें", "ابھی شرح تبادلہ نہیں: ایک بار انٹرنیٹ سے جڑیں"},
	": a new version is ready":              {" : nouvelle version disponible", ": hay una versión nueva", ": есть новая версия", ": 新しいバージョンがあります", ": yeni sürüm hazır", "：有新版本", ": नया संस्करण उपलब्ध है", ": نیا ورژن دستیاب ہے"},
	"Get the new version ":                  {"Obtenir la nouvelle version ", "Obtener la versión nueva ", "Скачать новую версию ", "新しいバージョンを入手 ", "Yeni sürümü al ", "获取新版本 ", "नया संस्करण लें ", "نیا ورژن حاصل کریں "},
	"Currency":                              {"Devise", "Moneda", "Валюта", "通貨", "Para birimi", "货币", "मुद्रा", "کرنسی"},
	"Pause":                                 {"Pause", "Pausar", "Пауза", "一時停止", "Duraklat", "暂停", "रोकें", "توقف کریں"},
	"Exit":                                  {"Quitter", "Salir", "Выход", "終了", "Çıkış", "退出", "बाहर निकलें", "بند کریں"},
	"Your version: ":                        {"Votre version : ", "Tu versión: ", "Ваша версия: ", "現在のバージョン: ", "Sürümünüz: ", "当前版本：", "आपका संस्करण: ", "آپ کا ورژن: "},
	"There is a new version ":               {"Une nouvelle version est disponible : ", "Hay una versión nueva: ", "Есть новая версия ", "新しいバージョンがあります: ", "Yeni bir sürüm var: ", "有新版本 ", "नया संस्करण उपलब्ध है: ", "نیا ورژن دستیاب ہے: "},
	"\nDownload it now?":                    {"\nLa télécharger maintenant ?", "\n¿Descargarla ahora?", "\nСкачать сейчас?", "\n今すぐダウンロードしますか？", "\nŞimdi indirilsin mi?", "\n现在下载吗？", "\nक्या अभी डाउनलोड करें?", "\nابھی ڈاؤن لوڈ کریں؟"},
	"The update page is not open yet.":      {"La page des mises à jour n'est pas encore ouverte.", "La página de actualizaciones aún no está abierta.", "Страница обновлений ещё не открыта.", "更新ページはまだ公開されていません。", "Güncelleme sayfası henüz açılmadı.", "更新页面尚未开放。", "अपडेट पेज अभी शुरू नहीं हुआ है।", "اپ ڈیٹ کا صفحہ ابھی نہیں کھلا۔"},
	"Could not check. Check your connection and try again.": {"Vérification impossible. Vérifiez votre connexion et réessayez.", "No se pudo comprobar. Revisa tu conexión e inténtalo de nuevo.", "Не удалось проверить. Проверьте подключение и попробуйте ещё раз.", "確認できませんでした。接続を確かめて、もう一度お試しください。", "Kontrol edilemedi. Bağlantınızı kontrol edip tekrar deneyin.", "无法检查。请检查网络后重试。", "जाँच नहीं हो सकी। कनेक्शन देखकर फिर कोशिश करें।", "چیک نہیں ہو سکا۔ کنکشن دیکھ کر دوبارہ کوشش کریں۔"},
	"You have the latest version.":                          {"Vous avez la dernière version.", "Tienes la última versión.", "У вас последняя версия.", "最新版です。", "En son sürümü kullanıyorsunuz.", "您使用的是最新版本。", "आपके पास नवीनतम संस्करण है।", "آپ کے پاس تازہ ترین ورژن ہے۔"},

	"Copy":                  {"Copier", "Copiar", "Копировать", "コピー", "Kopyala", "复制", "कॉपी करें", "کاپی کریں"},
	"Support the developer": {"Soutenir le développeur", "Apoyar al desarrollador", "Поддержать разработчика", "開発者を応援する", "Geliştiriciyi destekle", "支持开发者", "डेवलपर का सहयोग करें", "ڈیولپر کے ساتھ تعاون کریں"},
	"Support is optional, and nobody expects it from you.":                  {"Le soutien est facultatif, rien ne vous y oblige.", "El apoyo es opcional, no tienes ninguna obligación.", "Поддержка добровольна, от вас её никто не требует.", "応援は任意です。必要はありません。", "Destek isteğe bağlıdır, sizden beklenmez.", "支持纯属自愿，并不要求您这样做。", "सहयोग वैकल्पिक है, यह आपसे ज़रूरी नहीं है।", "تعاون اختیاری ہے، آپ پر لازم نہیں۔"},
	"It gives you no extra features. The app is totally free for everyone.": {"Il ne donne aucune fonction en plus. L'application est entièrement gratuite pour tous.", "No te da ninguna función extra. La aplicación es totalmente gratis para todos.", "Она не даёт дополнительных функций. Приложение полностью бесплатно для всех.", "応援しても機能は増えません。アプリは誰でも完全無料です。", "Size ek özellik kazandırmaz. Uygulama herkes için tamamen ücretsizdir.", "支持不会带来额外功能。应用对所有人完全免费。", "इससे कोई अतिरिक्त सुविधा नहीं मिलती। ऐप सबके लिए पूरी तरह मुफ़्त है।", "اس سے کوئی اضافی سہولت نہیں ملتی۔ ایپ سب کے لیے بالکل مفت ہے۔"},
	"Your prayers and good wishes for me are enough.":                       {"Vos prières et vos vœux de réussite me suffisent.", "Con tus oraciones y buenos deseos me basta.", "Мне достаточно ваших молитв и добрых пожеланий.", "皆さまの祈りと応援の気持ちだけで十分です。", "Dualarınız ve iyi dilekleriniz bana yeter.", "有您的祈祷和祝福就足够了。", "आपकी दुआएँ और शुभकामनाएँ ही मेरे लिए काफ़ी हैं।", "آپ کی دعائیں اور نیک تمنائیں میرے لیے کافی ہیں۔"},
	"Copied": {"Copié", "Copiado", "Скопировано", "コピーしました", "Kopyalandı", "已复制", "कॉपी हो गया", "کاپی ہو گیا"},
	"You would have to download it again (%s GB) to use it.\nAre you sure you want to delete it?": {"Pour l'utiliser, il faudra la télécharger à nouveau (%s Go).\nVoulez-vous vraiment la supprimer ?", "Para usarla tendrías que descargarla otra vez (%s GB).\n¿Seguro que quieres eliminarla?", "Чтобы пользоваться ею, придётся скачать её снова (%s ГБ).\nТочно удалить?", "使うには再ダウンロード (%s GB) が必要になります。\n本当に削除しますか？", "Kullanmak için yeniden indirmeniz gerekir (%s GB).\nSilmek istediğinizden emin misiniz?", "再次使用时需要重新下载（%s GB）。\n确定要删除吗？", "इस्तेमाल के लिए इसे फिर से डाउनलोड करना होगा (%s GB)।\nक्या वाकई हटाना है?", "استعمال کے لیے اسے دوبارہ ڈاؤن لوڈ کرنا ہوگا (%s GB)۔\nکیا واقعی حذف کرنا ہے؟"},

	"Moroccan dirham": {"dirham marocain", "dírham marroquí", "марокканский дирхам", "モロッコ・ディルハム", "Fas dirhemi", "摩洛哥迪拉姆", "मोरक्को दिरहम", "مراکشی درہم"},
	"Algerian dinar":  {"dinar algérien", "dinar argelino", "алжирский динар", "アルジェリア・ディナール", "Cezayir dinarı", "阿尔及利亚第纳尔", "अल्जीरियाई दिनार", "الجزائری دینار"},
	"Tunisian dinar":  {"dinar tunisien", "dinar tunecino", "тунисский динар", "チュニジア・ディナール", "Tunus dinarı", "突尼斯第纳尔", "ट्यूनीशियाई दिनार", "تیونسی دینار"},
	"Iraqi dinar":     {"dinar irakien", "dinar iraquí", "иракский динар", "イラク・ディナール", "Irak dinarı", "伊拉克第纳尔", "इराक़ी दिनार", "عراقی دینار"},
	"Lebanese pound":  {"livre libanaise", "libra libanesa", "ливанский фунт", "レバノン・ポンド", "Lübnan lirası", "黎巴嫩镑", "लेबनानी पाउंड", "لبنانی پاؤنڈ"},
	"Saudi riyal":     {"riyal saoudien", "riyal saudí", "саудовский риял", "サウジ・リヤル", "Suudi riyali", "沙特里亚尔", "सऊदी रियाल", "سعودی ریال"},
	"US dollar":       {"dollar américain", "dólar estadounidense", "доллар США", "米ドル", "ABD doları", "美元", "अमेरिकी डॉलर", "امریکی ڈالر"},
	"Euro":            {"euro", "euro", "евро", "ユーロ", "euro", "欧元", "यूरो", "یورو"},
	"British pound":   {"livre sterling", "libra esterlina", "фунт стерлингов", "英ポンド", "İngiliz sterlini", "英镑", "ब्रिटिश पाउंड", "برطانوی پاؤنڈ"},
	"UAE dirham":      {"dirham des Émirats", "dírham de los EAU", "дирхам ОАЭ", "UAEディルハム", "BAE dirhemi", "阿联酋迪拉姆", "यूएई दिरहम", "اماراتی درہم"},
	"Kuwaiti dinar":   {"dinar koweïtien", "dinar kuwaití", "кувейтский динар", "クウェート・ディナール", "Kuveyt dinarı", "科威特第纳尔", "कुवैती दिनार", "کویتی دینار"},
	"Qatari riyal":    {"riyal qatari", "riyal catarí", "катарский риал", "カタール・リヤル", "Katar riyali", "卡塔尔里亚尔", "क़तरी रियाल", "قطری ریال"},
	"Bahraini dinar":  {"dinar bahreïni", "dinar bareiní", "бахрейнский динар", "バーレーン・ディナール", "Bahreyn dinarı", "巴林第纳尔", "बहरीनी दिनार", "بحرینی دینار"},
	"Omani rial":      {"rial omanais", "rial omaní", "оманский риал", "オマーン・リアル", "Umman riyali", "阿曼里亚尔", "ओमानी रियाल", "عمانی ریال"},
	"Egyptian pound":  {"livre égyptienne", "libra egipcia", "египетский фунт", "エジプト・ポンド", "Mısır lirası", "埃及镑", "मिस्री पाउंड", "مصری پاؤنڈ"},
	"Jordanian dinar": {"dinar jordanien", "dinar jordano", "иорданский динар", "ヨルダン・ディナール", "Ürdün dinarı", "约旦第纳尔", "जॉर्डनियन दिनार", "اردنی دینار"},
	"Turkish lira":    {"livre turque", "lira turca", "турецкая лира", "トルコリラ", "Türk lirası", "土耳其里拉", "तुर्की लीरा", "ترک لیرا"},
	"Russian ruble":   {"rouble russe", "rublo ruso", "российский рубль", "ロシア・ルーブル", "Rus rublesi", "俄罗斯卢布", "रूसी रूबल", "روسی روبل"},
	"Japanese yen":    {"yen japonais", "yen japonés", "японская иена", "日本円", "Japon yeni", "日元", "जापानी येन", "جاپانی ین"},
	"Chinese yuan":    {"yuan chinois", "yuan chino", "китайский юань", "中国人民元", "Çin yuanı", "人民币", "चीनी युआन", "چینی یوآن"},
	"Korean won":      {"won coréen", "won coreano", "южнокорейская вона", "韓国ウォン", "Kore wonu", "韩元", "कोरियाई वॉन", "کوریائی وون"},
	"Indian rupee":    {"roupie indienne", "rupia india", "индийская рупия", "インド・ルピー", "Hindistan rupisi", "印度卢比", "भारतीय रुपया", "بھارتی روپیہ"},
	"Pakistani rupee": {"roupie pakistanaise", "rupia pakistaní", "пакистанская рупия", "パキスタン・ルピー", "Pakistan rupisi", "巴基斯坦卢比", "पाकिस्तानी रुपया", "پاکستانی روپیہ"},

	// added in 1.2
	"General":                 {"Général", "General", "Общие", "一般", "Genel", "常规", "सामान्य", "عمومی"},
	"History":                 {"Historique", "Historial", "История", "履歴", "Geçmiş", "历史记录", "इतिहास", "ہسٹری"},
	"Appearance":              {"Apparence", "Apariencia", "Оформление", "外観", "Görünüm", "外观", "दिखावट", "ظاہری شکل"},
	"Automatic":               {"Automatique", "Automático", "Авто", "自動", "Otomatik", "自动", "अपने आप", "خودکار"},
	"Light":                   {"Clair", "Claro", "Светлая", "ライト", "Açık", "浅色", "हल्का", "ہلکا"},
	"Dark":                    {"Sombre", "Oscuro", "Тёмная", "ダーク", "Koyu", "深色", "गहरा", "گہرا"},
	"Sunset":                  {"Coucher de soleil", "Atardecer", "Закат", "夕焼け", "Gün batımı", "日落", "सूर्यास्त", "غروبِ آفتاب"},
	"Better, 7.3 GB":          {"Meilleure, 7,3 Go", "Mejor, 7,3 GB", "Лучшая, 7,3 ГБ", "高精度、7.3 GB", "Daha iyi, 7,3 GB", "增强版，7.3 GB", "बेहतर, 7.3 GB", "بہتر، 7.3 GB"},
	"Delete":                  {"Supprimer", "Eliminar", "Удалить", "削除", "Sil", "删除", "हटाएँ", "حذف کریں"},
	"Reset":                   {"Réinitialiser", "Restablecer", "Сбросить", "元に戻す", "Sıfırla", "恢复默认", "रीसेट करें", "پہلے جیسا"},
	"Text…":                   {"Texte…", "Texto…", "Текст…", "文字…", "Yazı…", "文字…", "टेक्स्ट…", "متن…"},
	"Translation box colours": {"Couleurs du cadre", "Colores del cuadro", "Цвета окошка", "翻訳ボックスの色", "Çeviri kutusu renkleri", "翻译框颜色", "अनुवाद बॉक्स के रंग", "ترجمے کے خانے کے رنگ"},
	"The better version needs a strong graphics card and may be slow on your PC.\nContinue anyway?": {"La meilleure version demande une carte graphique puissante et peut être lente sur votre PC.\nContinuer quand même ?", "La versión mejor necesita una tarjeta gráfica potente y puede ir lenta en tu PC.\n¿Continuar de todos modos?", "Лучшей версии нужна мощная видеокарта, и на вашем ПК она может работать медленно.\nВсё равно продолжить?", "高精度版には高性能なグラフィックカードが必要で、このPCでは遅くなる場合があります。\nそれでも続けますか？", "Daha iyi sürüm güçlü bir ekran kartı ister ve bilgisayarınızda yavaş çalışabilir.\nYine de devam edilsin mi?", "增强版需要性能较强的显卡，在您的电脑上可能会比较慢。\n仍要继续吗？", "बेहतर संस्करण के लिए दमदार ग्राफ़िक्स कार्ड चाहिए और यह आपके PC पर धीमा चल सकता है।\nफिर भी जारी रखें?", "بہتر ورژن کے لیے طاقتور گرافکس کارڈ چاہیے اور یہ آپ کے پی سی پر سست چل سکتا ہے۔\nپھر بھی جاری رکھیں؟"},
	"Save history":   {"Garder l'historique", "Guardar historial", "Сохранять историю", "履歴を保存", "Geçmişi kaydet", "保存历史记录", "इतिहास सहेजें", "ہسٹری محفوظ کریں"},
	"History is off": {"L'historique est désactivé", "El historial está desactivado", "История выключена", "履歴はオフです", "Geçmiş kapalı", "历史记录已关闭", "इतिहास बंद है", "ہسٹری بند ہے"},
	"Turn it on to keep your translations and come back to them. They are saved only on this PC.": {"Activez-le pour garder vos traductions et les retrouver. Elles sont enregistrées uniquement sur ce PC.", "Actívalo para guardar tus traducciones y volver a verlas. Se guardan solo en este PC.", "Включите её, чтобы сохранять переводы и возвращаться к ним. Они хранятся только на этом ПК.", "オンにすると翻訳が保存され、後から見返せます。保存先はこのPCだけです。", "Çevirilerinizi saklamak ve sonra tekrar bakmak için açın. Yalnızca bu bilgisayara kaydedilir.", "开启后会保存您的翻译，方便以后查看。内容只保存在本机。", "अपने अनुवाद सहेजने और बाद में देखने के लिए इसे चालू करें। ये सिर्फ़ इसी PC पर सहेजे जाते हैं।", "اپنے ترجمے محفوظ رکھنے اور بعد میں دیکھنے کے لیے اسے آن کریں۔ یہ صرف اسی پی سی پر محفوظ ہوتے ہیں۔"},
	"Saved only on this PC, never sent anywhere":                                                  {"Enregistré uniquement sur ce PC, jamais envoyé ailleurs", "Se guarda solo en este PC y no se envía a ningún sitio", "Хранится только на этом ПК и никуда не отправляется", "このPCだけに保存され、外部には送信されません", "Yalnızca bu bilgisayarda saklanır, hiçbir yere gönderilmez", "只保存在本机，不会发送到任何地方", "सिर्फ़ इसी PC पर सहेजा जाता है, कहीं नहीं भेजा जाता", "صرف اسی پی سی پر محفوظ، کہیں نہیں بھیجا جاتا"},
	"Clear all":    {"Tout effacer", "Borrar todo", "Очистить всё", "すべて消去", "Tümünü sil", "全部清除", "सब मिटाएँ", "سب مٹائیں"},
	"Last 30 days": {"30 derniers jours", "Últimos 30 días", "За 30 дней", "過去30日間", "Son 30 gün", "最近 30 天", "पिछले 30 दिन", "پچھلے 30 دن"},
	"Last 90 days": {"90 derniers jours", "Últimos 90 días", "За 90 дней", "過去90日間", "Son 90 gün", "最近 90 天", "पिछले 90 दिन", "پچھلے 90 دن"},
	"Last year":    {"Dernière année", "Último año", "За год", "過去1年間", "Son 1 yıl", "最近一年", "पिछला एक साल", "پچھلا ایک سال"},
	"All saved translations will be deleted for good.\nAre you sure?": {"Toutes les traductions enregistrées seront définitivement supprimées.\nVoulez-vous continuer ?", "Se borrarán para siempre todas las traducciones guardadas.\n¿Seguro?", "Все сохранённые переводы будут удалены безвозвратно.\nВы уверены?", "保存した翻訳はすべて完全に削除されます。\nよろしいですか？", "Kayıtlı tüm çeviriler kalıcı olarak silinecek.\nEmin misiniz?", "所有已保存的翻译都将被永久删除。\n确定吗？", "सहेजे गए सभी अनुवाद हमेशा के लिए मिट जाएँगे।\nक्या आप पक्का चाहते हैं?", "تمام محفوظ ترجمے ہمیشہ کے لیے مٹ جائیں گے۔\nکیا آپ کو یقین ہے؟"},
	"Today":                                 {"Aujourd'hui", "Hoy", "Сегодня", "今日", "Bugün", "今天", "आज", "آج"},
	"Yesterday":                             {"Hier", "Ayer", "Вчера", "昨日", "Dün", "昨天", "कल", "گزشتہ کل"},
	"Nothing found":                         {"Aucun résultat", "Sin resultados", "Ничего не найдено", "見つかりませんでした", "Sonuç bulunamadı", "没有找到结果", "कुछ नहीं मिला", "کچھ نہیں ملا"},
	"No saved translations yet":             {"Aucune traduction enregistrée pour l'instant", "Aún no hay traducciones guardadas", "Сохранённых переводов пока нет", "保存された翻訳はまだありません", "Henüz kayıtlı çeviri yok", "还没有保存的翻译", "अभी कोई अनुवाद सहेजा नहीं गया", "ابھی کوئی ترجمہ محفوظ نہیں"},
	"Search your translations":              {"Rechercher", "Buscar", "Поиск", "翻訳を検索", "Çevirilerde ara", "搜索翻译", "अनुवाद खोजें", "ترجمے تلاش کریں"},
	"Not downloaded yet":                    {"Pas encore téléchargée", "Aún no descargada", "Ещё не скачана", "未ダウンロード", "Henüz indirilmedi", "尚未下载", "अभी डाउनलोड नहीं हुआ", "ابھی ڈاؤن لوڈ نہیں ہوا"},
	"Ready on this PC, works offline":       {"Prête sur ce PC, hors ligne", "Lista en este PC, sin internet", "Готова, работает без интернета", "準備完了、オフラインで使えます", "Hazır, internetsiz çalışır", "已就绪，可离线使用", "तैयार, बिना इंटरनेट चलता है", "تیار، انٹرنیٹ کے بغیر چلتا ہے"},
	"Where is the nearest café?":            {"Où est le café le plus proche ?", "¿Dónde está la cafetería más cercana?", "Где ближайшее кафе?", "一番近いカフェはどこですか？", "En yakın kafe nerede?", "最近的咖啡馆在哪里？", "सबसे नज़दीकी कैफ़े कहाँ है?", "سب سے قریبی کیفے کہاں ہے؟"},
	"A free app by Mohammad Saeed Alshehri": {"Application gratuite de Mohammad Saeed Alshehri", "Aplicación gratuita de Mohammad Saeed Alshehri", "Бесплатное приложение, автор Mohammad Saeed Alshehri", "Mohammad Saeed Alshehri の無料アプリ", "Mohammad Saeed Alshehri tarafından ücretsiz uygulama", "Mohammad Saeed Alshehri 开发的免费应用", "Mohammad Saeed Alshehri का मुफ़्त ऐप", "محمد سعید الشہری کی مفت ایپ"},
	"Tell us which features you would like and which problems you ran into": {"Dites-nous quelles fonctionnalités vous aimeriez et quels problèmes vous avez rencontrés", "Cuéntanos qué funciones te gustaría tener y qué problemas has encontrado", "Расскажите, каких функций вам не хватает и с какими проблемами вы столкнулись", "欲しい機能や、お困りの問題をお知らせください", "İstediğiniz özellikleri ve karşılaştığınız sorunları bize yazın", "告诉我们您想要的功能和遇到的问题", "हमें बताएँ कि आपको कौन-सी सुविधाएँ चाहिए और किन समस्याओं का सामना हुआ", "ہمیں بتائیں کہ آپ کو کون سی سہولتیں چاہییں اور کن مسائل کا سامنا ہوا"},
	"Privacy":  {"Confidentialité", "Privacidad", "Приватность", "プライバシー", "Gizlilik", "隐私", "गोपनीयता", "رازداری"},
	"Licences": {"Licences", "Licencias", "Лицензии", "ライセンス", "Lisanslar", "许可证", "लाइसेंस", "لائسنس"},
	"Show":     {"Afficher", "Ver", "Показать", "表示", "Göster", "查看", "देखें", "دیکھیں"},
	"Opens my page on Creators in your browser": {"Ouvre ma page Creators dans votre navigateur", "Abre mi página de Creators en tu navegador", "Откроется моя страница Creators в браузере", "ブラウザーで Creators の私のページが開きます", "Tarayıcınızda Creators sayfamı açar", "将在浏览器中打开我的 Creators 页面", "आपके ब्राउज़र में मेरा Creators पेज खुलेगा", "آپ کے براؤزر میں میرا Creators صفحہ کھلے گا"},
	"What's new: settings arranged in pages, light, dark, sunrise and sunset looks, and a history of your translations that you can turn on if you want it.": {"Nouveautés : des paramètres organisés en pages, des thèmes clair, sombre, lever et coucher de soleil, et un historique de vos traductions à activer si vous le souhaitez.", "Novedades: ajustes ordenados en páginas, aspecto claro, oscuro, amanecer y atardecer, y un historial de tus traducciones que puedes activar si quieres.", "Что нового: настройки разложены по страницам, светлая и тёмная темы, «Рассвет» и «Закат», а также история переводов, которую можно включить по желанию.", "新機能：ページごとに整理された設定、ライト・ダーク・朝焼け・夕焼けの外観、そして必要なときにオンにできる翻訳履歴。", "Yenilikler: sayfalara ayrılmış ayarlar, açık, koyu, gün doğumu ve gün batımı görünümleri ve isterseniz açabileceğiniz çeviri geçmişi.", "新功能：分页整理的设置，浅色、深色、日出和日落外观，以及可按需开启的翻译历史记录。", "नया क्या है: पन्नों में बँटी सेटिंग्स, हल्का, गहरा, सूर्योदय और सूर्यास्त रूप, और अनुवादों का इतिहास जिसे आप चाहें तो चालू कर सकते हैं।", "نیا کیا ہے: صفحوں میں ترتیب دی گئی ترتیبات، ہلکی، گہری، طلوع اور غروبِ آفتاب والی شکل، اور ترجموں کی ہسٹری جسے آپ چاہیں تو آن کر سکتے ہیں۔"},
	"Tell us which features you would like and which problems you ran into, so we can work on them in the next updates.":                                     {"Dites-nous quelles fonctionnalités vous aimeriez avoir et quels problèmes vous avez rencontrés, pour que nous y travaillions dans les prochaines mises à jour.", "Cuéntanos qué funciones te gustaría tener y qué problemas has encontrado, para que trabajemos en ello en las próximas actualizaciones.", "Расскажите, каких функций вам не хватает и с какими проблемами вы столкнулись, чтобы мы учли это в следующих обновлениях.", "欲しい機能や、お困りの問題をお知らせください。今後の更新の参考にします。", "Görmek istediğiniz özellikleri ve karşılaştığınız sorunları bize yazın; sonraki güncellemelerde bunlar üzerinde çalışalım.", "请告诉我们您想要的功能和遇到的问题，以便我们在后续更新中改进。", "हमें बताएँ कि आपको कौन-सी सुविधाएँ चाहिए और किन समस्याओं का सामना हुआ, ताकि हम अगले अपडेट में उन पर काम कर सकें।", "ہمیں بتائیں کہ آپ کو کون سی سہولتیں چاہییں اور کن مسائل کا سامنا ہوا، تاکہ ہم اگلے اپ ڈیٹس میں ان پر کام کر سکیں۔"},
	"Support":     {"Soutenir", "Apoyar", "Поддержать", "応援", "Destekle", "支持", "सहयोग", "تعاون کریں"},
	"Translation": {"Traduction", "Traducción", "Перевод", "翻訳", "Çeviri", "翻译", "अनुवाद", "ترجمہ"},
	"Sunrise":     {"Lever du soleil", "Amanecer", "Рассвет", "朝焼け", "Gün doğumu", "日出", "सूर्योदय", "طلوعِ آفتاب"},
}
