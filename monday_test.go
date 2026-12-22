package monday

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

type FormatTest struct {
	locale   Locale
	date     time.Time
	layout   string
	expected string
}

var formatTests = []FormatTest{
	{LocaleEnUS, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "Tue Sep 3 2013"},
	{LocaleEnUS, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "Wednesday Sep 4 2013"},
	{LocaleEnUS, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "Thursday October 03 2013"},
	{LocaleEnUS, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "Sunday. 3 November 2013"},
	{LocaleEnUS, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 May. Monday"},
	{LocaleEnUS, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 May 2013"},
	{LocaleEnUS, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "May"},
	{LocaleEnUS, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 May"},

	{LocaleEnGB, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "Tue Sep 3 2013"},
	{LocaleEnGB, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "Wednesday Sep 4 2013"},
	{LocaleEnGB, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "Thursday October 03 2013"},
	{LocaleEnGB, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "Sunday. 3 November 2013"},
	{LocaleEnGB, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 May. Monday"},
	{LocaleEnGB, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 May 2013"},
	{LocaleEnGB, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "May"},
	{LocaleEnGB, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 May"},

	{LocaleDaDK, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "tir sep 3 2013"},
	{LocaleDaDK, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "onsdag sep 4 2013"},
	{LocaleDaDK, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "torsdag oktober 03 2013"},
	{LocaleDaDK, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "søndag. 3 november 2013"},
	{LocaleDaDK, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 maj. mandag"},
	{LocaleDaDK, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 maj 2013"},
	{LocaleDaDK, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "maj"},
	{LocaleDaDK, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 maj"},

	{LocaleNlBE, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "di sep 3 2013"},
	{LocaleNlBE, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "woensdag sep 4 2013"},
	{LocaleNlBE, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "donderdag oktober 03 2013"},
	{LocaleNlBE, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "zondag. 3 november 2013"},
	{LocaleNlBE, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 mei. maandag"},
	{LocaleNlBE, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 mei 2013"},
	{LocaleNlBE, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "mei"},
	{LocaleNlBE, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 mei"},

	{LocaleNlNL, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "di sep 3 2013"},
	{LocaleNlNL, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "woensdag sep 4 2013"},
	{LocaleNlNL, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "donderdag oktober 03 2013"},
	{LocaleNlNL, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "zondag. 3 november 2013"},
	{LocaleNlNL, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 mei. maandag"},
	{LocaleNlNL, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 mei 2013"},
	{LocaleNlNL, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "mei"},
	{LocaleNlNL, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 mei"},

	{LocaleFiFI, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "ti syys 3 2013"},
	{LocaleFiFI, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "keskiviikko syys 4 2013"},
	{LocaleFiFI, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "torstai lokakuu 03 2013"},
	{LocaleFiFI, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "sunnuntai. 3 marraskuuta 2013"},
	{LocaleFiFI, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 toukokuuta. maanantai"},
	{LocaleFiFI, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 touko 2013"},
	{LocaleFiFI, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "toukokuu"},
	{LocaleFiFI, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 toukokuuta"},

	{LocaleFrFR, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "mar sept 3 2013"},
	{LocaleFrFR, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "mercredi sept 4 2013"},
	{LocaleFrFR, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "jeudi octobre 03 2013"},
	{LocaleFrFR, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "dimanche. 3 novembre 2013"},
	{LocaleFrFR, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 mai. lundi"},
	{LocaleFrFR, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 mai 2013"},
	{LocaleFrFR, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "mai"},
	{LocaleFrFR, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 mai"},

	{LocaleFrCA, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "mar sept 3 2013"},
	{LocaleFrCA, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "mercredi sept 4 2013"},
	{LocaleFrCA, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "jeudi octobre 03 2013"},
	{LocaleFrCA, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "dimanche. 3 novembre 2013"},
	{LocaleFrCA, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 mai. lundi"},
	{LocaleFrCA, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 mai 2013"},
	{LocaleFrCA, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "mai"},
	{LocaleFrCA, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 mai"},

	{LocaleFrGP, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "mar sept 3 2013"},
	{LocaleFrGP, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "mercredi sept 4 2013"},
	{LocaleFrGP, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "jeudi octobre 03 2013"},
	{LocaleFrGP, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "dimanche. 3 novembre 2013"},
	{LocaleFrGP, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 mai. lundi"},
	{LocaleFrGP, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 mai 2013"},
	{LocaleFrGP, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "mai"},
	{LocaleFrGP, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 mai"},

	{LocaleFrLU, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "mar sept 3 2013"},
	{LocaleFrLU, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "mercredi sept 4 2013"},
	{LocaleFrLU, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "jeudi octobre 03 2013"},
	{LocaleFrLU, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "dimanche. 3 novembre 2013"},
	{LocaleFrLU, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 mai. lundi"},
	{LocaleFrLU, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 mai 2013"},
	{LocaleFrLU, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "mai"},
	{LocaleFrLU, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 mai"},

	{LocaleFrMQ, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "mar sept 3 2013"},
	{LocaleFrMQ, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "mercredi sept 4 2013"},
	{LocaleFrMQ, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "jeudi octobre 03 2013"},
	{LocaleFrMQ, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "dimanche. 3 novembre 2013"},
	{LocaleFrMQ, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 mai. lundi"},
	{LocaleFrMQ, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 mai 2013"},
	{LocaleFrMQ, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "mai"},
	{LocaleFrMQ, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 mai"},

	{LocaleFrGF, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "mar sept 3 2013"},
	{LocaleFrGF, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "mercredi sept 4 2013"},
	{LocaleFrGF, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "jeudi octobre 03 2013"},
	{LocaleFrGF, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "dimanche. 3 novembre 2013"},
	{LocaleFrGF, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 mai. lundi"},
	{LocaleFrGF, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 mai 2013"},
	{LocaleFrGF, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "mai"},
	{LocaleFrGF, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 mai"},

	{LocaleFrRE, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "mar sept 3 2013"},
	{LocaleFrRE, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "mercredi sept 4 2013"},
	{LocaleFrRE, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "jeudi octobre 03 2013"},
	{LocaleFrRE, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "dimanche. 3 novembre 2013"},
	{LocaleFrRE, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 mai. lundi"},
	{LocaleFrRE, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 mai 2013"},
	{LocaleFrRE, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "mai"},
	{LocaleFrRE, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 mai"},

	{LocaleDeDE, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "Di Sep 3 2013"},
	{LocaleDeDE, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "Mittwoch Sep 4 2013"},
	{LocaleDeDE, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "Donnerstag Oktober 03 2013"},
	{LocaleDeDE, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "Sonntag. 3 November 2013"},
	{LocaleDeDE, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 Mai. Montag"},
	{LocaleDeDE, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 Mai 2013"},
	{LocaleDeDE, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "Mai"},
	{LocaleDeDE, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 Mai"},

	{LocaleHuHU, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "K szept 3 2013"},
	{LocaleHuHU, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "szerda szept 4 2013"},
	{LocaleHuHU, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "csütörtök október 03 2013"},
	{LocaleHuHU, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "vasárnap. 3 november 2013"},
	{LocaleHuHU, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 május. hétfő"},
	{LocaleHuHU, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 máj 2013"},
	{LocaleHuHU, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "május"},
	{LocaleHuHU, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 május"},

	{LocaleItIT, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "mar set 3 2013"},
	{LocaleItIT, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "mercoledì set 4 2013"},
	{LocaleItIT, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "giovedì ottobre 03 2013"},
	{LocaleItIT, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "domenica. 3 novembre 2013"},
	{LocaleItIT, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 maggio. lunedì"},
	{LocaleItIT, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 mag 2013"},
	{LocaleItIT, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "maggio"},
	{LocaleItIT, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 maggio"},

	{LocaleNnNO, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "ty sep 3 2013"},
	{LocaleNnNO, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "onsdag sep 4 2013"},
	{LocaleNnNO, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "torsdag oktober 03 2013"},
	{LocaleNnNO, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "søndag. 3 november 2013"},
	{LocaleNnNO, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 mai. måndag"},
	{LocaleNnNO, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 mai 2013"},
	{LocaleNnNO, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "mai"},
	{LocaleNnNO, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 mai"},

	{LocaleNbNO, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "ti sep 3 2013"},
	{LocaleNbNO, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "onsdag sep 4 2013"},
	{LocaleNbNO, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "torsdag oktober 03 2013"},
	{LocaleNbNO, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "søndag. 3 november 2013"},
	{LocaleNbNO, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 mai. mandag"},
	{LocaleNbNO, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 mai 2013"},
	{LocaleNbNO, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "mai"},
	{LocaleNbNO, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 mai"},

	{LocalePlPL, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "Wto Wrz 3 2013"},
	{LocalePlPL, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "Środa Wrz 4 2013"},
	{LocalePlPL, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "Czwartek Październik 03 2013"},
	{LocalePlPL, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "Niedziela. 3 listopada 2013"},
	{LocalePlPL, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 maja. Poniedziałek"},
	{LocalePlPL, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 maj 2013"},
	{LocalePlPL, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "Maj"},
	{LocalePlPL, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 maja"},

	{LocalePtPT, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "ter Set 3 2013"},
	{LocalePtPT, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "Quarta-feira Set 4 2013"},
	{LocalePtPT, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "Quinta-feira Outubro 03 2013"},
	{LocalePtPT, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "Domingo. 3 Novembro 2013"},
	{LocalePtPT, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 Maio. Segunda-feira"},
	{LocalePtPT, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 Mai 2013"},
	{LocalePtPT, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "Maio"},
	{LocalePtPT, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 Maio"},

	{LocalePtBR, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "ter set 3 2013"},
	{LocalePtBR, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "quarta-feira set 4 2013"},
	{LocalePtBR, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "quinta-feira outubro 03 2013"},
	{LocalePtBR, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "domingo. 3 novembro 2013"},
	{LocalePtBR, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 maio. segunda-feira"},
	{LocalePtBR, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 mai 2013"},
	{LocalePtBR, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "maio"},
	{LocalePtBR, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 maio"},

	{LocaleRoRO, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "Ma sept 3 2013"},
	{LocaleRoRO, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "miercuri sept 4 2013"},
	{LocaleRoRO, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "joi octombrie 03 2013"},
	{LocaleRoRO, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "duminică. 3 noiembrie 2013"},
	{LocaleRoRO, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 mai. luni"},
	{LocaleRoRO, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 mai 2013"},
	{LocaleRoRO, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "mai"},
	{LocaleRoRO, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 mai"},

	{LocaleRuRU, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "Вт Сен 3 2013"},
	{LocaleRuRU, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "Среда Сен 4 2013"},
	{LocaleRuRU, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "Четверг Октябрь 03 2013"},
	{LocaleRuRU, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "Воскресенье. 3 ноября 2013"},
	{LocaleRuRU, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 мая. Понедельник"},
	{LocaleRuRU, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 мая 2013"},
	{LocaleRuRU, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "Май"},
	{LocaleRuRU, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 мая"},

	{LocaleEsES, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "mar sep 3 2013"},
	{LocaleEsES, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "miércoles sep 4 2013"},
	{LocaleEsES, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "jueves octubre 03 2013"},
	{LocaleEsES, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "domingo. 3 noviembre 2013"},
	{LocaleEsES, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 mayo. lunes"},
	{LocaleEsES, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 may 2013"},
	{LocaleEsES, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "mayo"},
	{LocaleEsES, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 mayo"},

	{LocaleCaES, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "dt set 3 2013"},
	{LocaleCaES, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "dimecres set 4 2013"},
	{LocaleCaES, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "dijous octubre 03 2013"},
	{LocaleCaES, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "diumenge. 3 novembre 2013"},
	{LocaleCaES, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 maig. dilluns"},
	{LocaleCaES, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 maig 2013"},
	{LocaleCaES, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "maig"},
	{LocaleCaES, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 maig"},

	{LocaleSvSE, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "tis sep 3 2013"},
	{LocaleSvSE, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "onsdag sep 4 2013"},
	{LocaleSvSE, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "torsdag oktober 03 2013"},
	{LocaleSvSE, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "söndag. 3 november 2013"},
	{LocaleSvSE, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 maj. måndag"},
	{LocaleSvSE, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 maj 2013"},
	{LocaleSvSE, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "maj"},
	{LocaleSvSE, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 maj"},

	{LocaleTrTR, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "Sal Eyl 3 2013"},
	{LocaleTrTR, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "Çarşamba Eyl 4 2013"},
	{LocaleTrTR, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "Perşembe Ekim 03 2013"},
	{LocaleTrTR, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "Pazar. 3 Kasım 2013"},
	{LocaleTrTR, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 Mayıs. Pazartesi"},
	{LocaleTrTR, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 May 2013"},
	{LocaleTrTR, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "Mayıs"},
	{LocaleTrTR, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 Mayıs"},

	{LocaleUkUA, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "Вт Вер 3 2013"},
	{LocaleUkUA, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "Середа Вер 4 2013"},
	{LocaleUkUA, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "Четвер Жовтень 03 2013"},
	{LocaleUkUA, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "Неділя. 3 листопада 2013"},
	{LocaleUkUA, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 травня. Понеділок"},
	{LocaleUkUA, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 тра 2013"},
	{LocaleUkUA, time.Date(2013, 5, 17, 0, 0, 0, 0, time.UTC), "Monday, 2 January 2006", "П’ятниця, 17 травня 2013"},
	{LocaleUkUA, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "Травень"},
	{LocaleUkUA, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 травня"},

	{LocaleBgBG, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "Вт Сеп 3 2013"},
	{LocaleBgBG, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "Чт Окт 3 2013"},
	{LocaleBgBG, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "Сряда Сеп 4 2013"},
	{LocaleBgBG, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "Четвъртък Октомври 03 2013"},
	{LocaleBgBG, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "Неделя. 3 Ноември 2013"},
	{LocaleBgBG, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 Май. Понеделник"},
	{LocaleBgBG, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 Май 2013"},
	{LocaleBgBG, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "Май"},
	{LocaleBgBG, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 Май"},

	{LocaleZhCN, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006-01-2", "2013-05-13"},
	{LocaleZhCN, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006/1/2 Monday", "2013/5/13 星期一"},
	{LocaleZhCN, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006年1月2日 Monday", "2013年5月13日 星期一"},
	{LocaleZhCN, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006年1月2日", "2013年5月13日"},
	{LocaleZhCN, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006年 Jan 2日", "2013年 5 13日"},
	{LocaleZhCN, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006年 January 2日", "2013年 5 月 13日"},
	{LocaleZhCN, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "5 月"},
	{LocaleZhCN, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006年 1 月 2日", "2013年 5 月 13日"},

	{LocaleZhTW, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006-01-2", "2013-05-13"},
	{LocaleZhTW, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006/1/2 Monday", "2013/5/13 星期一"},
	{LocaleZhTW, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006年1月2日 Monday", "2013年5月13日 星期一"},
	{LocaleZhTW, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006年1月2日", "2013年5月13日"},
	{LocaleZhTW, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006年 Jan 2日", "2013年 5 13日"},
	{LocaleZhTW, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006年 January 2日", "2013年 5 月 13日"},
	{LocaleZhTW, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "5 月"},
	{LocaleZhTW, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006年 1 月 2日", "2013年 5 月 13日"},

	{LocaleZhHK, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006-01-2", "2013-05-13"},
	{LocaleZhHK, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006/1/2 Monday", "2013/5/13 星期一"},
	{LocaleZhHK, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006年1月2日 Monday", "2013年5月13日 星期一"},
	{LocaleZhHK, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006年1月2日", "2013年5月13日"},
	{LocaleZhHK, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006年 Jan 2日", "2013年 5 13日"},
	{LocaleZhHK, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006年 January 2日", "2013年 5 月 13日"},
	{LocaleZhHK, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "5 月"},
	{LocaleZhHK, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006年 1 月 2日", "2013年 5 月 13日"},

	{LocaleKoKR, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006/01/2", "2013/05/13"},
	{LocaleKoKR, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006/1/2 Monday", "2013/5/13 월요일"},
	{LocaleKoKR, time.Date(2013, 5, 13, 10, 30, 0, 0, time.UTC), "2006/1/2 Monday 3:04pm", "2013/5/13 월요일 10:30오전"},
	{LocaleKoKR, time.Date(2013, 5, 13, 23, 30, 0, 0, time.UTC), "2006/1/2 Monday 3:04PM", "2013/5/13 월요일 11:30오후"},
	{LocaleKoKR, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006 Jan 2 Monday", "2013 5월 13 월요일"},
	{LocaleKoKR, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006 Jan 2", "2013 5월 13"},
	{LocaleKoKR, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006 January 2", "2013 5월 13"},
	{LocaleKoKR, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "5월"},
	{LocaleKoKR, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006년1월2일", "2013년5월13일"},
	{LocaleKoKR, time.Date(2013, 9, 13, 0, 0, 0, 0, time.UTC), "2006 Jan 2", "2013 9월 13"},
	{LocaleKoKR, time.Date(2013, 5, 14, 0, 0, 0, 0, time.UTC), DefaultFormatKoKRFull, "2013년5월14일 화요일"},

	{LocaleJaJP, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006/01/2", "2013/05/13"},
	{LocaleJaJP, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006/1/2 Monday", "2013/5/13 月曜日"},
	{LocaleJaJP, time.Date(2013, 5, 13, 10, 30, 0, 0, time.UTC), "2006/1/2 Monday 3:04pm", "2013/5/13 月曜日 10:30午前"},
	{LocaleJaJP, time.Date(2013, 5, 13, 23, 30, 0, 0, time.UTC), "2006/1/2 Monday 3:04PM", "2013/5/13 月曜日 11:30午後"},
	{LocaleJaJP, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006 Jan 2 Monday", "2013 5月 13 月曜日"},
	{LocaleJaJP, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006 Jan 2", "2013 5月 13"},
	{LocaleJaJP, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006 January 2", "2013 5月 13"},
	{LocaleJaJP, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "5月"},
	{LocaleJaJP, time.Date(2020, 3, 25, 0, 0, 0, 0, time.UTC), "発売予定日は2006年1月2日です。", "発売予定日は2020年3月25日です。"},
	{LocaleJaJP, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006年1月2日 Monday", "2013年5月13日 月曜日"},
	{LocaleJaJP, time.Date(2013, 9, 13, 0, 0, 0, 0, time.UTC), "2006 Jan 2", "2013 9月 13"},

	{LocaleElGR, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "Τρι Σεπ 3 2013"},
	{LocaleElGR, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "Τετάρτη Σεπ 4 2013"},
	{LocaleElGR, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "Πέμπτη Οκτώβριος 03 2013"},
	{LocaleElGR, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "Κυριακή. 3 Νοεμβρίου 2013"},
	{LocaleElGR, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 Μαΐου. Δευτέρα"},
	{LocaleElGR, time.Date(2015, 5, 23, 22, 7, 0, 0, time.UTC), "2 Jan 2006 3:04pm", "23 Μαϊ 2015 10:07μμ"},
	{LocaleElGR, time.Date(2015, 5, 23, 22, 7, 0, 0, time.UTC), "2 Jan 2006 3:04PM", "23 Μαϊ 2015 10:07ΜΜ"},
	{LocaleElGR, time.Date(2015, 5, 23, 10, 7, 0, 0, time.UTC), "2 Jan 2006 3:04PM", "23 Μαϊ 2015 10:07ΠΜ"},
	{LocaleElGR, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "Μάιος"},
	{LocaleElGR, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 Μαΐου"},

	{LocaleIdID, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "Sel Sep 3 2013"},
	{LocaleIdID, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "Rabu Sep 4 2013"},
	{LocaleIdID, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "Kamis Oktober 03 2013"},
	{LocaleIdID, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "Minggu. 3 November 2013"},
	{LocaleIdID, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 Mei. Senin"},
	{LocaleIdID, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 Mei 2013"},
	{LocaleIdID, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "Mei"},
	{LocaleIdID, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 Mei"},

	{LocaleCsCZ, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "út zář 3 2013"},
	{LocaleCsCZ, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "středa zář 4 2013"},
	{LocaleCsCZ, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "čtvrtek říjen 03 2013"},
	{LocaleCsCZ, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "neděle. 3 listopad 2013"},
	{LocaleCsCZ, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 květen. pondělí"},
	{LocaleCsCZ, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 kvě 2013"},
	{LocaleCsCZ, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "květen"},
	{LocaleCsCZ, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 květen"},

	{LocaleSlSI, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "tor sep 3 2013"},
	{LocaleSlSI, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "sreda sep 4 2013"},
	{LocaleSlSI, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "četrtek oktober 03 2013"},
	{LocaleSlSI, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "nedelja. 3 november 2013"},
	{LocaleSlSI, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 maj. ponedeljek"},
	{LocaleSlSI, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 maj 2013"},
	{LocaleSlSI, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "maj"},
	{LocaleSlSI, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 maj"},

	{LocaleEtEE, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "T sept 3 2013"},
	{LocaleEtEE, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "kolmapäev sept 4 2013"},
	{LocaleEtEE, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "neljapäev oktoober 03 2013"},
	{LocaleEtEE, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "pühapäev. 3 november 2013"},
	{LocaleEtEE, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 mai. esmaspäev"},
	{LocaleEtEE, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 mai 2013"},
	{LocaleEtEE, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "mai"},
	{LocaleEtEE, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 mai"},

	{LocaleHrHR, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "uto ruj 3 2013"},
	{LocaleHrHR, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "srijeda ruj 4 2013"},
	{LocaleHrHR, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "četvrtak listopad 03 2013"},
	{LocaleHrHR, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "nedjelja. 3 studeni 2013"},
	{LocaleHrHR, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 svibanj. ponedjeljak"},
	{LocaleHrHR, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 svi 2013"},
	{LocaleHrHR, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "svibanj"},
	{LocaleHrHR, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 svibanj"},

	{LocaleLvLV, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "Otrd sept 3 2013"},
	{LocaleLvLV, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "Trešdiena sept 4 2013"},
	{LocaleLvLV, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "Ceturtdiena oktobris 03 2013"},
	{LocaleLvLV, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "Svētdiena. 3 novembris 2013"},
	{LocaleLvLV, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 maijs. Pirmdiena"},
	{LocaleLvLV, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 maijs 2013"},
	{LocaleLvLV, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "maijs"},
	{LocaleLvLV, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 maijs"},

	{LocaleSkSK, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "ut sep 3 2013"},
	{LocaleSkSK, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "streda sep 4 2013"},
	{LocaleSkSK, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "štvrtok október 03 2013"},
	{LocaleSkSK, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "nedeľa. 3 november 2013"},
	{LocaleSkSK, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 máj. pondelok"},
	{LocaleSkSK, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 máj 2013"},
	{LocaleSkSK, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "máj"},
	{LocaleSkSK, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 máj"},

	{LocaleThTH, time.Date(2022, 7, 8, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "ศ. ก.ค. 8 2022"},
	{LocaleThTH, time.Date(2022, 7, 8, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "วันศุกร์ ก.ค. 8 2022"},
	{LocaleThTH, time.Date(2022, 2, 1, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "วันอังคาร กุมภาพันธ์ 01 2022"},
	{LocaleThTH, time.Date(2022, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January.", "2022. 13 พฤษภาคม."},
	{LocaleThTH, time.Date(2022, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 พ.ค. 2022"},
	{LocaleThTH, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "พฤษภาคม"},
	{LocaleThTH, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 พฤษภาคม"},

	{LocaleUzUZ, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "Se Sen 3 2013"},
	{LocaleUzUZ, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "Chorshanba Sen 4 2013"},
	{LocaleUzUZ, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "Payshanba Oktyabr 03 2013"},
	{LocaleUzUZ, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "Yakshanba. 3 noyabr 2013"},
	{LocaleUzUZ, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 may. Dushanba"},
	{LocaleUzUZ, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 may 2013"},
	{LocaleUzUZ, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "May"},
	{LocaleUzUZ, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 may"},

	{LocaleKkKZ, time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "Сс Қыр 3 2013"},
	{LocaleKkKZ, time.Date(2013, 9, 4, 0, 0, 0, 0, time.UTC), "Monday Jan 2 2006", "Сәрсенбі Қыр 4 2013"},
	{LocaleKkKZ, time.Date(2013, 10, 3, 0, 0, 0, 0, time.UTC), "Monday January 02 2006", "Бейсенбі Қазан 03 2013"},
	{LocaleKkKZ, time.Date(2013, 11, 3, 0, 0, 0, 0, time.UTC), "Monday. 2 January 2006", "Жексенбі. 3 қараша 2013"},
	{LocaleKkKZ, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2006. 2 January. Monday", "2013. 13 мамыр. Дүйсенбі"},
	{LocaleKkKZ, time.Date(2013, 5, 13, 0, 0, 0, 0, time.UTC), "2 Jan 2006", "13 мам 2013"},
	{LocaleKkKZ, time.Date(0, 5, 1, 0, 0, 0, 0, time.UTC), "January", "Мамыр"},
	{LocaleKkKZ, time.Date(0, 5, 13, 0, 0, 0, 0, time.UTC), "2 January", "13 мамыр"},
}

func TestFormat(t *testing.T) {
	for i, ts := range formatTests {
		txt := Format(ts.date, ts.layout, ts.locale)

		if txt != ts.expected {
			t.Errorf("Test #%d (%s: %s) => Format failed.\n         Got: %s\n    Expected: %s\n", i, ts.locale, ts.layout, txt, ts.expected)
			continue
		}

		reverseDate, err := ParseInLocation(ts.layout, txt, time.UTC, ts.locale)

		if err != nil {
			t.Errorf("Test #%d (%s: %s) => Reverse parse from '%s' error: %s", i, ts.locale, ts.layout, txt, err)
			continue
		}

		if reverseDate != ts.date {
			t.Errorf("Test #%d (%s: %s) => Reverse parse from '%s' failed.\n         Got: %s\n    Expected: %s\n",
				i, ts.locale, ts.layout, txt, reverseDate.Format(time.RFC850), ts.date.Format(time.RFC850))
			continue
		}
	}
}

// Lower and upper case periods (e.g. el_GR "μμ" and "ΜΜ") share one key in a
// case-insensitive map, so the picked value must not depend on map order.
func TestPeriodsCaseIsStable(t *testing.T) {
	date := time.Date(2015, 5, 23, 22, 7, 0, 0, time.UTC)
	for i := 0; i < 100; i++ {
		for layout, expected := range map[string]string{"3:04PM": "10:07ΜΜ", "3:04pm": "10:07μμ"} {
			txt := Format(date, layout, LocaleElGR)
			if txt != expected {
				t.Fatalf("Format(%q) = %q, expected %q", layout, txt, expected)
			}
			parsed, err := Parse(layout, txt, LocaleElGR)
			if err != nil {
				t.Fatalf("Parse(%q, %q) error: %s", layout, txt, err)
			}
			if parsed.Hour() != 22 {
				t.Fatalf("Parse(%q, %q) = %s, expected hour 22", layout, txt, parsed)
			}
		}
	}
}

// ja_JP "12月" has "2月" in it, so the parsed month must not depend on map order.
func TestParseMonthNumbersIsStable(t *testing.T) {
	layout := "2006 January 2"
	for _, locale := range []Locale{LocaleJaJP, LocaleKoKR, LocaleZhCN, LocaleZhTW, LocaleZhHK} {
		for _, month := range []time.Month{time.November, time.December} {
			date := time.Date(2013, month, 13, 0, 0, 0, 0, time.UTC)
			txt := Format(date, layout, locale)
			for i := 0; i < 100; i++ {
				parsed, err := Parse(layout, txt, locale)
				if err != nil {
					t.Fatalf("%s: Parse(%q, %q) error: %s", locale, layout, txt, err)
				}
				if !parsed.Equal(date) {
					t.Fatalf("%s: Parse(%q, %q) = %s, expected %s", locale, layout, txt, parsed, date)
				}
			}
		}
	}
}

func BenchmarkFormat(b *testing.B) {
	for i := 0; i < b.N; i++ {
		for _, ts := range formatTests {
			txt := Format(ts.date, ts.layout, ts.locale)

			if txt != ts.expected {
				b.Errorf("failed")
				continue
			}
		}
	}
}

func TestFullFormatsWeekday(t *testing.T) {
	for _, locale := range ListLocales() {
		layout := FullFormatsByLocale[locale]
		for day := 13; day <= 19; day++ {
			date := time.Date(2013, 5, day, 0, 0, 0, 0, time.UTC)
			txt := Format(date, layout, locale)
			weekday := Format(date, "Monday", locale)
			if !strings.Contains(txt, weekday) {
				t.Errorf("%s: Format(%q) = %q, expected weekday %q", locale, layout, txt, weekday)
			}
			parsed, err := Parse(layout, txt, locale)
			if err != nil {
				t.Errorf("%s: Parse(%q, %q) error: %s", locale, layout, txt, err)
			} else if !parsed.Equal(date) {
				t.Errorf("%s: Parse(%q, %q) = %s, expected %s", locale, layout, txt, parsed, date)
			}
		}
	}
}

func TestBadLocale(t *testing.T) {
	txt := Format(time.Date(2013, 9, 3, 0, 0, 0, 0, time.UTC), "Mon Jan 2 2006", "aa_AA")
	if txt != "Tue Sep 3 2013" {
		t.Error("Failed to test with bad locale. ", txt)
	}

	_, err := ParseInLocation("Mon January 2006", "Sun April 2013", time.UTC, "aa_AA")
	if err.Error() != "unsupported locale: aa_AA" {
		t.Error("Failed to test with unsupported locale.")
	}
}

func TestGetShortDays(t *testing.T) {
	locales := ListLocales()
	for _, locale := range locales {
		days := GetShortDays(locale)
		if days == nil || len(days) != 7 {
			t.Error("Not expected result. ", days)
		}

		// according to https://www.timeanddate.com/calendar/days/monday.html
		// only Canada, USA and Japan use Sunday as first day of the week
		switch locale {
		case LocaleEnUS:
			if days[0] != shortDayNamesEnUS["Sun"] {
				t.Error("first day of week in US should be Sunday", days)
			}
		case LocaleJaJP:
			if days[0] != shortDayNamesJaJP["Sun"] {
				t.Error("first day of week in JP should be Sunday", days)
			}

		default:
			if days[0] != knownDaysShort[locale]["Mon"] {
				t.Error("first day of week should be Monday", days, locale)
			}
		}
	}
}

func TestGetLongDays(t *testing.T) {
	locales := ListLocales()
	for _, locale := range locales {
		days := GetLongDays(locale)
		if days == nil || len(days) != 7 {
			t.Error("Not expected result. ", days)
		}

		// according to https://www.timeanddate.com/calendar/days/monday.html
		// only Canada, USA and Japan use Sunday as first day of the week
		switch locale {
		case LocaleEnUS:
			if days[0] != longDayNamesEnUS["Sunday"] {
				t.Error("first day of week in US should be Sunday", days)
			}
		case LocaleJaJP:
			if days[0] != longDayNamesJaJP["Sunday"] {
				t.Error("first day of week in JP should be Sunday", days)
			}

		default:
			if days[0] != knownDaysLong[locale]["Monday"] {
				t.Error("first day of week should be Monday", days, locale)
			}
		}
	}
}

func ExampleFormat() {
	t := time.Date(2013, 4, 25, 0, 0, 0, 0, time.UTC)

	locales := ListLocales()
	for _, loc := range locales {
		fmt.Printf("Locale: %s\n", loc)

		// Full date format
		fmt.Printf("    Full: %s\n", Format(t, FullFormatsByLocale[loc], loc))
		// Long date format
		fmt.Printf("    Long: %s\n", Format(t, LongFormatsByLocale[loc], loc))
		// Medium date format
		fmt.Printf("    Medium: %s\n", Format(t, MediumFormatsByLocale[loc], loc))
		// Short date format
		fmt.Printf("    Short: %s\n", Format(t, ShortFormatsByLocale[loc], loc))
		// DateTime format
		fmt.Printf("    DateTime: %s\n", Format(t, DateTimeFormatsByLocale[loc], loc))
	}
}

func ExampleParseInLocation() {
	layout := "2 January 2006 15:04:05 MST"

	fmt.Println(ParseInLocation(layout, "12 April 2013 00:00:00 MST", time.UTC, LocaleEnUS))
	fmt.Println(ParseInLocation(layout, "12 апреля 2013 00:00:00 MST", time.UTC, LocaleRuRU))
	fmt.Println(ParseInLocation(layout, "12 квітня 2013 00:00:00 MST", time.UTC, LocaleUkUA))
}

func ExampleParse() {
	layout := "2 January 2006 15:04:05 MST"

	fmt.Println(Parse(layout, "12 April 2013 00:00:00 MST", LocaleEnUS))
	fmt.Println(Parse(layout, "12 апреля 2013 00:00:00 MST", LocaleRuRU))
	fmt.Println(Parse(layout, "12 квітня 2013 00:00:00 MST", LocaleUkUA))
}
