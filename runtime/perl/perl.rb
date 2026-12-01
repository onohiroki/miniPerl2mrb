# miniPerl runtime. Compiled to perllib.mrb and embedded into every program.
module P
  class Cell
    attr_accessor :value, :pos

    def initialize(value = nil)
      @value = value
      @pos = 0
    end

    def get
      @value
    end

    def set(value)
      @value = value
      @pos = 0
    end
  end

  class ErrCell
    attr_accessor :pos

    def initialize
      @pos = 0
    end

    def get
      P.get_err
    end

    def set(value)
      P.set_err(value)
      @pos = 0
      value
    end

    def value
      P.get_err
    end

    def value=(v)
      P.set_err(v)
    end
  end

  class AV
    attr_accessor :class_name

    def initialize(values = [])
      @cells = []
      @class_name = nil
      values.each { |v| @cells << (v.is_a?(Cell) ? v : Cell.new(v)) }
      @iter_keys = nil
      @iter_index = 0
    end

    def cells
      @cells
    end

    def size
      @cells.length
    end

    def empty?
      @cells.empty?
    end

    def clear
      @cells.clear
      reset_iter
      self
    end

    def raw(index)
      index = size + index if index < 0
      return nil if index < 0 || index >= size
      @cells[index]
    end

    def cell(index, create = false)
      index = size + index if index < 0
      if create
        while @cells.length <= index
          @cells << Cell.new(nil)
        end
        return @cells[index]
      end
      raw(index) || Cell.new(nil)
    end

    def get(index)
      cell(index).get
    end

    def set(index, value)
      cell(index, true).set(value)
    end

    def push_cell(cell)
      @cells << cell
      reset_iter
      self
    end

    def push(value)
      push_cell(Cell.new(value))
    end

    def push_values(values)
      values.each { |v| push(v) }
      self
    end

    def pop_cell
      reset_iter
      @cells.pop || Cell.new(nil)
    end

    def shift_cell
      reset_iter
      @cells.shift || Cell.new(nil)
    end

    def unshift_cells(cells)
      @cells = cells + @cells
      reset_iter
      self
    end

    def slice(indices)
      AV.new(indices.map { |i| cell(i) })
    end

    def slice_values(first, last)
      out = AV.new
      return out if first > last
      (first..last).each { |i| out.push_cell(cell(i)) }
      out
    end

    def last
      size - 1
    end

    def replace_cells(cells)
      @cells = cells
      reset_iter
      self
    end

    def values
      @cells.map { |c| c.get }
    end

    def each_cell
      @cells.each { |c| yield c }
    end

    def reset_iter
      @iter_keys = nil
      @iter_index = 0
    end

    def each
      if @iter_keys.nil?
        @iter_keys = @cells.map { |c| c }
        @iter_index = 0
      end
      if @iter_index >= @iter_keys.length
        reset_iter
        return []
      end
      cell = @iter_keys[@iter_index]
      @iter_index += 1
      [@iter_index - 1, cell.get]
    end
  end

  class HV
    attr_accessor :class_name

    def initialize(pairs = [])
      @map = {}
      @class_name = nil
      pairs.each { |pair| set(pair[0], pair[1]) }
      @iter_keys = nil
      @iter_index = 0
    end

    def key(value)
      P.str(value)
    end

    def cell(name, create = false)
      k = key(name)
      if create
        @map[k] = Cell.new(nil) unless @map.key?(k)
        reset_iter
      end
      @map[k] || Cell.new(nil)
    end

    def get(name)
      cell(name).get
    end

    def set(name, value)
      @map[key(name)] = Cell.new(value)
      reset_iter
      self
    end

    def exists(name)
      @map.key?(key(name))
    end

    def delete(name)
      reset_iter
      cell = @map.delete(key(name))
      cell ? cell.get : nil
    end

    def size
      @map.length
    end

    def clear
      @map.clear
      reset_iter
      self
    end

    def empty?
      @map.empty?
    end

    def keys
      @map.keys
    end

    def cells
      @map.values
    end

    def values
      @map.values.map { |c| c.get }
    end

    def pairs
      out = AV.new
      @map.each { |k, c| out.push(k); out.push_cell(c) }
      out
    end

    def reset_iter
      @iter_keys = nil
      @iter_index = 0
    end

    def each
      if @iter_keys.nil?
        @iter_keys = @map.keys
        @iter_index = 0
      end
      if @iter_index >= @iter_keys.length
        reset_iter
        return []
      end
      k = @iter_keys[@iter_index]
      @iter_index += 1
      [k, @map[k].get]
    end
  end

  class Die < StandardError
  end

  class Exit < Exception
    attr_reader :code

    def initialize(code = 0)
      @code = code
      super("exit #{code}")
    end
  end

  class Sub
    def initialize(callable)
      @callable = callable
    end

    def call(args, want)
      @callable.call(args, want)
    end
  end

  class Match
    attr_reader :text, :captures, :starts, :ends

    def initialize(text, data)
      @text = text
      @captures = data.to_a
      @starts = []
      @ends = []
      (0...data.size).each do |i|
        offsets = data.offset(i)
        @starts << (offsets[0] || -1)
        @ends << (offsets[1] || -1)
      end
    end

    def capture(index)
      @captures[P.int(index)]
    end

    def whole
      @captures[0]
    end

    def pre
      @text[0...@starts[0]]
    end

    def post
      @text[@ends[0]..-1]
    end

    def last
      @captures.reverse.each { |value| return value unless value.nil? }
      nil
    end
  end

  def self.new_cell(value = nil)
    Cell.new(value)
  end

  def self.new_av(values = [])
    AV.new(values)
  end

  def self.new_hv(pairs = [])
    HV.new(pairs)
  end

  def self.named_sub(name)
    Sub.new(Object.new.method(name))
  end

  def self.safe_name(name)
    str(name).gsub(/[^A-Za-z0-9_]/, "_")
  end

  def self.register_sub(pkg, name)
    (@subs ||= {})[str(pkg) + "::" + str(name)] = "__perl_" + safe_name(str(pkg) + "::" + str(name))
  end

  def self.set_isa(klass, list)
    av = as_av(list)
    (@isa ||= {})[str(klass)] = av.values.map { |value| str(value) }
    av
  end

  def self.dispatch(recv, name, args, want)
    recv = recv.get if recv.is_a?(Cell)
    klass = if (recv.is_a?(AV) || recv.is_a?(HV)) && recv.class_name && recv.class_name != ""
             recv.class_name
           else
             str(recv)
           end
    as_av(args).cells.unshift(Cell.new(recv))
    classes = [str(klass)]
    seen = {}
    index = 0
    while index < classes.length
      current = classes[index]
      index += 1
      next if seen[str(current)]
      seen[str(current)] = true
      full = str(current) + "::" + str(name)
      method_name = (@subs ||= {})[full]
      unless method_name.nil?
        result = Object.new.method(method_name).call(args, want)
        return as_av(result)
      end
      ((@isa ||= {})[str(current)] || []).each { |parent| classes << parent }
    end
    raise Die, "Can't locate object method \"#{name}\" via package \"#{klass}\""
  end

  def self.call(code, args, want)
    if code.is_a?(Sub)
      code.call(args, want)
    elsif code.is_a?(Proc)
      code.call(args, want)
    else
      raise Die, "Not a CODE reference"
    end
  end

  def self.want(value)
    return true if int(value) == 2
    return false if int(value) == 1
    nil
  end

  def self.truthy(value)
    value = value.get if value.is_a?(Cell)
    return false if value.nil? || value == false
    return true if value == true
    return value != 0 if value.is_a?(Integer) || value.is_a?(Float)
    return value != "" && value != "0" if value.is_a?(String)
    return !value.empty? if value.is_a?(AV) || value.is_a?(HV)
    true
  end

  def self.bool(value)
    truthy(value) ? 1 : ""
  end

  def self.not(value)
    truthy(value) ? "" : 1
  end

  def self.str(value)
    value = value.get if value.is_a?(Cell)
    return "" if value.nil?
    return "1" if value == true
    return "" if value == false
    return value.to_s if value.is_a?(Integer)
    return "%.15g" % value if value.is_a?(Float)
    return value if value.is_a?(String)
    return "#{value.class_name}=ARRAY(0x#{value.object_id.to_s(16)})" if value.is_a?(AV) && value.class_name
    return "#{value.class_name}=HASH(0x#{value.object_id.to_s(16)})" if value.is_a?(HV) && value.class_name
    return "ARRAY(0x#{value.object_id.to_s(16)})" if value.is_a?(AV)
    return "HASH(0x#{value.object_id.to_s(16)})" if value.is_a?(HV)
    return "CODE(0x#{value.object_id.to_s(16)})" if value.is_a?(Proc) || value.is_a?(Sub)
    value.to_s
  end

  def self.num(value)
    value = value.get if value.is_a?(Cell)
    return 0 if value.nil? || value == false
    return 1 if value == true
    return value if value.is_a?(Integer) || value.is_a?(Float)
    return value.object_id if value.is_a?(AV) || value.is_a?(HV) || value.is_a?(Proc) || value.is_a?(Sub)
    text = P.str(value)
    if text =~ /\A\s*([+-]?\d+)\z/
      return $1.to_i
    end
    if text =~ /\A\s*([+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?)/
      return $1.to_f
    end
    0
  end

  def self.int(value)
    num(value).to_i
  end

  def self.add(a, b); num(a) + num(b); end
  def self.sub(a, b); num(a) - num(b); end
  def self.mul(a, b); num(a) * num(b); end

  def self.div(a, b)
    num(a).to_f / num(b).to_f
  end

  def self.mod(a, b)
    ia = int(a)
    ib = int(b)
    q = ia / ib
    q += 1 if (ia % ib) != 0 && (ia < 0) != (ib < 0)
    ia - q * ib
  end

  def self.pow(a, b)
    left = num(a)
    right = num(b)
    result = left ** right
    result
  end

  def self.lshift(a, b); int(a) << int(b); end
  def self.rshift(a, b); int(a) >> int(b); end
  def self.band(a, b); int(a) & int(b); end
  def self.bor(a, b); int(a) | int(b); end
  def self.bxor(a, b); int(a) ^ int(b); end
  def self.binvert(a); ~int(a); end

  def self.concat(a, b); str(a) + str(b); end
  def self.repeat(a, b); str(a) * int(b); end

  def self.eq_num(a, b); num(a) == num(b) ? 1 : ""; end
  def self.ne_num(a, b); num(a) != num(b) ? 1 : ""; end
  def self.lt_num(a, b); num(a) < num(b) ? 1 : ""; end
  def self.le_num(a, b); num(a) <= num(b) ? 1 : ""; end
  def self.gt_num(a, b); num(a) > num(b) ? 1 : ""; end
  def self.ge_num(a, b); num(a) >= num(b) ? 1 : ""; end
  def self.cmp_num(a, b); num(a) <=> num(b); end

  def self.eq_str(a, b); str(a) == str(b) ? 1 : ""; end
  def self.ne_str(a, b); str(a) != str(b) ? 1 : ""; end
  def self.lt_str(a, b); str(a) < str(b) ? 1 : ""; end
  def self.le_str(a, b); str(a) <= str(b) ? 1 : ""; end
  def self.gt_str(a, b); str(a) > str(b) ? 1 : ""; end
  def self.ge_str(a, b); str(a) >= str(b) ? 1 : ""; end
  def self.cmp_str(a, b); str(a) <=> str(b); end

  def self.defined(value)
    value = value.get if value.is_a?(Cell)
    value.nil? ? "" : 1
  end

  def self.scalar(value)
    value
  end

  def self.ref(value)
    return "SCALAR" if value.is_a?(Cell)
    return "" if value.nil? || value.is_a?(String) || value.is_a?(Integer) || value.is_a?(Float) || value == true || value == false
    return "ARRAY" if value.is_a?(AV) && !value.class_name
    return "HASH" if value.is_a?(HV) && !value.class_name
    return value.class_name if value.is_a?(AV) || value.is_a?(HV)
    return "CODE" if value.is_a?(Proc) || value.is_a?(Sub)
    return "Regexp" if defined?(Regexp) && value.is_a?(Regexp)
    value.class.name
  end

  def self.list_scalar(list)
    return nil if !list.is_a?(AV) || list.empty?
    list.get(list.last)
  end

  def self.list_from_cell(cell)
    AV.new([cell])
  end

  def self.cell_get(cell)
    cell.get
  end

  def self.cell_set(cell, value)
    cell.set(value)
  end

  def self.av_get(av, index)
    as_av(av).get(int(index))
  end

  def self.av_set(av, index, value)
    as_av(av).set(int(index), value)
  end

  def self.av_cell(av, index)
    as_av(av).cell(int(index))
  end

  def self.av_lcell(av, index)
    as_av(av).cell(int(index), true)
  end

  def self.av_size(av)
    as_av(av).size
  end

  def self.av_last(av)
    as_av(av).last
  end

  def self.av_slice(av, indices)
    as_av(av).slice(as_av(indices).values)
  end

  def self.hv_get(hv, key)
    as_hv(hv).get(key)
  end

  def self.hv_set(hv, key, value)
    as_hv(hv).set(key, value)
  end

  def self.hv_lcell(hv, key)
    as_hv(hv).cell(key, true)
  end

  def self.hv_size(hv)
    as_hv(hv).size
  end

  def self.hv_pairs(hv)
    as_hv(hv).pairs
  end

  def self.length(value)
    value = value.get if value.is_a?(Cell)
    if value.is_a?(String)
      value.length
    elsif value.is_a?(AV) || value.is_a?(HV)
      value.size
    else
      str(value).length
    end
  end

  def self.substr(value, offset, length = nil)
    text = str(value)
    offset = int(offset)
    if offset < 0
      offset = text.length + offset
      return "" if offset < 0
    end
    if length.nil?
      text[offset..-1] || ""
    else
      len = int(length)
      return "" if len <= 0
      text[offset, len] || ""
    end
  end

  def self.index(value, needle, offset = 0)
    text = str(value)
    pos = text.index(str(needle), int(offset))
    pos.nil? ? -1 : pos
  end

  def self.rindex(value, needle, offset = nil)
    text = str(value)
    pos = offset.nil? ? text.rindex(str(needle)) : text.rindex(str(needle), int(offset))
    pos.nil? ? -1 : pos
  end

  def self.chomp(value)
    text = str(value)
    if text.end_with?("\n")
      AV.new([text[0...-1], 1])
    else
      AV.new([text, 0])
    end
  end

  def self.chop(value)
    text = str(value)
    text.empty? ? AV.new(["", ""]) : AV.new([text[0...-1], text[-1]])
  end

  def self.lc(value); str(value).downcase; end
  def self.uc(value); str(value).upcase; end
  def self.lcfirst(value)
    text = str(value)
    text.empty? ? text : text[0].downcase + text[1..-1]
  end
  def self.ucfirst(value)
    text = str(value)
    text.empty? ? text : text[0].upcase + text[1..-1]
  end
  def self.chr(value); int(value).chr; end
  def self.ord(value); str(value)[0].ord; end
  def self.hex(value)
    text = str(value)
    if text =~ /\A\s*0x([0-9a-fA-F]+)/
      $1.to_i(16)
    elsif text =~ /\A\s*([0-9a-fA-F]+)/
      $1.to_i(16)
    else
      0
    end
  end
  def self.oct(value)
    text = str(value)
    if text =~ /\A\s*0o([0-7]+)/
      $1.to_i(8)
    elsif text =~ /\A\s*0x([0-9a-fA-F]+)/
      $1.to_i(16)
    elsif text =~ /\A\s*0b([01]+)/
      $1.to_i(2)
    elsif text =~ /\A\s*([0-7]+)/
      $1.to_i(8)
    else
      0
    end
  end
  def self.abs(value); num(value).abs; end
  def self.sqrt(value); Math.sqrt(num(value)); end
  def self.sin(value); Math.sin(num(value)); end
  def self.cos(value); Math.cos(num(value)); end
  def self.atan2(a, b); Math.atan2(num(a), num(b)); end
  def self.log(value); Math.log(num(value)); end
  def self.exp(value); Math.exp(num(value)); end
  def self.quotemeta(value)
    str(value).gsub(/([.^$*+?{}[\]\\|()])/, '\\\\\1')
  end

  def self.join(separator, list)
    sep = str(separator)
    if list.is_a?(AV)
      list.values.map { |v| str(v) }.join(sep)
    else
      str(list)
    end
  end

  def self.translate_pattern(pattern, flags)
    source = str(pattern)
    chars = source.chars
    out = ""
    in_class = false
    i = 0
    while i < chars.length
      ch = chars[i]
      if ch == "\\"
        if i + 1 >= chars.length
          out << ch
          i += 1
          next
        end
        nxt = chars[i + 1]
        if nxt == "Q"
          i += 2
          literal = ""
          while i < chars.length
            if chars[i] == "\\" && i + 1 < chars.length && chars[i + 1] == "E"
              i += 2
              break
            end
            literal << chars[i]
            i += 1
          end
          out << Regexp.escape(literal)
        elsif !in_class
          case nxt
          when "d"
            out << "[0-9]"
          when "D"
            out << "[^0-9]"
          when "w"
            out << "[A-Za-z0-9_]"
          when "W"
            out << "[^A-Za-z0-9_]"
          when "s"
            out << "[ \t\r\n\f\v]"
          when "S"
            out << "[^ \t\r\n\f\v]"
          else
            out << ch << nxt
          end
          i += 2
        else
          out << ch << nxt
          i += 2
        end
      elsif ch == "[" && !in_class
        in_class = true
        out << ch
        i += 1
      elsif ch == "]" && in_class
        in_class = false
        out << ch
        i += 1
      elsif !in_class && ch == "^" && !str(flags).include?("m")
        out << "\\A"
        i += 1
      elsif !in_class && ch == "$" && !str(flags).include?("m")
        out << "\\Z"
        i += 1
      else
        out << ch
        i += 1
      end
    end
    out
  end

  def self.regexp(pattern, flags = "")
    options = 0
    flags = str(flags)
    options |= Regexp::IGNORECASE if flags.include?("i")
    options |= Regexp::EXTENDED if flags.include?("x")
    options |= Regexp::MULTILINE if flags.include?("s")
    Regexp.compile(translate_pattern(pattern, flags), options)
  end

  def self.as_regex(value)
    value.is_a?(Regexp) ? value : regexp(str(value), "")
  end

  def self.remember_match(text, data)
    @last_match = Match.new(text, data)
    $~ = data
    @last_match
  end

  def self.match(cell, pattern, global, want)
    re = as_regex(pattern)
    text = str(cell.get)
    global = truthy(global)
    want = int(want)

    if global && want == 1
      pos = int(cell.pos)
      return "" if pos > text.length
      data = re.match(text, pos)
      if data.nil?
        cell.pos = 0
        return ""
      end
      remember_match(text, data)
      first = data.begin(0)
      last = data.end(0)
      cell.pos = first == last && last < text.length ? last + 1 : last
      return 1
    end

    if global && want == 2
      out = AV.new
      pos = 0
      while pos <= text.length
        data = re.match(text, pos)
        break if data.nil?
        remember_match(text, data)
        if data.size > 1
          (1...data.size).each { |i| out.push(data[i]) }
        else
          out.push(data[0])
        end
        first = data.begin(0)
        last = data.end(0)
        break if first == last && last >= text.length
        pos = first == last ? last + 1 : last
      end
      return out
    end

    data = re.match(text)
    if data.nil?
      return "" if want == 1
      return AV.new if want == 2
      return nil
    end
    remember_match(text, data)
    if want == 2
      out = AV.new
      if data.size > 1
        (1...data.size).each { |i| out.push(data[i]) }
      else
        out.push(1)
      end
      return out
    end
    want == 0 ? nil : 1
  end

  def self.match_capture(index)
    @last_match.nil? ? nil : @last_match.capture(index)
  end

  def self.match_whole
    @last_match.nil? ? nil : @last_match.whole
  end

  def self.match_pre
    @last_match.nil? ? nil : @last_match.pre
  end

  def self.match_post
    @last_match.nil? ? nil : @last_match.post
  end

  def self.match_last
    @last_match.nil? ? nil : @last_match.last
  end

  def self.match_offsets(kind)
    return AV.new if @last_match.nil?
    offsets = str(kind) == "-" ? @last_match.starts : @last_match.ends
    AV.new(offsets)
  end

  def self.case_value(value, mode)
    return [str(value), mode] if mode.nil?
    chars = str(value).chars
    out = ""
    chars.each do |ch|
      case mode
      when "U"
        out << ch.upcase
      when "L"
        out << ch.downcase
      when "u"
        out << ch.upcase
        mode = nil
      when "l"
        out << ch.downcase
        mode = nil
      else
        out << ch
      end
    end
    [out, mode]
  end

  def self.expand_replacement(raw, data, text)
    source = str(raw)
    out = ""
    mode = nil
    i = 0
    while i < source.length
      ch = source[i]
      if ch == "\\"
        if i + 1 >= source.length
          out, mode = case_value("\\", mode)
          i += 1
          next
        end
        nxt = source[i + 1]
        case nxt
        when "U", "L", "u", "l", "E"
          mode = nxt == "E" ? nil : nxt
        when "0", "&"
          value, mode = case_value(data[0], mode)
          out << value
        when "1", "2", "3", "4", "5", "6", "7", "8", "9"
          value, mode = case_value(data[nxt.to_i], mode)
          out << value
        when "n"
          value, mode = case_value("\n", mode)
          out << value
        when "r"
          value, mode = case_value("\r", mode)
          out << value
        when "t"
          value, mode = case_value("\t", mode)
          out << value
        else
          value, mode = case_value(nxt, mode)
          out << value
        end
        i += 2
      elsif ch == "$"
        if i + 1 >= source.length
          value, mode = case_value("$", mode)
          out << value
          i += 1
          next
        end
        nxt = source[i + 1]
        if nxt >= "0" && nxt <= "9"
          j = i + 1
          j += 1 while j < source.length && source[j] >= "0" && source[j] <= "9"
          value, mode = case_value(data[source[(i + 1)...j].to_i], mode)
          out << value
          i = j
        elsif nxt == "{"
          close = source.index("}", i + 2)
          if close.nil?
            value, mode = case_value("$", mode)
            out << value
            i += 1
          else
            name = source[(i + 2)...close]
            value, mode = case_value(data[name], mode)
            out << value
            i = close + 1
          end
        else
          value = nil
          case nxt
          when "&"
            value = data[0]
          when "+"
            value = nil
            data.to_a.reverse.each do |v|
              unless v.nil?
                value = v
                break
              end
            end
          when "`"
            value = data.pre_match
          when "'"
            value = data.post_match
          end
          if value.nil? && !["&", "+", "`", "'"].include?(nxt)
            value, mode = case_value("$", mode)
            out << value
            i += 1
          else
            value, mode = case_value(value, mode)
            out << value
            i += 2
          end
        end
      else
        value, mode = case_value(ch, mode)
        out << value
        i += 1
      end
    end
    out
  end

  def self.subst(cell, pattern, replacement, global)
    re = as_regex(pattern)
    text = str(cell.get)
    out = ""
    pos = 0
    count = 0
    while pos <= text.length
      data = re.match(text, pos)
      break if data.nil?
      first = data.begin(0)
      last = data.end(0)
      out << text[pos...first]
      out << expand_replacement(replacement, data, text)
      remember_match(text, data)
      count += 1
      pos = last
      break unless truthy(global)
      if first == last
        break if last >= text.length
        out << text[last]
        pos = last + 1
      else
        pos = last
      end
    end
    return 0 if count == 0
    out << text[pos..-1]
    cell.set(out)
    count
  end

  def self.translit_chars(value)
    chars = str(value).chars
    out = []
    i = 0
    while i < chars.length
      if i + 2 < chars.length && chars[i + 1] == "-"
        first = chars[i]
        last = chars[i + 2]
        if first.length == 1 && last.length == 1 && first <= last
          (first..last).each { |ch| out << ch }
          i += 3
          next
        end
      end
      out << chars[i]
      i += 1
    end
    out
  end

  def self.translit(cell, search, replacement, flags)
    sources = translit_chars(search)
    replacements = translit_chars(replacement)
    flags = str(flags)
    delete_mode = flags.include?("d")
    squeeze = flags.include?("s")
    replacements = sources if replacements.empty? && !delete_mode
    mapping = {}
    sources.each_with_index do |ch, i|
      target = replacements[i] || replacements.last
      mapping[ch] = delete_mode ? nil : target
    end
    result = ""
    previous = nil
    count = 0
    str(cell.get).chars.each do |ch|
      unless mapping.key?(ch)
        result << ch
        previous = ch
        next
      end
      count += 1
      value = mapping[ch]
      next if value.nil?
      next if squeeze && previous == value
      result << value
      previous = value
    end
    cell.set(result)
    count
  end

  def self.flipflop_active(id)
    (@flipflops ||= {})[int(id)] || false
  end

  def self.flipflop_start(id, left)
    return false unless truthy(left)
    (@flipflops ||= {})[int(id)] = true
    true
  end

  def self.flipflop_finish(id, right)
    (@flipflops ||= {})[int(id)] = false if truthy(right)
    true
  end

  def self.flipflop_dot(id, right)
    if truthy(right)
      (@flipflops ||= {})[int(id)] = false
      false
    else
      (@flipflops ||= {})[int(id)] = true
      true
    end
  end

  def self.split(pattern, value, limit = 0)
    text = str(value)
    if pattern == " "
      parts = text.strip.split(/\s+/)
    elsif pattern == ""
      parts = text.chars
    else
      re = as_regex(pattern)
      if int(limit) < 0
        parts = text.split(re, -1)
      elsif int(limit) == 0
        parts = text.split(re)
        parts.pop while !parts.empty? && parts[-1] == ""
      else
        parts = text.split(re, int(limit))
      end
    end
    AV.new(parts)
  end

  def self.reverse(value)
    if value.is_a?(AV)
      AV.new(as_av(value).cells.reverse)
    else
      str(value).reverse
    end
  end

  def self.keys(hv)
    AV.new(as_hv(hv).keys)
  end

  def self.keys_count(hv)
    as_hv(hv).size
  end

  def self.values(hv)
    AV.new(as_hv(hv).cells)
  end

  def self.values_count(hv)
    as_hv(hv).size
  end

  def self.each(hv)
    AV.new(hv.each)
  end

  def self.each_one(hv)
    pair = hv.each
    pair.empty? ? nil : pair[0]
  end

  def self.exists(hv, key)
    as_hv(hv).exists(key) ? 1 : ""
  end

  def self.delete(hv, key)
    as_hv(hv).delete(key)
  end

  def self.push(av, *values)
    target = as_av(av)
    values.each { |v| target.push(v) }
    target
  end

  def self.pop(av)
    as_av(av).pop_cell.get
  end

  def self.shift(av)
    as_av(av).shift_cell.get
  end

  def self.unshift(av, *values)
    target = as_av(av)
    cells = values.map { |v| Cell.new(v) }
    target.unshift_cells(cells)
    target
  end

  def self.splice(av, offset, length = nil, *replacements)
    target = as_av(av)
    offset = int(offset)
    offset = target.size + offset if offset < 0
    length = target.size - offset if length.nil?
    length = int(length)
    removed = []
    while length > 0 && offset < target.size
      removed << target.cells.delete_at(offset)
      length -= 1
    end
    replacements.reverse_each { |v| target.cells.insert(offset, Cell.new(v)) }
    AV.new(removed)
  end

  def self.sort(av)
    sort_values(AV.new(as_av(av).cells))
  end

  def self.sprintf(format, *args)
    fmt = str(format)
    converted = args.map do |arg|
      if arg.is_a?(Cell)
        arg.get
      else
        arg
      end
    end
    fmt % converted
  end

  def self.print(*values)
    values.each { |v| Kernel.print(str(v)) }
    1
  end

  def self.say(*values)
    values.each { |v| Kernel.print(str(v)) }
    Kernel.print("\n")
    1
  end

  def self.print_err(*values)
    values.each { |v| STDERR.print(str(v)) }
    1
  end

  def self.printf(format, *values)
    Kernel.print(sprintf(str(format), *values))
    1
  end

  def self.warn(*values)
    message = values.map { |v| str(v) }.join
    message += "\n" unless message.end_with?("\n")
    STDERR.print(message)
    ""
  end

  def self.get_err
    @perl_err.nil? ? "" : @perl_err
  end

  def self.set_err(value)
    @perl_err = str(value)
  end

  def self.err_cell
    @err_cell ||= ErrCell.new
  end

  def self.eval_block(block, want)
    w = int(want)
    begin
      result = block.call(P.new_av([]), w)
      @perl_err = ""
      return as_av(result)
    rescue Die => e
      @perl_err = e.message
    rescue Exit
      raise
    rescue Exception => e
      @perl_err = e.message
    end
    w == 2 ? P.new_av([]) : P.new_av([P.new_cell(nil)])
  end

  def self.die(value = nil)
    raise Die, str(value)
  end

  def self.exit(code = 0)
    raise Exit.new(int(code))
  end

  def self.string_increment(text)
    return text if text.empty?
    chars = text.chars
    i = chars.length - 1
    while i >= 0 && chars[i] !~ /[A-Za-z0-9]/
      i -= 1
    end
    return text if i < 0
    carry = true
    while i >= 0 && carry
      c = chars[i]
      if c == "z"
        chars[i] = "a"
      elsif c == "Z"
        chars[i] = "A"
      elsif c == "9"
        chars[i] = "0"
      elsif c =~ /[A-Za-z]/
        chars[i] = (c.ord + 1).chr
        carry = false
      elsif c =~ /[0-9]/
        chars[i] = (c.ord + 1).chr
        carry = false
      else
        i -= 1
        next
      end
      i -= 1
    end
    if carry
      prefix = chars.join
      prefix = "A" + prefix if prefix =~ /[A-Za-z]/
      prefix = "1" + prefix if prefix =~ /[0-9]/
      return prefix
    end
    chars.join
  end

  def self.range(start, finish)
    out = AV.new
    left = num(start)
    right = num(finish)
    if start.is_a?(String) && finish.is_a?(String) && left == 0 && right == 0
      cur = str(start)
      last = str(finish)
      count = 0
      while cur != last && count < 100_000
        out.push(cur)
        cur = string_increment(cur)
        count += 1
      end
      out.push(cur) if cur == last
      return out
    end
    step = left <= right ? 1 : -1
    cur = left
    count = 0
    while (step > 0 ? cur <= right : cur >= right) && count < 1_000_000
      out.push(cur)
      cur += step
      count += 1
    end
    out
  end

  def self.as_cell(value)
    return value if value.is_a?(Cell)
    if value.is_a?(String) || value.is_a?(Integer) || value.is_a?(Float)
      raise Die, "symbolic reference is not supported"
    end
    raise Die, "Not a SCALAR reference"
  end

  def self.as_av(value)
    return value if value.is_a?(AV)
    return AV.new(value.map { |v| Cell.new(v) }) if value.is_a?(Array)
    if value.is_a?(String)
      raise Die, "symbolic reference is not supported"
    end
    raise Die, "Not an ARRAY reference (#{value.class}: #{value.inspect})"
  end

  def self.as_hv(value)
    return value if value.is_a?(HV)
    if value.is_a?(String)
      raise Die, "symbolic reference is not supported"
    end
    raise Die, "Not a HASH reference (#{value.class})"
  end

  def self.av_clear(value)
    as_av(value).clear
  end

  def self.hv_clear(value)
    as_hv(value).clear
  end

  def self.list_from_value(value)
    AV.new([value])
  end

  def self.av_push_value(av, value)
    target = as_av(av)
    target.push(value)
    target
  end

  def self.av_push_cell(av, cell)
    target = as_av(av)
    target.push_cell(cell)
    target
  end

  def self.av_concat(dst, src)
    target = as_av(dst)
    as_av(src).cells.each { |cell| target.push_cell(cell) }
    target
  end

  def self.av_replace_values(av, list)
    cells = as_av(list).cells.map { |cell| Cell.new(cell.get) }
    as_av(av).replace_cells(cells)
  end

  def self.av_copy_values(list)
    AV.new(as_av(list).cells.map { |cell| Cell.new(cell.get) })
  end

  def self.av_tail(list, index)
    out = AV.new
    cells = as_av(list).cells
    i = int(index)
    while i < cells.length
      out.push_cell(Cell.new(cells[i].get))
      i += 1
    end
    out
  end

  def self.av_slice_set(av, indices, values)
    target = as_av(av)
    idx = as_av(indices).values
    vals = as_av(values).values
    idx.each_with_index do |value, i|
      target.set(int(value), vals[i])
    end
    target
  end

  def self.hv_replace_pairs(hv, list)
    target = as_hv(hv)
    values = as_av(list).values
    target.clear
    i = 0
    while i + 1 < values.length
      target.set(values[i], values[i + 1])
      i += 2
    end
    target
  end

  def self.interp_container(value)
    if value.is_a?(AV)
      value.values.map { |v| str(v) }.join(" ")
    else
      str(value)
    end
  end

  def self.xor(a, b)
    truthy(a) != truthy(b) ? 1 : ""
  end

  def self.print_list(list)
    as_av(list).values.each { |v| Kernel.print(str(v)) }
    1
  end

  def self.say_list(list)
    as_av(list).values.each { |v| Kernel.print(str(v)) }
    Kernel.print("\n")
    1
  end

  def self.sprintf_list(list)
    values = as_av(list).values
    return "" if values.empty?
    sprintf(values[0], *values[1..-1])
  end

  def self.printf_list(list)
    Kernel.print(sprintf_list(list))
    1
  end

  def self.print_err_list(list)
    as_av(list).values.each { |v| STDERR.print(str(v)) }
    1
  end

  def self.say_err_list(list)
    as_av(list).values.each { |v| STDERR.print(str(v)) }
    STDERR.print("\n")
    1
  end

  def self.printf_err_list(list)
    STDERR.print(sprintf_list(list))
    1
  end

  def self.join_list(list)
    values = as_av(list).values
    return "" if values.empty?
    values[1..-1].map { |v| str(v) }.join(str(values[0]))
  end

  def self.split_list(list)
    values = as_av(list).values
    return AV.new if values.length < 2
    limit = values.length >= 3 ? values[2] : 0
    split(values[0], values[1], limit)
  end

  def self.die_list(list)
    values = as_av(list).values
    raise Die, str(values.empty? ? "Died" : values[0])
  end

  def self.warn_list(list)
    values = as_av(list).values
    message = values.map { |v| str(v) }.join
    message += "\n" unless message.end_with?("\n")
    STDERR.print(message)
    ""
  end

  def self.exit_list(list)
    values = as_av(list).values
    raise Exit.new(values.empty? ? 0 : int(values[0]))
  end

  def self.sort_values(list)
    cells = as_av(list).cells
    decorated = []
    cells.each_with_index { |cell, i| decorated << [str(cell.get), i, cell] }
    decorated.sort! do |a, b|
      a[0] == b[0] ? a[1] <=> b[1] : a[0] <=> b[0]
    end
    AV.new(decorated.map { |item| item[2] })
  end

  def self.sort_with(list, comparator)
    cells = as_av(list).cells
    return AV.new(cells) if cells.length < 2
    mid = cells.length / 2
    left = sort_with(AV.new(cells[0...mid]), comparator).cells
    right = sort_with(AV.new(cells[mid..-1]), comparator).cells
    out = []
    i = 0
    j = 0
    while i < left.length && j < right.length
      if comparator.call(left[i], right[j]) <= 0
        out << left[i]
        i += 1
      else
        out << right[j]
        j += 1
      end
    end
    while i < left.length
      out << left[i]
      i += 1
    end
    while j < right.length
      out << right[j]
      j += 1
    end
    AV.new(out)
  end

  def self.reverse_values(list)
    AV.new(as_av(list).cells.reverse)
  end

  def self.push_list(av, list)
    target = as_av(av)
    as_av(list).cells.each { |cell| target.push_cell(Cell.new(cell.get)) }
    target
  end

  def self.unshift_list(av, list)
    target = as_av(av)
    target.unshift_cells(as_av(list).cells.map { |cell| Cell.new(cell.get) })
    target
  end

  def self.splice_list(av, args)
    target = as_av(av)
    values = as_av(args).values
    offset = values.empty? ? 0 : int(values[0])
    length = values.length >= 2 ? int(values[1]) : target.size - offset
    replacements = values.length >= 3 ? values[2..-1] : []
    removed = []
    while length > 0 && offset < target.size
      removed << target.cells.delete_at(offset)
      length -= 1
    end
    replacements.reverse_each { |v| target.cells.insert(offset, Cell.new(v)) }
    AV.new(removed)
  end

  def self.bless(value, klass = nil)
    target = value.is_a?(HV) ? as_hv(value) : as_av(value)
    target.class_name = str(klass)
    target
  end

  def self.wantarray
    nil
  end
end
