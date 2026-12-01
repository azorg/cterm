// File: "keysym.go"

package fyneterm

// keysymRune переводит keysym X11 в символ Unicode.
//
// Нужно для Meta-сочетаний: Fyne отдаёт клавишу по аппаратному коду
// (fyne.Key7 - это "7" и на русской раскладке, где Shift+7 даёт "?"), а
// символ знака знает только раскладка. Поэтому символ берётся у X-сервера
// (XkbKeycodeToKeysym), а эта функция переводит keysym в руну.
//
// Покрыты: ASCII, Latin-1, кириллица (XK_Cyrillic_* - русская,
// украинская, сербская, македонская) и Unicode-keysym (0x01000000+cp).
// Всё прочее - false: вызывающий берёт запасной путь (таблица US
// shiftedSymbols), то есть поведение не хуже прежнего. Так отсекаются
// стрелки/функциональные клавиши (0xffxx), dead keys (0xfexx) и
// национальные раскладки, которых у нас нет в таблице.
func keysymRune(ks uint64) (rune, bool) {
	switch {
	case ks >= 0x20 && ks <= 0x7e:
		return rune(ks), true
	case ks >= 0xa0 && ks <= 0xff:
		return rune(ks), true
	case ks >= 0x1000000 && (ks&0xffffff) <= 0x10ffff:
		return rune(ks & 0xffffff), true
	}
	if r, ok := keysymCyrillic[ks]; ok {
		return r, true
	}
	return 0, false
}

