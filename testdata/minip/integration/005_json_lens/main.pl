use strict;
use warnings;
use JSON::PP;

{
    package JLens;
    sub new { bless { name => $_[1], surfaces => [ { radius => 100 }, { radius => -100 } ] }, $_[0] }
    sub TO_JSON {
        my $s = shift;
        return { name => $s->{name}, surfaces => $s->{surfaces} };
    }
}

my $j = JSON::PP->new->allow_blessed->convert_blessed->canonical;
my $text = $j->encode(JLens->new("L"));
my $copy = JSON::PP->new->decode($text);
print $copy->{name}, "|", $copy->{surfaces}[1]{radius}, "\n";
