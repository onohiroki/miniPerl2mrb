my @a = (1, undef, 3);
print((exists $a[0]) ? 1 : 0, "\n");
print((exists $a[1]) ? 1 : 0, "\n");
print((exists $a[2]) ? 1 : 0, "\n");
print((exists $a[5]) ? 1 : 0, "\n");

my $v = delete $a[0];
print((defined($v) ? $v : "undef"), "\n");
print(scalar(@a), "\n");
print((defined($a[0]) ? 1 : 0), "\n");
print((exists $a[0]) ? 1 : 0, "\n");
print(join(",", map { defined($_) ? $_ : "u" } @a), "\n");

my @b = (10, 20, 30);
print((exists $b[-1]) ? 1 : 0, "\n");
delete $b[-1];
print((exists $b[2]) ? 1 : 0, "\n");
print((defined($b[2]) ? 1 : 0), "\n");
