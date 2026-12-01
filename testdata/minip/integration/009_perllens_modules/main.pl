use strict;
use warnings;
use lib "lib";
use Lens;
use Glass;
use Air;
my $air = Air->new;
my $bk7 = Glass->new(name => "BK7", index => 1.5168, abbe => 64.1);
my $lens = Lens->new("test");
$lens->add_surface(Surface->new(radius => 100, thickness => 5, glass => $bk7, semidiameter => 12));
$lens->add_surface(Surface->new(radius => -100, thickness => 10, glass => $air, semidiameter => 10));
print $lens->name, "|", scalar(@{$lens->surfaces}), "|",
    ref($lens->last_surface->glass), "|",
    $lens->surfaces->[0]->glass->name, "|",
    sprintf("%.6f", $lens->surfaces->[0]->power), "\n";
