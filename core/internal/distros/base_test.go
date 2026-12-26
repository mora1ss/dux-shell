package distros

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/duxlabs-dev/dux-shell/core/internal/deps"
)

func TestParseHyprlandVersion(t *testing.T) {
	tests := []struct{ name, out, want string }{
		{
			name: "0.56 main build reports the tag, not the first line",
			out: "Hyprland 0.56.0 built from branch main at commit 5a78b5e927345860a27e2893bf894f97ee620c48 clean (unknown).\n" +
				"Date: Tue Oct 06 01:20:44 2026\n" +
				"Tag: 0.56.2, commits: 7899\n" +
				"\nLibraries:\nHyprgraphics: built against 0.5.1, system has unknown\n",
			want: "0.56.2",
		},
		{
			name: "v-prefixed tag",
			out:  "Hyprland, built from branch  at commit 918d8340afd652b011b937d29d5eea0be08467f5  (version: bump to v0.41.2).\nTag: v0.41.2, commits: 4880\n",
			want: "0.41.2",
		},
		{
			name: "no tag line falls back to the first version",
			out:  "Hyprland v0.41.2 built from branch main\n",
			want: "0.41.2",
		},
	}
	for _, tt := range tests {
		if got := ParseHyprlandVersion(tt.out); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestDetectGreeterPackageAcceptsOldNames(t *testing.T) {
	cases := []struct {
		installed     string
		wantInstalled bool
		wantVariant   deps.PackageVariant
	}{
		{"", false, deps.VariantStable},
		{"dms-greeter", true, deps.VariantStable},
		{"dux-greeter", true, deps.VariantStable},
		{"dms-greeter-git", true, deps.VariantGit},
		{"dux-greeter-git", true, deps.VariantGit},
	}
	for _, tc := range cases {
		dep := NewBaseDistribution(nil).detectGreeterPackage(func(p string) bool { return p == tc.installed })
		if (dep.Status == deps.StatusInstalled) != tc.wantInstalled || dep.Variant != tc.wantVariant {
			t.Errorf("%q installed: status %v variant %v, want installed=%v variant %v", tc.installed, dep.Status, dep.Variant, tc.wantInstalled, tc.wantVariant)
		}
	}
}

func TestDetectCalendarPackageAcceptsOldNames(t *testing.T) {
	for installed, want := range map[string]deps.PackageVariant{
		"":                 deps.VariantStable,
		"dankcalendar-git": deps.VariantGit,
		"dux-calendar-git": deps.VariantGit,
	} {
		dep := NewBaseDistribution(nil).detectCalendarPackage(func(p string) bool { return p == installed })
		if dep.Variant != want {
			t.Errorf("%q installed: variant %v, want %v", installed, dep.Variant, want)
		}
	}
}

func TestRenamedPackagesInstallNewNames(t *testing.T) {
	cases := map[string]Distribution{
		"fedora":   NewFedoraDistribution(Registry["fedora"], nil),
		"ubuntu":   NewUbuntuDistribution(Registry["ubuntu"], nil),
		"void":     NewVoidDistribution(Registry["void"], nil),
		"opensuse": NewOpenSUSEDistribution(Registry["opensuse-tumbleweed"], nil),
		"debian":   NewDebianDistribution(Registry["debian"], nil),
	}
	for id, d := range cases {
		for _, variant := range []deps.PackageVariant{deps.VariantStable, deps.VariantGit} {
			packages := d.GetPackageMappingWithVariants(deps.WindowManagerNiri, map[string]deps.PackageVariant{"dux-greeter": variant, "dux-calendar": variant})
			for _, dep := range []string{"dux-greeter", "dux-search", "dux-calendar"} {
				if got := strings.TrimSuffix(packages[dep].Name, "-git"); got != dep {
					t.Errorf("%s %s (%v) installs %q, want %q", id, dep, variant, packages[dep].Name, dep)
				}
			}
		}
	}
}

func TestDuxQtRuntimeVariant(t *testing.T) {
	cases := map[string]struct {
		d           Distribution
		stable, git string
	}{
		"arch":     {NewArchDistribution(Registry["arch"], nil), "dux-qt-runtime", "dux-qt-runtime-git"},
		"fedora":   {NewFedoraDistribution(Registry["fedora"], nil), "dux-qt-runtime", "dux-qt-runtime-git"},
		"ubuntu":   {NewUbuntuDistribution(Registry["ubuntu"], nil), "libdux-qt-runtime0", "libdux-qt-runtime0-git"},
		"opensuse": {NewOpenSUSEDistribution(Registry["opensuse-tumbleweed"], nil), "libdux-qt-runtime0", "libdux-qt-runtime0-git"},
		"debian":   {NewDebianDistribution(Registry["debian"], nil), "libdux-qt-runtime0", "libdux-qt-runtime0-git"},
		"pika":     {NewDebianDistribution(Registry["pika"], nil), "libdux-qt-base0", "libdux-qt-base0"},
	}
	for id, tc := range cases {
		for variant, want := range map[deps.PackageVariant]string{deps.VariantStable: tc.stable, deps.VariantGit: tc.git} {
			got := tc.d.GetPackageMappingWithVariants(deps.WindowManagerNiri, map[string]deps.PackageVariant{"dux-qt-runtime": variant})["dux-qt-runtime"].Name
			if got != want {
				t.Errorf("%s dux-qt-runtime %v installs %q, want %q", id, variant, got, want)
			}
		}
	}

	probe := probeDuxQtRuntime
	t.Cleanup(func() { probeDuxQtRuntime = probe })
	probeDuxQtRuntime = func(context.Context) error { return errors.New("missing") }
	for _, gitPkg := range []string{"dux-qt-runtime-git", "dux-qt-base-git"} {
		dep := NewBaseDistribution(nil).detectQtRuntimePackage("dux-qt-runtime", func(pkg string) bool { return pkg == gitPkg })
		if !dep.CanToggle || dep.Variant != deps.VariantGit {
			t.Errorf("installed %s detected as toggle=%v variant=%v", gitPkg, dep.CanToggle, dep.Variant)
		}
	}
}

func TestMatchQtRuntimeVariant(t *testing.T) {
	list := func(runtime deps.DependencyStatus, dms deps.PackageVariant) []deps.Dependency {
		return []deps.Dependency{
			{Name: "dux-qt-runtime", Status: runtime, CanToggle: true},
			{Name: "dms (Dux Shell)", Variant: dms},
		}
	}
	cases := []struct {
		name string
		deps []deps.Dependency
		want deps.PackageVariant
	}{
		{"git dms gets the git runtime", list(deps.StatusMissing, deps.VariantGit), deps.VariantGit},
		{"stable dms gets the stable runtime", list(deps.StatusMissing, deps.VariantStable), deps.VariantStable},
		{"installed runtime is kept", list(deps.StatusInstalled, deps.VariantGit), deps.VariantStable},
	}
	for _, tc := range cases {
		MatchQtRuntimeVariant(tc.deps)
		if got := tc.deps[0].Variant; got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}

	toggled := list(deps.StatusMissing, deps.VariantGit)
	MatchQtRuntimeVariant(toggled)
	toggled[1].Variant = deps.VariantStable
	MatchQtRuntimeVariant(toggled)
	if toggled[0].Variant != deps.VariantStable {
		t.Error("runtime still git after dms switched back to stable")
	}
}

func TestNautilusIsOfferedAndMapped(t *testing.T) {
	distros := map[string]Distribution{
		"arch":     NewArchDistribution(Registry["arch"], nil),
		"fedora":   NewFedoraDistribution(Registry["fedora"], nil),
		"ubuntu":   NewUbuntuDistribution(Registry["ubuntu"], nil),
		"debian":   NewDebianDistribution(Registry["debian"], nil),
		"pika":     NewDebianDistribution(Registry["pika"], nil),
		"opensuse": NewOpenSUSEDistribution(Registry["opensuse-tumbleweed"], nil),
		"void":     NewVoidDistribution(Registry["void"], nil),
		"gentoo":   NewGentooDistribution(Registry["gentoo"], nil),
	}
	for id, d := range distros {
		dependencies, err := d.DetectDependenciesWithTerminal(context.Background(), deps.WindowManagerNiri, deps.TerminalKitty)
		if err != nil {
			t.Fatal(err)
		}
		offered := false
		for _, dep := range dependencies {
			if dep.Name == "nautilus" {
				offered = true
				break
			}
		}
		if !offered {
			t.Errorf("%s does not offer nautilus", id)
		}
		pkg := d.GetPackageMappingWithVariants(deps.WindowManagerNiri, nil)["nautilus"].Name
		if pkg == "" {
			t.Errorf("%s does not map nautilus", id)
		}
	}
}
