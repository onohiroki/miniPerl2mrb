use strict;
use warnings;

sub parse {
    my $s = shift;
    die "empty" unless length $s;
    return $s;
}
my $ok = eval { parse("") };
print $ok ? "ok\n" : "caught\n";
print(($@ =~ /empty/) ? "msg\n" : "nomsg\n");
my $v = eval { parse("x") };
print "$v\n";
