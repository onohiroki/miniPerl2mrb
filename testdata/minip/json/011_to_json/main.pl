use strict;
use warnings;
use JSON::PP;
{
    package JBar;
    sub new { bless { y => $_[1] }, $_[0] }
    sub TO_JSON { return { y => $_[0]->{y} * 2 } }
}
my $j = JSON::PP->new->allow_blessed->convert_blessed;
my $copy = $j->decode($j->encode(JBar->new(5)));
print $copy->{y}, "\n";
