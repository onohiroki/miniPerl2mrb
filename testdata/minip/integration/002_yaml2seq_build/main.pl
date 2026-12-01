use strict;
use warnings;

my $lens = {
    name => "L",
    surfaces => [
        { curvature => 0.01, thickness => 2, glass => { mode => "NAME", name => "BK7", maker => "SCHOTT" }, semidiameter => 10 },
        { curvature => 0, thickness => 1 },
    ],
    rays => [
        { wavelength => 0.00058756 },
        { wavelength => 0.00048613 },
        { wavelength => 0.00058756 },
    ],
};

my @lines;
for my $i (0..$#{$lens->{surfaces}}) {
    my $s = $lens->{surfaces}[$i];
    my $line = $i == 0 ? "SO" : "S";
    $line .= " " . ($s->{curvature} ? 1 / $s->{curvature} : 0);
    $line .= " " . $s->{thickness};
    if ($s->{glass}) {
        $line .= " " . $s->{glass}{name} . "_" . $s->{glass}{maker};
    }
    push @lines, $line;
    if ($s->{semidiameter}) {
        push @lines, sprintf("CIR %s", $s->{semidiameter});
    }
}
my @wl = sort { $a <=> $b } map { $_->{wavelength} * 1_000_000 } grep { exists $_->{wavelength} } @{$lens->{rays}};
my %seen;
@wl = grep { !$seen{$_}++ } @wl;
push @lines, "WL " . join(" ", @wl);
print join("\n", @lines), "\n";
