use strict;
use warnings;

my @rays = (
    { wavelength => 0.00058756 },
    { wavelength => 0.00048613 },
    { wavelength => 0.00058756 },
);
my @wl;
for my $r (@rays) {
    push @wl, $r->{wavelength} if exists $r->{wavelength};
}
my %seen;
@wl = grep { !$seen{$_}++ } @wl;
@wl = map { $_ * 1_000_000 } @wl;
@wl = sort { $a <=> $b } @wl;
print join(",", @wl), "\n";
