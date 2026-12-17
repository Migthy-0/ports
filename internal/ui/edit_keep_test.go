package ui

import (
	"strings"
	"testing"

	"openports/internal/i18n"
	"openports/internal/ports"
)

func launchedPort() ports.Port {
	return ports.Port{
		Port: 4321, Protocol: "tcp", PID: 10, Process: "node",
		Command: "node server.js", Cwd: "/tmp/app", Launched: true,
	}
}

func TestEOnLaunchedPortOpensKeepConfirmation(t *testing.T) {
	m := viewWith([]ports.Port{launchedPort()}, 130)
	m, cmd := press(m, "e")
	if cmd != nil {
		t.Errorf("e no debía producir comandos")
	}
	if m.screen == viewList {
		t.Fatalf("e no abrió la confirmación:\n%s", m.View())
	}
	v := m.View()
	for _, want := range []string{
		"¿Cambiar cómo se cierra este puerto?",
		"4321", "node server.js", "/tmp/app",
		"ahora: se cierra con la app → nuevo: sigue vivo al salir",
		"se reiniciará: se detiene y se vuelve a levantar en el modo nuevo (uno o dos segundos)",
		"[y] cambiar   [n/esc] cancelar",
		"port-4321.log",
	} {
		if !strings.Contains(v, want) {
			t.Errorf("la confirmación no contiene %q:\n%s", want, v)
		}
	}
}

func TestKeepConfirmationDirectionWhenAlreadyKept(t *testing.T) {
	p := launchedPort()
	p.Kept = true
	m := viewWith([]ports.Port{p}, 130)
	m, _ = press(m, "e")
	v := m.View()
	if !strings.Contains(v, "ahora: sigue vivo al salir → nuevo: se cierra con la app") {
		t.Errorf("faltó la dirección de mantener a cerrar:\n%s", v)
	}
	if strings.Contains(v, "port-4321.log") {
		t.Errorf("al cerrar con la app no debe mostrar el log futuro:\n%s", v)
	}
}

func TestEnglishKeepConfirmation(t *testing.T) {
	useEnglish(t)
	m := viewWith([]ports.Port{launchedPort()}, 130)
	m, _ = press(m, "e")
	if m.screen == viewList {
		t.Fatalf("e did not open the confirmation:\n%s", m.View())
	}
	v := m.View()
	for _, want := range []string{
		"Change how this port closes?",
		"4321", "node server.js", "/tmp/app",
		"now: closes with the app  →  new: keeps running after you quit",
		"it will restart: stopped and started again in the new mode (a second or two)",
		"[y] change   [n/esc] cancel",
		"port-4321.log",
	} {
		if !strings.Contains(v, want) {
			t.Errorf("English keep confirmation lacks %q:\n%s", want, v)
		}
	}
	assertNoSpanish(t, "keep confirm", v)
}

func TestKeepConfirmationNCancelsWithoutChanges(t *testing.T) {
	for _, k := range []string{"n", "esc"} {
		m := viewWith([]ports.Port{launchedPort()}, 130)
		m, _ = press(m, "e")
		if m.screen == viewList {
			t.Fatalf("e no abrió la confirmación para %s", k)
		}
		m, cmd := press(m, k)
		if cmd != nil {
			t.Errorf("%s no debía producir comandos", k)
		}
		if m.screen != viewList {
			t.Errorf("%s debía volver a la lista", k)
		}
		if m.notice != "" || m.errMsg != "" {
			t.Errorf("%s no debía dejar aviso ni error: notice=%q err=%q", k, m.notice, m.errMsg)
		}
		if len(m.all) != 1 || m.all[0].Port != 4321 || !m.all[0].Launched {
			t.Errorf("%s no debía tocar la lista: %+v", k, m.all)
		}
	}
}

func TestEOnNormalOrContainerPortShowsNoticeOnly(t *testing.T) {
	for _, p := range []ports.Port{
		{Port: 4321, Protocol: "tcp", PID: 10, Process: "node"},
		containerPort(),
	} {
		m := viewWith([]ports.Port{p}, 130)
		m, cmd := press(m, "e")
		if cmd != nil {
			t.Errorf("e en un puerto no levantado no debía producir comandos")
		}
		if m.screen != viewList {
			t.Errorf("e en un puerto no levantado no debía abrir nada, screen=%d", m.screen)
		}
		want := "solo puedes cambiar puertos levantados desde aquí"
		if m.notice != want {
			t.Errorf("notice = %q, esperaba %q", m.notice, want)
		}
		if !strings.Contains(m.View(), want) {
			t.Errorf("el aviso no se ve en pantalla:\n%s", m.View())
		}
	}
}

func TestEOnNormalPortNoticeInEnglish(t *testing.T) {
	useEnglish(t)
	m := viewWith([]ports.Port{{Port: 4321, Protocol: "tcp", PID: 10, Process: "node"}}, 130)
	m, _ = press(m, "e")
	want := "only ports started from here can be changed"
	if m.notice != want {
		t.Errorf("notice = %q, want %q", m.notice, want)
	}
}

