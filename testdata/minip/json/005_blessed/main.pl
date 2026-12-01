use strict;
use warnings;
use JSON::PP;
{
    package JFoo;
    sub new { bless { x => $_[1] }, $_[0] }
    sub TO_JSON { my $s = shift; return { x => $s->{x} } }
}
my $j = JSON::PP->new->allow_blessed->convert_blessed;
my $text = $j->encode(JFoo->new(7));
my $copy = JSON::PP->new->decode($text);
print $copy->{x}, "\n";
