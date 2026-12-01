package Surface;
use strict;
use warnings;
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
1;
