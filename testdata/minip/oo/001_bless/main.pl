use strict;
use warnings;

{
    package Point;
    sub new {
        my ($class, $x, $y) = @_;
        return bless { x => $x, y => $y }, $class;
    }
    sub x { return $_[0]->{x}; }
    sub sum { return $_[0]->{x} + $_[0]->{y}; }
}
my $p = Point->new(3, 4);
print ref($p), "|", $p->x, "|", $p->sum, "\n";
