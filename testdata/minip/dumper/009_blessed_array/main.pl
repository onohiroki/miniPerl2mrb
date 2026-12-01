use strict;
use warnings;
use Data::Dumper;
{
    package Bar;
    sub new { bless [ @_[1..$#_] ], $_[0] }
}
my $data = Bar->new(1, 2);
my $copy = Data::Dumper::Load(Dumper($data));
print ref($copy), "|", $copy->[1], "\n";
