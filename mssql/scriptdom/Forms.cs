using System;
using System.Collections;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using System.Reflection;
using Microsoft.SqlServer.TransactSql.ScriptDom;

namespace Bytebase.Omni.MssqlHarness;

// Forms names the grammar forms of a T-SQL statement: SQL Server's own grammar
// is not published, and ScriptDOM's syntax tree has a class for each
// statement, option and clause of it. A form is a class, or a member of it
// that is set, with the member's value where the member is an enumeration or
// another node:
//
//   AlterTableAlterColumnStatement.AlterTableAlterColumnOption=AddSparse
//   AlterTableAlterColumnStatement.DataType=SqlDataTypeReference
//   UniqueConstraintDefinition.IsPrimaryKey
//   IndexOption.OptionKind=PadIndex
//
// A member is named after the class that declares it: every class of index
// options has the kind of all of them, and which class takes which kind no
// part of the tree says. A node of a stop class (a name, an expression, a query, a body of
// statements) is a value and is not read into.
internal static class Forms
{
    private static readonly Assembly Dom = typeof(TSqlFragment).Assembly;
    private static readonly string Namespace = typeof(TSqlFragment).Namespace + ".";

    // Of lists the forms of a script's statements that are of the classes of
    // roots.
    public static List<string> Of(TSqlFragment? tree, HashSet<Type> roots, HashSet<Type> stops)
    {
        var found = new SortedSet<string>(StringComparer.Ordinal);
        if (tree is TSqlScript script)
            foreach (var s in script.Batches.SelectMany(b => b.Statements).Where(s => roots.Contains(s.GetType())))
                Read(s, stops, found);
        return found.ToList();
    }

    private static void Read(TSqlFragment node, HashSet<Type> stops, SortedSet<string> found)
    {
        found.Add(node.GetType().Name);
        foreach (var p in Members(node.GetType()))
        {
            var name = p.DeclaringType!.Name;
            var v = p.GetValue(node);
            switch (v)
            {
                case null:
                    break;
                case bool b:
                    if (b) found.Add($"{name}.{p.Name}");
                    break;
                case Enum e:
                    if (!Unset(e)) found.Add($"{name}.{p.Name}={e}");
                    break;
                case TSqlFragment child:
                    Child(name, p, child, stops, found);
                    break;
                case IEnumerable list when v is not string:
                    foreach (var x in list)
                        if (x is TSqlFragment f)
                            Child(name, p, f, stops, found);
                    break;
            }
        }
    }

    private static void Child(string name, PropertyInfo p, TSqlFragment child, HashSet<Type> stops, SortedSet<string> found)
    {
        if (Stopped(p, child.GetType(), stops))
        {
            found.Add($"{name}.{p.Name}");
            return;
        }
        found.Add($"{name}.{p.Name}={child.GetType().Name}");
        Read(child, stops, found);
    }

    // All lists every form the syntax tree has from roots, with the class of
    // each: a member that is a node of an abstract class has a form for each
    // class below it.
    public static List<string> All(HashSet<Type> roots, HashSet<Type> stops)
    {
        var found = new SortedSet<string>(StringComparer.Ordinal);
        var seen = new HashSet<Type>();
        var queue = new Queue<Type>(roots);
        while (queue.Count > 0)
        {
            var t = queue.Dequeue();
            if (!seen.Add(t)) continue;
            found.Add(t.Name);
            foreach (var p in Members(t))
            {
                var name = p.DeclaringType!.Name;
                var pt = Element(p.PropertyType);
                if (pt == typeof(bool) || pt == typeof(bool?))
                    found.Add($"{name}.{p.Name}");
                else if (pt.IsEnum)
                {
                    foreach (Enum e in Enum.GetValues(pt))
                        if (!Unset(e)) found.Add($"{name}.{p.Name}={e}");
                }
                else if (typeof(TSqlFragment).IsAssignableFrom(pt))
                {
                    if (Stopped(p, pt, stops))
                    {
                        found.Add($"{name}.{p.Name}");
                        continue;
                    }
                    foreach (var c in Dom.GetTypes().Where(c => !c.IsAbstract && pt.IsAssignableFrom(c)))
                    {
                        if (Stopped(p, c, stops))
                        {
                            found.Add($"{name}.{p.Name}");
                            continue;
                        }
                        found.Add($"{name}.{p.Name}={c.Name}");
                        queue.Enqueue(c);
                    }
                }
            }
        }
        return found.ToList();
    }

    public static Type Class(string name) =>
        Dom.GetType(Namespace + name) ?? throw new ArgumentException($"ScriptDOM has no class {name}");

    private static Type Element(Type t) =>
        t.IsGenericType && typeof(IEnumerable).IsAssignableFrom(t) ? t.GetGenericArguments()[0]
        : Nullable.GetUnderlyingType(t) ?? t;

    // A member whose own class is a stop holds a value, whatever the node.
    private static bool Stopped(PropertyInfo p, Type node, HashSet<Type> stops) =>
        stops.Any(s => s.IsAssignableFrom(node) || s.IsAssignableFrom(Element(p.PropertyType)));

    // An enumeration's word for a member the statement does not write.
    private static bool Unset(Enum e) => e.ToString() is "None" or "NotSpecified" or "Unspecified" or "NotSet";

    private static IEnumerable<PropertyInfo> Members(Type t) =>
        t.GetProperties(BindingFlags.Public | BindingFlags.Instance)
            .Where(p => p.DeclaringType != typeof(TSqlFragment) && p.GetIndexParameters().Length == 0)
            .OrderBy(p => p.Name, StringComparer.Ordinal);

    // Parser is the parser of a release, by its version: 160.
    public static TSqlParser Parser(string version, bool quotedIdentifiers) =>
        (TSqlParser)Activator.CreateInstance(Class($"TSql{version}Parser"), new object[] { quotedIdentifiers })!;
}