func TestETypesIntoFilterAndFormAndDoesNothingInConfirmation(t *testing.T) {
	m := viewWith(sample(), 130)
	m, _ = press(m, "/", "e")
	if m.filter.Value() != "e" {
		t.Errorf("el filtro debía recibir la e, tiene %q", m.filter.Value())
	}
	if m.screen != viewList {
		t.Errorf("escribir e en el filtro no debía abrir nada")
	}

	f := openForm(t, 110)
	f, _ = press(f, "tab", "tab", "tab")
	before := f.form.command.Value()
	f, _ = press(f, "e")
	if f.screen != viewLaunch {
		t.Errorf("e en el formulario no debía abrir otra pantalla")
	}
	if f.form.command.Value() != before+"e" {
		t.Errorf("la e debía escribirse en el comando: %q -> %q", before, f.form.command.Value())
	}

	c := viewWith([]ports.Port{{Port: 4321, Protocol: "tcp", PID: 10, Process: "node"}}, 130)
	c, _ = press(c, "enter")
	if c.screen != viewConfirm {
		t.Fatal("enter no abrió la confirmación de matar")
	}
	c, _ = press(c, "e")
	if c.screen != viewConfirm {
		t.Errorf("e dentro de una confirmación no debía abrir la de mantener")
	}
}

func TestKeepConfirmationIgnoresYWhileBusy(t *testing.T) {
	m := viewWith([]ports.Port{launchedPort()}, 130)
	m, _ = press(m, "e")
	m, first := press(m, "y")
	if first == nil {
		t.Fatal("la primera y debía lanzar el relanzamiento")
	}
	m, second := press(m, "y")
	if second != nil {
		t.Errorf("una segunda y mientras está ocupado debía ignorarse")
	}
}

func TestKeepSuccessNoticeAndReload(t *testing.T) {
	m := viewWith([]ports.Port{launchedPort()}, 130)
	m, _ = press(m, "e")
	m, reload := feed(m, keepResultMsg{port: 4321, keep: true})
	if reload == nil {
		t.Error("tras el éxito debía recargar los puertos")
	}
	if m.errMsg != "" {
		t.Errorf("no debía quedar error: %q", m.errMsg)
	}
	if !strings.Contains(m.notice, "ahora sigue vivo al salir") || !strings.Contains(m.notice, "port-4321.log") {
		t.Errorf("aviso al mantener = %q", m.notice)
	}
	if m.screen != viewList {
		t.Errorf("tras el resultado debía volver a la lista")
	}

	m, reload = feed(m, keepResultMsg{port: 4321, keep: false})
	if reload == nil {
		t.Error("tras el éxito debía recargar los puertos")
	}
	if !strings.Contains(m.notice, "ahora se cierra con la app") {
		t.Errorf("aviso al cerrar = %q", m.notice)
	}
}

func TestKeepFailureShowsRealErrorAndReloads(t *testing.T) {
	m := viewWith([]ports.Port{launchedPort()}, 130)
	m, _ = press(m, "e")
	m, cmd := press(m, "y")
	if cmd == nil {
		t.Fatal("y debía devolver un comando")
	}
	msg := cmd()
	m, reload := feed(m, msg)
	if reload == nil {
		t.Error("tras el fallo también debía recargar los puertos")
	}
	if !strings.Contains(m.errMsg, "el puerto 4321 no fue levantado desde aquí") {
		t.Errorf("errMsg = %q", m.errMsg)
	}
	if m.screen != viewList {
		t.Errorf("tras el resultado debía volver a la lista")
	}
	if !strings.Contains(m.View(), "el puerto 4321 no fue levantado desde aquí") {
		t.Errorf("el error real no se ve en pantalla:\n%s", m.View())
	}
}

func TestFooterMentionsEditKeyInBothLanguages(t *testing.T) {
	restoredLang(t)
	for _, c := range []struct {
		lang i18n.Lang
		want string
	}{
		{i18n.EN, "e: edit"},
		{i18n.ES, "e: editar"},
	} {
		i18n.Set(c.lang)
		wide := listModel(t, 200)
		got := wide.footerLine(wide.boxWidth())
		if !strings.Contains(got, c.want) {
			t.Errorf("%s footer lacks %q: %q", c.lang, c.want, got)
		}
		plain := viewWith(sample(), 0)
		if !strings.Contains(plain.View(), c.want) {
			t.Errorf("%s default-width footer lacks %q:\n%s", c.lang, c.want, plain.View())
		}
	}
}

func TestKeepConfirmLayoutFitsWidthsInBothLanguages(t *testing.T) {
	restoredLang(t)
	p := launchedPort()
	p.Command = "npm run dev -- --port {port} --host 0.0.0.0 --open"
	p.Cwd = "/home/alguien/proyectos/un-nombre-muy-largo-para-probar/carpeta"
	for _, lang := range []i18n.Lang{i18n.EN, i18n.ES} {
		i18n.Set(lang)
		for _, width := range []int{46, 50, 56, 70, 90, 130} {
			for _, kept := range []bool{false, true} {
				port := p
				port.Kept = kept
				m := viewWith([]ports.Port{port}, width)
				m, _ = press(m, "e")
				if m.screen == viewList {
					t.Fatalf("%s width %d: e no abrió la confirmación", lang, width)
				}
				assertFrame(t, string(lang)+" keep", m, width)
			}
		}
	}
}
