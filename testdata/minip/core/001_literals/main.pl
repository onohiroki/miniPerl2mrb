use strict;
use warnings;

my $i = 42;
my $h = 0x10;
my $b = 0b101;
my $o = 0755;
my $f = 1.5e2;
my $s = 'single \' quote';
my $d = "double $i";
my @w = qw(alpha beta gamma);
my $q = q(hello world);
my $qq = qq(value=$i);
my $heredoc = <<'END';
line1
line2
END
print "$i $h $b $o $f\n";
print "$s\n";
print "$d\n";
print join(",", @w), "\n";
print "$q|$qq\n";
print $heredoc;