// keysymCyrillic - кириллические keysyms (диапазон 0x06a0..0x06ff).
//
// Источник - X11/keysymdef.h (комментарии "U+XXXX"): сгенерировано из
// системного заголовка, вручную не править. Порядок keysyms не
// алфавитный (0x06c1 - "а", 0x06d1 - "я": коды идут в порядке ЙЦУКЕН),
// поэтому таблица, а не арифметика.
var keysymCyrillic = map[uint64]rune{
	0x6a1: '\u0452', // Serbian_dje
	0x6a2: '\u0453', // Macedonia_gje
	0x6a3: '\u0451', // Cyrillic_io
	0x6a4: '\u0454', // Ukrainian_ie
	0x6a5: '\u0455', // Macedonia_dse
	0x6a6: '\u0456', // Ukrainian_i
	0x6a7: '\u0457', // Ukrainian_yi
	0x6a8: '\u0458', // Cyrillic_je
	0x6a9: '\u0459', // Cyrillic_lje
	0x6aa: '\u045a', // Cyrillic_nje
	0x6ab: '\u045b', // Serbian_tshe
	0x6ac: '\u045c', // Macedonia_kje
	0x6ad: '\u0491', // Ukrainian_ghe_with_upturn
	0x6ae: '\u045e', // Byelorussian_shortu
	0x6af: '\u045f', // Cyrillic_dzhe
	0x6b0: '\u2116', // numerosign
	0x6b1: '\u0402', // Serbian_DJE
	0x6b2: '\u0403', // Macedonia_GJE
	0x6b3: '\u0401', // Cyrillic_IO
	0x6b4: '\u0404', // Ukrainian_IE
	0x6b5: '\u0405', // Macedonia_DSE
	0x6b6: '\u0406', // Ukrainian_I
	0x6b7: '\u0407', // Ukrainian_YI
	0x6b8: '\u0408', // Cyrillic_JE
	0x6b9: '\u0409', // Cyrillic_LJE
	0x6ba: '\u040a', // Cyrillic_NJE
	0x6bb: '\u040b', // Serbian_TSHE
	0x6bc: '\u040c', // Macedonia_KJE
	0x6bd: '\u0490', // Ukrainian_GHE_WITH_UPTURN
	0x6be: '\u040e', // Byelorussian_SHORTU
	0x6bf: '\u040f', // Cyrillic_DZHE
	0x6c0: '\u044e', // Cyrillic_yu
	0x6c1: '\u0430', // Cyrillic_a
	0x6c2: '\u0431', // Cyrillic_be
	0x6c3: '\u0446', // Cyrillic_tse
	0x6c4: '\u0434', // Cyrillic_de
	0x6c5: '\u0435', // Cyrillic_ie
	0x6c6: '\u0444', // Cyrillic_ef
	0x6c7: '\u0433', // Cyrillic_ghe
	0x6c8: '\u0445', // Cyrillic_ha
	0x6c9: '\u0438', // Cyrillic_i
	0x6ca: '\u0439', // Cyrillic_shorti
	0x6cb: '\u043a', // Cyrillic_ka
	0x6cc: '\u043b', // Cyrillic_el
	0x6cd: '\u043c', // Cyrillic_em
	0x6ce: '\u043d', // Cyrillic_en
	0x6cf: '\u043e', // Cyrillic_o
	0x6d0: '\u043f', // Cyrillic_pe
	0x6d1: '\u044f', // Cyrillic_ya
	0x6d2: '\u0440', // Cyrillic_er
	0x6d3: '\u0441', // Cyrillic_es
	0x6d4: '\u0442', // Cyrillic_te
	0x6d5: '\u0443', // Cyrillic_u
	0x6d6: '\u0436', // Cyrillic_zhe
	0x6d7: '\u0432', // Cyrillic_ve
	0x6d8: '\u044c', // Cyrillic_softsign
	0x6d9: '\u044b', // Cyrillic_yeru
	0x6da: '\u0437', // Cyrillic_ze
	0x6db: '\u0448', // Cyrillic_sha
	0x6dc: '\u044d', // Cyrillic_e
	0x6dd: '\u0449', // Cyrillic_shcha
	0x6de: '\u0447', // Cyrillic_che
	0x6df: '\u044a', // Cyrillic_hardsign
	0x6e0: '\u042e', // Cyrillic_YU
	0x6e1: '\u0410', // Cyrillic_A
	0x6e2: '\u0411', // Cyrillic_BE
	0x6e3: '\u0426', // Cyrillic_TSE
	0x6e4: '\u0414', // Cyrillic_DE
	0x6e5: '\u0415', // Cyrillic_IE
	0x6e6: '\u0424', // Cyrillic_EF
	0x6e7: '\u0413', // Cyrillic_GHE
	0x6e8: '\u0425', // Cyrillic_HA
	0x6e9: '\u0418', // Cyrillic_I
	0x6ea: '\u0419', // Cyrillic_SHORTI
	0x6eb: '\u041a', // Cyrillic_KA
	0x6ec: '\u041b', // Cyrillic_EL
	0x6ed: '\u041c', // Cyrillic_EM
	0x6ee: '\u041d', // Cyrillic_EN
	0x6ef: '\u041e', // Cyrillic_O
	0x6f0: '\u041f', // Cyrillic_PE
	0x6f1: '\u042f', // Cyrillic_YA
	0x6f2: '\u0420', // Cyrillic_ER
	0x6f3: '\u0421', // Cyrillic_ES
	0x6f4: '\u0422', // Cyrillic_TE
	0x6f5: '\u0423', // Cyrillic_U
	0x6f6: '\u0416', // Cyrillic_ZHE
	0x6f7: '\u0412', // Cyrillic_VE
	0x6f8: '\u042c', // Cyrillic_SOFTSIGN
	0x6f9: '\u042b', // Cyrillic_YERU
	0x6fa: '\u0417', // Cyrillic_ZE
	0x6fb: '\u0428', // Cyrillic_SHA
	0x6fc: '\u042d', // Cyrillic_E
	0x6fd: '\u0429', // Cyrillic_SHCHA
	0x6fe: '\u0427', // Cyrillic_CHE
	0x6ff: '\u042a', // Cyrillic_HARDSIGN
}

// EOF: "keysym.go"
