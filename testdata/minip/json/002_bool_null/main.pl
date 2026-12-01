use strict;
use warnings;
use JSON::PP;
my $j = JSON::PP->new;
my $data = { t => JSON::PP::true, f => JSON::PP::false, n => undef };
my $text = $j->encode($data);
my $copy = $j->decode($text);
print(($copy->{t} ? "T" : "F"), ($copy->{f} ? "T" : "F"), (defined($copy->{n}) ? "D" : "U"), "|", ref($copy->{t}), "|", (JSON::PP::is_bool($copy->{t}) ? "bool" : "notbool"), "\n");
