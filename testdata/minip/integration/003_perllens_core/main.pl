use strict;
use warnings;

{
    package Glass;
    sub new {
        my ($class, %a) = @_;
        bless { name => $a{name}, index => $a{index}, abbe => $a{abbe} }, $class;
    }
    sub name { $_[0]{name} }
    sub index { $_[0]{index} }
}
{
    package Air;
    @Air::ISA = qw(Glass);
    sub new { bless { name => "AIR", index => 1, abbe => 0 }, shift }
}
{
    package Surface;
    sub new {
        my ($class, %a) = @_;
        bless { radius => $a{radius}, thickness => $a{thickness}, glass => $a{glass}, semidiameter => $a{semidiameter} }, $class;
    }
    sub radius { $_[0]{radius} }
    sub glass { $_[0]{glass} }
    sub power {
        my $s = shift;
        return $s->{radius} ? 1 / $s->{radius} : 0;
    }
}
{
    package Lens;
    sub new {
        my ($class, $name) = @_;
        bless { name => $name, surfaces => [] }, $class;
    }
    sub name { $_[0]{name} }
    sub add_surface {
        push @{$_[0]{surfaces}}, $_[1];
        return $_[1];
    }
    sub surfaces { $_[0]{surfaces} }
    sub last_surface { $_[0]{surfaces}[-1] }
}

my $air = Air->new;
my $bk7 = Glass->new(name => "BK7", index => 1.5168, abbe => 64.1);
my $lens = Lens->new("test");
$lens->add_surface(Surface->new(radius => 100, thickness => 5, glass => $bk7, semidiameter => 12));
$lens->add_surface(Surface->new(radius => -100, thickness => 10, glass => $air, semidiameter => 10));
print $lens->name, "|", scalar(@{$lens->surfaces}), "|",
    ref($lens->last_surface->glass), "|",
    $lens->surfaces->[0]->glass->name, "|",
    sprintf("%.6f", $lens->surfaces->[0]->power), "\n";
